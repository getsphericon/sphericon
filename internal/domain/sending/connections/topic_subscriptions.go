package connections

import (
	"context"
	"log/slog"
	"maps"
	"slices"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerfeatures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/topicstate"
)

// topicLease is how long a change of a subscription may wait for the Provider before another takes
// its place. It outlasts the server's request timeout, so a change whose request is gone (the
// process stopped) frees the subscription and one that still runs is never raced.
const topicLease = time.Minute

// answerRecordTimeout bounds the write of a Provider's answer, which outlives the request.
const answerRecordTimeout = 5 * time.Second

var errTopicChangeInProgress = validation.Conflict("connections: another change of the subscription is in progress", i18n.ErrorsSubscriptionChangeInProgress)

type TopicSubscription struct {
	ID               string
	DisplayName      string
	ParametersSchema string
	Parameters       map[string]string
	State            string
	Active           bool
	DesiredActive    bool
	Issue            CheckIssue
	CanActivate      bool
	CanRemove        bool
	// Offered is false for a subscription of a topic the adapter no longer declares.
	Offered bool
}

type TopicSubscriptionChange struct {
	TopicID    string
	Active     bool
	Parameters map[string]string
	Origin     origin.Origin
}

func (m *Module) TopicSubscriptions(ctx context.Context, s *scoped.Scoped, id int64) ([]TopicSubscription, error) {
	row, err := readConnection(ctx, s, id, nil)
	if err != nil {
		return nil, err
	}
	definitions, err := m.catalog.SubscriptionTopics(ctx, row.ProviderID)
	if err != nil {
		return nil, err
	}
	items := make([]TopicSubscription, 0, len(definitions))
	saved, err := topicRows(ctx, s, id)
	if err != nil {
		return nil, err
	}

	var report *v1.CheckConnectionResponse
	ready := false
	if len(definitions) > 0 {
		if binding, err := m.GetAccountBinding(ctx, s, id, false); err == nil {
			report = m.checkBinding(ctx, binding)
		}
		ready = m.topicReceptionReady(ctx, row) == nil
	}
	for _, definition := range definitions {
		topic := definition.GetId()
		available := !row.Managed && !row.Paused && ready &&
			requireResourceAccess(report, report.GetSubscriptionTopics(), topic, fieldname.TopicID) == nil
		items = append(items, topicSubscriptionView(definition, saved[topic], available, !row.Managed))
		delete(saved, topic)
	}
	for _, topic := range slices.Sorted(maps.Keys(saved)) {
		items = append(items, droppedSubscriptionView(topic, saved[topic], !row.Managed))
	}
	return items, nil
}

// topicSubscriptionView shows the subscription of the topic definition describes, row being nil
// when there is none.
func topicSubscriptionView(definition *v1.SubscriptionTopic, row *ent.ConnectionTopicSubscription, canActivate, canRemove bool) TopicSubscription {
	view := TopicSubscription{
		ID: definition.GetId(), DisplayName: definition.GetDisplayName(), ParametersSchema: definition.GetParametersSchemaJson(),
		State: "inactive", CanActivate: canActivate, Offered: true,
	}
	var parameters map[string]string
	if row != nil {
		parameters = row.Parameters
		view.State, view.Active, view.DesiredActive = string(row.SubscriptionState), row.Active, row.DesiredActive
		view.Issue, view.CanRemove = CheckIssue(row.Issue), canRemove
	}
	view.Parameters = providercatalog.ShownValues(definition.GetParametersSchemaJson(), parameters)
	return view
}

// droppedSubscriptionView shows a subscription of a topic the adapter no longer declares, by the
// name it had. It can only be removed.
func droppedSubscriptionView(topic string, row *ent.ConnectionTopicSubscription, canRemove bool) TopicSubscription {
	return TopicSubscription{
		ID: topic, DisplayName: row.DisplayName, State: string(row.SubscriptionState), Active: row.Active,
		DesiredActive: row.DesiredActive, Issue: CheckIssue(row.Issue), CanRemove: canRemove,
	}
}

// removeDroppedTopic forgets the subscription of a topic the adapter no longer declares. No adapter
// can be asked to end it, so the service may keep the registration: what it sends to the address
// is refused from now on, and the Member removes it at the service. Without this the row would block
// deleting and disconnecting the Connection for good.
func (m *Module) removeDroppedTopic(ctx context.Context, s *scoped.Scoped, id int64, topic string) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		row, err := topicRow(ctx, ts, id, topic)
		if err != nil || row == nil {
			return err
		}
		if m.topicChangeInFlight(row) {
			return errTopicChangeInProgress
		}
		row.DesiredActive = false
		if err := updateTopicReconciliation(ctx, ts, row, nil, m.now()); err != nil {
			return err
		}
		if err := ts.ConnectionTopicSubscription().DeleteOneID(row.ID).Exec(ctx); err != nil {
			return err
		}
		return m.recordConnectionActivity(ctx, ts, id, auditaction.ConnectionConfigure, nil)
	})
}

func (m *Module) SetTopicSubscription(ctx context.Context, s *scoped.Scoped, id int64, change TopicSubscriptionChange) (TopicSubscription, error) {
	topic := change.TopicID
	row, err := readConnection(ctx, s, id, []string{connection.FieldProviderID, connection.FieldManaged})
	if err != nil {
		return TopicSubscription{}, err
	}
	// Operator-provisioned accounts have no grant for changing provider subscriptions.
	if row.Managed {
		return TopicSubscription{}, errManagedAction
	}
	definitions, err := m.catalog.SubscriptionTopics(ctx, row.ProviderID)
	if err != nil {
		return TopicSubscription{}, err
	}
	index := slices.IndexFunc(definitions, func(definition *v1.SubscriptionTopic) bool { return definition.GetId() == topic })
	if index < 0 {
		saved, err := topicRow(ctx, s, id, topic)
		if err != nil {
			return TopicSubscription{}, err
		}
		switch {
		case saved != nil && change.Active:
			return TopicSubscription{}, errTopicNotOffered
		case saved != nil:
			if err := m.removeDroppedTopic(ctx, s, id, topic); err != nil {
				return TopicSubscription{}, err
			}
			return TopicSubscription{ID: topic, DisplayName: saved.DisplayName, State: "inactive"}, nil
		}
		return TopicSubscription{}, validation.RefuseField(fieldname.TopicID, "connections: unknown subscription topic", i18n.ErrorsProviderSetupUnsupported)
	}
	definition := definitions[index]
	schema := definition.GetParametersSchemaJson()
	if !change.Active {
		schema = ""
	}
	if err := providercatalog.ValidateTopicParameters(schema, change.Parameters); err != nil {
		return TopicSubscription{}, err
	}
	// The Provider is asked outside every transaction, here and in applyTopicSubscription: a slow one
	// would hold a connection of the pool, and the locks of whoever waits for it.
	account, err := m.GetAccountBinding(ctx, s, id, change.Active)
	if err != nil {
		return TopicSubscription{}, err
	}
	if change.Active {
		if err := m.requireSubscriptionTopic(ctx, account, topic); err != nil {
			return TopicSubscription{}, err
		}
	}
	call, err := m.prepareTopicSubscription(ctx, s, id, account, change, definition)
	if err != nil {
		return TopicSubscription{}, err
	}
	state := call.row
	if call.changed {
		state, err = m.applyTopicSubscription(ctx, s, account, call)
		if err != nil {
			return TopicSubscription{}, err
		}
	}
	canActivate := change.Active
	if !canActivate {
		report := m.checkBinding(ctx, account)
		current, err := readConnection(ctx, s, id, []string{connection.FieldProviderID, connection.FieldPaused, connection.FieldReceptionVerificationEncrypted})
		canActivate = err == nil && !current.Paused && m.topicReceptionReady(ctx, current) == nil &&
			requireResourceAccess(report, report.GetSubscriptionTopics(), topic, fieldname.TopicID) == nil
	}
	return topicSubscriptionView(definition, state, canActivate, true), nil
}

// prepareTopicSubscription records what the Member asks of a subscription and gives the change an
// operation of its own, with a lease until the Provider answers it. A change that asks for what
// already holds gets none, and one asked while another is in flight is refused. account is what the
// Provider was checked with before: a change of it since then asks for a new check.
func (m *Module) prepareTopicSubscription(ctx context.Context, s *scoped.Scoped, id int64, account AccountBinding, change TopicSubscriptionChange, definition *v1.SubscriptionTopic) (topicCall, error) {
	topic := change.TopicID
	var state *ent.ConnectionTopicSubscription
	var previous []map[string]string
	var changed bool
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		row, err := lockConnection(ctx, ts, id)
		if err != nil {
			return err
		}
		if change.Active {
			if row.Paused {
				return ErrNotFound
			}
			// A subscription started while the grant is revoked would outlive what can end it.
			if m.grantInFlight(row) || row.AuthorizationEncrypted != account.sealed {
				return ErrVerificationUnavailable
			}
			if err := m.topicReceptionReady(ctx, row); err != nil {
				return err
			}
		}
		state, err = topicRow(ctx, ts, id, topic)
		if err != nil {
			return err
		}
		if state != nil && m.topicChangeInFlight(state) {
			return errTopicChangeInProgress
		}
		parameters := change.Parameters
		if state != nil {
			parameters = providercatalog.KeptTopicParameters(definition.GetParametersSchemaJson(), state.Parameters, parameters)
		}
		if (!change.Active && state == nil) || (change.Active && state != nil &&
			state.SubscriptionState == topicstate.Active && maps.Equal(state.Parameters, parameters)) {
			return nil
		}
		changed = true
		operation, leaseEnd := credentials.GenerateIngestKey(), m.now().Add(topicLease)
		if state == nil {
			key := credentials.GenerateIngestKey()
			state, err = ts.ConnectionTopicSubscription().Create().SetConnectionID(id).SetTopicID(topic).SetDisplayName(definition.GetDisplayName()).
				SetParameters(change.Parameters).SetAskedParameters(askedWith(nil, change.Parameters)).SetDesiredActive(true).SetActive(false).SetSubscriptionState(topicstate.Pending).
				SetOperation(operation).SetLeaseEndsAt(leaseEnd).SetRegisteredAt(m.now().UTC().Truncate(time.Second)).
				SetCallbackKey(key).SetCallbackURL(hookAddress(key, change.Origin)).Save(ctx)
			return err
		}
		previous = state.AskedParameters
		if !change.Active {
			parameters = state.Parameters
		}
		err = moveSubscription(ctx, ts, state, triggerAsk, func(update *scoped.ConnectionTopicSubscriptionScopedUpdate) {
			update.SetDisplayName(definition.GetDisplayName()).SetDesiredActive(change.Active).SetOperation(operation).SetLeaseEndsAt(leaseEnd).ClearIssue().
				SetAskedParameters(askedWith(previous, parameters))
			if change.Active {
				update.SetParameters(parameters)
			}
		})
		if err != nil {
			return err
		}
		state, err = topicRow(ctx, ts, id, topic)
		return err
	})
	return topicCall{row: state, previous: previous, changed: changed}, err
}

// renewSubscriptions gives each subscription in effect a new change to the same, for the Provider to
// learn the verification settings that are about to be saved: with the old ones its deliveries would be
// refused. A change in flight may carry the old ones, so it is waited out. A setting the Member
// changed replaces the one the service had made for an address.
func (m *Module) renewSubscriptions(ctx context.Context, s *scoped.Scoped, id int64, offered []*v1.SubscriptionTopic, changed []string) ([]topicCall, error) {
	rows, err := topicRows(ctx, s, id)
	if err != nil {
		return nil, err
	}
	var renewed []topicCall
	for _, definition := range offered {
		row := rows[definition.GetId()]
		if row == nil {
			continue
		}
		if m.topicChangeInFlight(row) {
			return nil, errTopicChangeInProgress
		}
		if err := m.forgetMadeSettings(ctx, s, row, changed); err != nil {
			return nil, err
		}
		// One whose last change failed is still in effect at the service, which delivers to it.
		if !row.Active {
			continue
		}
		previous := row.AskedParameters
		if err := moveSubscription(ctx, s, row, triggerAsk, func(update *scoped.ConnectionTopicSubscriptionScopedUpdate) {
			update.SetOperation(credentials.GenerateIngestKey()).SetLeaseEndsAt(m.now().Add(topicLease)).ClearIssue().
				SetAskedParameters(askedWith(previous, row.Parameters))
		}); err != nil {
			return nil, err
		}
		row, err := topicRow(ctx, s, id, row.TopicID)
		if err != nil {
			return nil, err
		}
		renewed = append(renewed, topicCall{row: row, previous: previous})
	}
	return renewed, nil
}

// topicChangeInFlight tells whether a change of the subscription still waits for the Provider.
func (m *Module) topicChangeInFlight(row *ent.ConnectionTopicSubscription) bool {
	return row.LeaseEndsAt != nil && m.now().Before(*row.LeaseEndsAt)
}

// topicCall is a change of a subscription to ask the Provider for: the row as it then is, and the sets
// of parameters asked for before it since the last one the Provider confirmed.
type topicCall struct {
	row      *ent.ConnectionTopicSubscription
	previous []map[string]string
	// changed says a Member's ask moved the subscription, so the Provider is to be asked.
	changed bool
}

// topicAnswer is what came of asking the Provider for a change. held is why the call was put off,
// which background work waits out (providerexecutor.Postponed).
type topicAnswer struct {
	issue CheckIssue
	made  map[string]string
	held  error
}

// applyTopicSubscription asks the Provider for the change call carries and records its answer. The
// lease of the change keeps others of the subscription away meanwhile, with no transaction open. The
// answer is recorded also when the request has ended, since the Provider may have done the change.
func (m *Module) applyTopicSubscription(ctx context.Context, s *scoped.Scoped, account AccountBinding, call topicCall) (*ent.ConnectionTopicSubscription, error) {
	sent := call.row
	id := sent.ConnectionID
	row, err := readConnection(ctx, s, id, nil)
	if err != nil {
		return nil, err
	}
	answer, err := m.reconcileTopic(ctx, s, row, account, call)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), answerRecordTimeout)
	defer cancel()
	var state *ent.ConnectionTopicSubscription
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		state, err = m.recordTopicAnswer(ctx, ts, sent, answer, account)
		if err != nil {
			return err
		}
		return m.recordConnectionActivity(ctx, ts, id, auditaction.ConnectionConfigure, nil)
	})
	return state, err
}

// recordTopicAnswer records the Provider's answer to the change sent carries, asked for with account,
// and returns what is then kept of the subscription. What the Provider confirmed holds even when a
// later change took over after the lease of this one.
func (m *Module) recordTopicAnswer(ctx context.Context, s *scoped.Scoped, sent *ent.ConnectionTopicSubscription, answer topicAnswer, account AccountBinding) (*ent.ConnectionTopicSubscription, error) {
	current, err := topicRow(ctx, s, sent.ConnectionID, sent.TopicID)
	if err != nil || current == nil {
		return nil, err
	}
	replaced, err := authorizationReplaced(ctx, s, sent.ConnectionID, account)
	if err != nil {
		return nil, err
	}
	if err := m.keepMadeSettings(ctx, s, current, sent, answer.made); err != nil {
		return nil, err
	}
	issue, now := answer.issue, m.now()
	if issue == "" {
		if current.Active != sent.DesiredActive {
			if err := updateTopicReconciliation(ctx, s, sent, providerfeatures.ReconciledStreams(account.definition), now); err != nil {
				return nil, err
			}
		}
		if err := s.ConnectionTopicSubscription().UpdateOneID(current.ID).SetActive(sent.DesiredActive).Exec(ctx); err != nil {
			return nil, err
		}
	}
	// A later change settles the state itself.
	if current.Operation == sent.Operation {
		if issue == "" && !sent.DesiredActive {
			return nil, s.ConnectionTopicSubscription().DeleteOneID(current.ID).Exec(ctx)
		}
		trigger := triggerConfirm
		if issue != "" {
			trigger = triggerFail
		}
		err := moveSubscription(ctx, s, current, trigger, func(update *scoped.ConnectionTopicSubscriptionScopedUpdate) {
			wait := topicReapplyInterval
			// The service may or may not have done a change it did not answer.
			if issue == IssueTemporarilyUnavailable {
				wait = topicRetry(answer.held)
			}
			update.ClearOperation().ClearLeaseEndsAt()
			// One asked for with an authorization replaced meanwhile stays due.
			if !replaced {
				update.SetReapplyAt(now.Add(wait))
			}
			if issue == "" {
				update.ClearIssue().SetAskedParameters(askedWith(nil, sent.Parameters))
			} else {
				update.SetIssue(string(issue))
			}
		})
		if err != nil {
			return nil, err
		}
	}
	return topicRow(ctx, s, sent.ConnectionID, sent.TopicID)
}

// updateTopicReconciliation starts the reconciliation of the reconciled streams a topic keeps live once
// it is subscribed, and ends that of every stream of it once it is not.
func updateTopicReconciliation(ctx context.Context, s *scoped.Scoped, sent *ent.ConnectionTopicSubscription, streams []*v1.ImportStream, now time.Time) error {
	id, topic := sent.ConnectionID, sent.TopicID
	if sent.DesiredActive {
		for _, stream := range streams {
			if stream.GetLiveTopicId() != topic {
				continue
			}
			window := importstream.Reconciliation{Topic: topic, From: sent.RegisteredAt}
			if err := stopRun(ctx, s, ImportTarget{ConnectionID: id, StreamID: stream.GetId()}, syncrun.Reconciliation, now); err != nil {
				return err
			}
			if err := openReconciliation(ctx, s, id, stream, window, sent.RegisteredAt.Add(reconciliationDelay)); err != nil {
				return err
			}
		}
		return nil
	}
	windows, err := reconciliations(ctx, s, id)
	if err != nil {
		return err
	}
	for streamID := range windows {
		if windows[streamID].Topic != topic {
			continue
		}
		if err := writeReconciliation(ctx, s, id, streamID, nil, time.Time{}); err != nil {
			return err
		}
		if err := stopRun(ctx, s, ImportTarget{ConnectionID: id, StreamID: streamID}, syncrun.Reconciliation, now); err != nil {
			return err
		}
	}
	return nil
}

// reconcileTopic asks the Provider for what call wants. A failure of the Provider is an issue the
// subscription keeps, so the Member can retry, and so is a request that ended before the answer.
func (m *Module) reconcileTopic(ctx context.Context, s *scoped.Scoped, row *ent.Connection, account AccountBinding, call topicCall) (topicAnswer, error) {
	sent := call.row
	if err := m.makeAddressSecret(ctx, s, account.definition.GetReceiveEvents(), sent); err != nil {
		return topicAnswer{}, err
	}
	verification, err := m.topicVerification(row, sent)
	if err != nil {
		return topicAnswer{}, err
	}
	previous := make([]*v1.TopicParameters, len(call.previous))
	for i, values := range call.previous {
		previous[i] = &v1.TopicParameters{Values: values}
	}
	result, err := m.catalog.SetTopicSubscription(ctx, &v1.TopicSubscriptionRequest{
		Account: account.Account, TopicId: sent.TopicID, Url: sent.CallbackURL, Active: sent.DesiredActive, Parameters: sent.Parameters,
		VerificationSettings: verification, PreviousParameters: previous,
	})
	if err != nil {
		slog.WarnContext(ctx, "a topic subscription got no answer from its service", "connection", row.ID, "topic", sent.TopicID, "err", err)
		answer := topicAnswer{issue: IssueTemporarilyUnavailable}
		if _, held := providerexecutor.Postponed(err); held {
			answer.held = err
		}
		return answer, nil
	}
	answer := topicAnswer{
		issue: checkIssue(result.GetIssue()), made: result.GetVerificationSettings(),
		held: providerexecutor.Throttle(result.GetIssue(), nil),
	}
	if answer.issue == "" && result.GetIssue().GetKind() != v1.IssueKind_ISSUE_KIND_UNSPECIFIED {
		answer.issue = IssueTemporarilyUnavailable
	}
	return answer, nil
}

func (m *Module) topicReceptionReady(ctx context.Context, row *ent.Connection) error {
	reception, err := m.catalog.DirectReception(ctx, row.ProviderID)
	if err != nil {
		return err
	}
	if awaitsReceptionSettings(reception, row) {
		return validation.Refuse("connections: configure event reception", i18n.ErrorsConnectionCapabilitySetup)
	}
	return nil
}

// topicSubscriptionSince reads the initial registration cutoff, even if confirmation is pending.
func topicSubscriptionSince(ctx context.Context, s *scoped.Scoped, connectionID int64, topic string) (time.Time, error) {
	if topic == "" {
		return time.Time{}, nil
	}
	row, err := topicRow(ctx, s, connectionID, topic)
	if err != nil || row == nil {
		return time.Time{}, err
	}
	return row.RegisteredAt, nil
}

// TopicCallbackAddress returns the bound address while the topic has a confirmed
// or potentially accepted registration. Removal revokes it only on confirmation.
func (m *Module) TopicCallbackAddress(ctx context.Context, s *scoped.Scoped, row *ent.Connection, key string) (string, error) {
	if key == "" || row.AuthorizationEncrypted == "" {
		return "", nil
	}
	item, err := s.ConnectionTopicSubscription().Query().
		Where(connectiontopicsubscription.ConnectionID(row.ID), connectiontopicsubscription.CallbackKey(key)).Only(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return item.CallbackURL, nil
}

// CallbackAccount is the account whose Business events a callback carries. The deliveries to one a Member
// authorized are signed by the operator's OAuth app, which it is reached by. Every other carries no access: its
// deliveries are verified by the settings of the reception.
func (m *Module) CallbackAccount(ctx context.Context, row *ent.Connection) (*v1.Account, error) {
	if row.ExternalAccount == nil {
		return &v1.Account{ProviderId: string(row.ProviderID), SettingsVersion: narrow.Uint32(int64(row.SettingsVersion))}, nil
	}
	setup, err := m.catalog.OAuthSetup(ctx, row.ProviderID)
	if err != nil {
		return nil, err
	}
	return grantAccount{
		provider: row.ProviderID, version: narrow.Uint32(int64(row.SettingsVersion)), id: *row.ExternalAccount,
	}.by(setup.App), nil
}
