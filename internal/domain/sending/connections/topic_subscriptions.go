package connections

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerfeatures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

type topicSubscriptionState string

const (
	topicInactive topicSubscriptionState = ""
	topicPending  topicSubscriptionState = "pending"
	topicActive   topicSubscriptionState = "active"
	topicFailed   topicSubscriptionState = "failed"
)

type topicSubscription struct {
	Status        topicSubscriptionState
	Key           string
	URL           string
	Operation     string
	Parameters    map[string]string
	DesiredActive bool
	Active        bool
	Since         time.Time
	Issue         CheckIssue
}

type topicSubscriptions map[string]topicSubscription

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
}

type TopicSubscriptionChange struct {
	TopicID    string
	Active     bool
	Parameters map[string]string
	Origin     origin.Origin
}

func (m *Module) openTopicSubscriptions(row *ent.Connection) (topicSubscriptions, error) {
	return openTopicSubscriptions(m.cipher, row)
}

func openTopicSubscriptions(cipher *secrets.Cipher, row *ent.Connection) (topicSubscriptions, error) {
	if row.TopicSubscriptionsEncrypted == "" {
		return make(topicSubscriptions), nil
	}
	return secrets.OpenJSON[topicSubscriptions](cipher, row.TopicSubscriptionsEncrypted)
}

func (m *Module) saveTopicSubscriptions(ctx context.Context, s *ent.Scoped, id int64, subscriptions topicSubscriptions) error {
	update := s.Connection().UpdateOneID(id)
	if len(subscriptions) == 0 {
		return update.ClearTopicSubscriptionsEncrypted().Exec(ctx)
	}
	sealed, err := secrets.SealJSON(m.cipher, subscriptions)
	if err != nil {
		return err
	}
	return update.SetTopicSubscriptionsEncrypted(sealed).Exec(ctx)
}

func (m *Module) TopicSubscriptions(ctx context.Context, s *ent.Scoped, id int64) ([]TopicSubscription, error) {
	row, err := readConnection(ctx, s, id, nil)
	if err != nil {
		return nil, err
	}
	definitions, err := m.catalog.SubscriptionTopics(ctx, row.ProviderID)
	if err != nil {
		return nil, err
	}
	items := make([]TopicSubscription, 0, len(definitions))
	if len(definitions) == 0 {
		return items, nil
	}
	saved, err := m.openTopicSubscriptions(row)
	if err != nil {
		return nil, err
	}

	var report *v1.CheckConnectionResponse
	if binding, err := m.GetAccountBinding(ctx, s, id, false); err == nil {
		report = m.checkBinding(ctx, binding)
	}
	ready := m.topicReceptionReady(ctx, row) == nil
	for _, definition := range definitions {
		topic := definition.GetId()
		available := !row.Managed && !row.Paused && ready &&
			requireResourceAccess(report, report.GetSubscriptionTopics(), topic, fieldname.TopicID) == nil
		items = append(items, topicSubscriptionView(definition, saved[topic], available, !row.Managed))
	}
	return items, nil
}

func topicSubscriptionView(definition *v1.SubscriptionTopic, state topicSubscription, canActivate, canRemove bool) TopicSubscription {
	status := string(state.Status)
	if state.Status == topicInactive {
		status = "inactive"
	}
	return TopicSubscription{
		ID: definition.GetId(), DisplayName: definition.GetDisplayName(), ParametersSchema: definition.GetParametersSchemaJson(),
		Parameters: providercatalog.TopicParameters(definition.GetParametersSchemaJson(), state.Parameters),
		State:      status, Active: state.Active, DesiredActive: state.DesiredActive, Issue: state.Issue,
		CanActivate: canActivate, CanRemove: canRemove && state.Key != "",
	}
}

func (m *Module) SetTopicSubscription(ctx context.Context, s *ent.Scoped, id int64, change TopicSubscriptionChange) (TopicSubscription, error) {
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
	// Refresh outside the Workspace lock. The transactions below reopen authorization
	// after taking the same account lock as OAuth refresh and revocation.
	account, err := m.GetAccountBinding(ctx, s, id, change.Active)
	if err != nil {
		return TopicSubscription{}, err
	}
	state, err := m.prepareTopicSubscription(ctx, s, id, change)
	if err != nil {
		return TopicSubscription{}, err
	}
	if state.Operation != "" {
		state, err = m.applyTopicSubscription(ctx, s, id, topic, state.Operation, providerfeatures.ReconciledOrderStreams(account.definition))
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

func (m *Module) prepareTopicSubscription(ctx context.Context, s *ent.Scoped, id int64, change TopicSubscriptionChange) (topicSubscription, error) {
	topic := change.TopicID
	var state topicSubscription
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		if err := m.lockOAuthAccount(ctx, ts, id); err != nil {
			return err
		}
		row, err := readConnection(ctx, ts, id, nil)
		if err != nil {
			return err
		}
		if change.Active {
			if err := m.topicReceptionReady(ctx, row); err != nil {
				return err
			}
			if err := m.requireSubscriptionTopic(ctx, ts, id, topic); err != nil {
				return err
			}
		}
		subscriptions, err := m.openTopicSubscriptions(row)
		if err != nil {
			return err
		}
		state = subscriptions[topic]
		if (!change.Active && state.Key == "") ||
			(change.Active && state.Status == topicActive && maps.Equal(state.Parameters, change.Parameters)) {
			return nil
		}
		if state.Key == "" {
			state.Key = credentials.GenerateIngestKey()
			state.URL = paths.BusinessEventHookEndpoint.Link(strconv.FormatInt(id, 10), state.Key).On(change.Origin)
			state.Since = m.now().UTC().Truncate(time.Second)
		}
		state.Status = topicPending
		state.Operation = credentials.GenerateIngestKey()
		state.Issue = ""
		state.DesiredActive = change.Active
		if change.Active {
			state.Parameters = change.Parameters
		}
		subscriptions[topic] = state
		return m.saveTopicSubscriptions(ctx, ts, id, subscriptions)
	})
	return state, err
}

func (m *Module) applyTopicSubscription(ctx context.Context, s *ent.Scoped, id int64, topic, operation string, orderStreams []*v1.ImportStream) (topicSubscription, error) {
	var state topicSubscription
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, pub events.Publisher) error {
		ts := l.Scope()
		if err := m.lockOAuthAccount(ctx, ts, id); err != nil {
			return err
		}
		row, err := readConnection(ctx, ts, id, nil)
		if err != nil {
			return err
		}
		subscriptions, err := m.openTopicSubscriptions(row)
		if err != nil {
			return err
		}
		state = subscriptions[topic]
		if state.Status != topicPending || state.Operation != operation {
			return nil
		}
		issue, err := m.reconcileTopic(ctx, ts, row, topic, state)
		if err != nil {
			return err
		}
		state.Issue = issue
		state.Operation = ""
		state.Status = topicFailed
		if issue == "" {
			if state.Active != state.DesiredActive {
				if err := updateTopicReconciliation(ctx, ts, id, topic, state, orderStreams); err != nil {
					return err
				}
			}
			state.Active = state.DesiredActive
			if state.Active {
				state.Status = topicActive
			}
		}
		subscriptions[topic] = state
		if issue == "" && !state.Active {
			delete(subscriptions, topic)
			state = topicSubscription{}
		}
		if err := m.saveTopicSubscriptions(ctx, ts, id, subscriptions); err != nil {
			return err
		}
		return recordConnectionActivity(ctx, ts, pub, id, events.ActionConnectionConfigure, nil)
	})
	return state, err
}

// updateTopicReconciliation starts the reconciliation of the order streams a topic keeps live once
// it is subscribed, and ends that of every stream of it once it is not.
func updateTopicReconciliation(ctx context.Context, s *ent.Scoped, id int64, topic string, state topicSubscription, orderStreams []*v1.ImportStream) error {
	if state.DesiredActive {
		for _, stream := range orderStreams {
			if stream.GetLiveTopicId() != topic {
				continue
			}
			window := importstream.Reconciliation{Topic: topic, From: state.Since}
			if err := writeReconciliation(ctx, s, id, stream.GetId(), &window, state.Since.Add(reconciliationDelay)); err != nil {
				return err
			}
		}
		return nil
	}
	windows, err := reconciliations(ctx, s, id)
	if err != nil {
		return err
	}
	for streamID, window := range windows {
		if window.Topic != topic {
			continue
		}
		if err := writeReconciliation(ctx, s, id, streamID, nil, time.Time{}); err != nil {
			return err
		}
	}
	return nil
}

func (m *Module) reconcileTopic(ctx context.Context, s *ent.Scoped, row *ent.Connection, topic string, state topicSubscription) (CheckIssue, error) {
	// Keep provider failures in the subscription state so the Member can retry.
	account, err := m.GetAccountBinding(ctx, s, row.ID, state.DesiredActive)
	if err != nil {
		return IssueTemporarilyUnavailable, ctx.Err()
	}
	reception, err := m.savedReception(row)
	if err != nil {
		return "", err
	}
	result, err := m.catalog.SetTopicSubscription(ctx, &v1.TopicSubscriptionRequest{
		ProviderId: string(account.ProviderID), SettingsVersion: account.Version,
		AccountId: account.AccountID, TopicId: topic, Url: state.URL, Active: state.DesiredActive,
		Parameters: state.Parameters, Credentials: account.Credentials, Oauth: account.OAuth,
		VerificationSettings: reception.Verification,
	})
	if err != nil {
		return IssueTemporarilyUnavailable, ctx.Err()
	}
	issue := checkIssue(result.GetIssue())
	if issue == "" && result.GetIssue() != v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED {
		return IssueTemporarilyUnavailable, nil
	}
	return issue, nil
}

func (m *Module) topicReceptionReady(ctx context.Context, row *ent.Connection) error {
	reception, err := m.catalog.DirectReception(ctx, row.ProviderID)
	if err != nil {
		return err
	}
	if row.ReceptionVerificationEncrypted == "" && reception.GetSettingsSchemaJson() != "" {
		return validation.Refuse("connections: configure event reception", i18n.ErrorsConnectionCapabilitySetup)
	}
	return nil
}

// topicSubscriptionSince reads the initial registration cutoff, even if confirmation is pending.
func (m *Module) topicSubscriptionSince(row *ent.Connection, topic string) (time.Time, error) {
	if topic == "" {
		return time.Time{}, nil
	}
	items, err := m.openTopicSubscriptions(row)
	if err != nil {
		return time.Time{}, err
	}
	return items[topic].Since, nil
}

// TopicCallbackAddress returns the bound address while the topic has a confirmed
// or potentially accepted registration. Removal revokes it only on confirmation.
func (m *Module) TopicCallbackAddress(row *ent.Connection, key string) (string, error) {
	if key == "" || row.TopicSubscriptionsEncrypted == "" || row.AuthorizationEncrypted == "" {
		return "", nil
	}
	items, err := m.openTopicSubscriptions(row)
	if err != nil {
		return "", err
	}
	for _, item := range items {
		if item.Key == key {
			return item.URL, nil
		}
	}
	return "", nil
}

// TopicOAuthCallback supplies the operator's verification material for OAuth adapters.
func (m *Module) TopicOAuthCallback(ctx context.Context, row *ent.Connection, address string) (*v1.OAuthCallback, error) {
	if row.ExternalAccount == nil || address == "" {
		return nil, nil
	}
	setup, err := m.catalog.OAuthSetup(ctx, row.ProviderID)
	if err != nil {
		return nil, err
	}
	return &v1.OAuthCallback{Account: *row.ExternalAccount, ClientSecret: setup.App.ClientSecret, ExpectedUrl: address}, nil
}
