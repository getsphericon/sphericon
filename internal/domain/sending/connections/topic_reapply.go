package connections

import (
	"context"
	"errors"
	"slices"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

const (
	// topicReapplyInterval is how often a confirmed subscription is applied again. A registration
	// the service removed or disabled, and a secret it changed, go unnoticed for that long, while a
	// subscription costs its Provider a check and a change four times a day.
	topicReapplyInterval = 6 * time.Hour
	// topicReapplyRetry is how soon one the service could not answer about is tried again: meanwhile a
	// replaced secret may refuse its deliveries, and services give up on an address that keeps failing.
	topicReapplyRetry = 15 * time.Minute
)

// DueTopic is a subscription to apply again.
type DueTopic struct {
	WorkspaceID, ConnectionID int64
	TopicID                   string
}

// TopicSubscriptionsDue lists, across Workspaces, the confirmed subscriptions due to be applied
// again, of the kept, unheld and authorized Connections of the live Workspaces. A Connection whose
// credentials the Provider refused waits for new ones.
func (m *Module) TopicSubscriptionsDue(ctx context.Context, u *scoped.Unscoped) ([]DueTopic, error) {
	now := m.now()
	rows, err := u.ConnectionTopicSubscription.Query().
		Where(
			connectiontopicsubscription.Active(true), connectiontopicsubscription.DesiredActive(true),
			connectiontopicsubscription.Or(connectiontopicsubscription.ReapplyAtIsNil(), connectiontopicsubscription.ReapplyAtLTE(now)),
			connectiontopicsubscription.Or(connectiontopicsubscription.LeaseEndsAtIsNil(), connectiontopicsubscription.LeaseEndsAtLTE(now)),
			connectiontopicsubscription.HasConnectionWith(append(unheld(),
				connection.AuthorizationEncryptedNEQ(""), connection.Managed(false),
				connection.HasProviderStateWith(connectionproviderstate.ProviderRefusedAtIsNil()))...),
		).
		Order(ent.Asc(connectiontopicsubscription.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *ent.ConnectionTopicSubscription, _ int) DueTopic {
		return DueTopic{WorkspaceID: row.WorkspaceID, ConnectionID: row.ConnectionID, TopicID: row.TopicID}
	}), nil
}

// ReapplyTopicSubscription asks the Provider again for a confirmed subscription, so that a
// registration the service removed comes back and a secret it changed is learnt. The subscription
// keeps its state unless the Provider says why it no longer holds. It returns an error for a call
// put off, which the job waits out (providerexecutor.Postponed).
func (m *Module) ReapplyTopicSubscription(ctx context.Context, s *scoped.Scoped, id int64, topic string) error {
	row, err := topicRow(ctx, s, id, topic)
	if err != nil || !m.reapplicable(row) {
		return err
	}
	account, err := m.GetAccountBinding(ctx, s, id, true)
	if _, refused := errors.AsType[*validation.RefusalError](err); refused {
		return m.postponeReapply(ctx, s, row, topicReapplyRetry)
	}
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(account.definition.GetSubscriptionTopics(), func(t *v1.SubscriptionTopic) bool { return t.GetId() == topic }) {
		return m.postponeReapply(ctx, s, row, topicReapplyInterval)
	}
	inspection := m.inspectBinding(ctx, account)
	// A throttle of the service is waited out as long as no answer is, so that it is not asked every
	// few seconds without end; a pause or a full pool ends by itself.
	if throttled, ok := errors.AsType[*providerexecutor.ThrottledError](inspection.Held); ok {
		return m.postponeReapply(ctx, s, row, topicRetry(throttled))
	}
	if inspection.Held != nil {
		return inspection.Held
	}
	refusal := requireResourceAccess(inspection.Report, inspection.Report.GetSubscriptionTopics(), topic, fieldname.TopicID)
	denied, named := errors.AsType[*issueError](refusal)
	// A refused question says nothing of the account, and so nothing of the subscription.
	if refusal != nil && (!named || denied.issue == IssueTemporarilyUnavailable || denied.issue == IssueRequestRefused) {
		return m.postponeReapply(ctx, s, row, topicReapplyRetry)
	}
	call, err := m.claimReapply(ctx, s, id, topic, account)
	if err != nil || call.row == nil {
		return err
	}
	var answer topicAnswer
	if denied != nil {
		answer.issue = denied.issue
	} else {
		connectionRow, err := readConnection(ctx, s, id, nil)
		if err != nil {
			return err
		}
		if answer, err = m.reconcileTopic(ctx, s, connectionRow, account, call); err != nil {
			return err
		}
	}
	return m.recordReapply(ctx, s, account, call.row, answer)
}

// topicRetry is how soon a subscription is asked for again after no answer, or after held, a throttle of
// a service that may ask for longer.
func topicRetry(held error) time.Duration {
	if throttled, ok := errors.AsType[*providerexecutor.ThrottledError](held); ok {
		return max(topicReapplyRetry, throttled.Wait)
	}
	return topicReapplyRetry
}

// reapplicable says whether the subscription is confirmed, still wanted, due and not being changed.
func (m *Module) reapplicable(row *ent.ConnectionTopicSubscription) bool {
	return row != nil && row.Active && row.DesiredActive && !m.topicChangeInFlight(row) &&
		(row.ReapplyAt == nil || !m.now().Before(*row.ReapplyAt))
}

// claimReapply gives the re-apply an operation and a lease as a change has, and leaves the state: the
// subscription is in effect while it is asked again. A claim of no row means there is nothing to do.
func (m *Module) claimReapply(ctx context.Context, s *scoped.Scoped, id int64, topic string, account AccountBinding) (topicCall, error) {
	var call topicCall
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		current, err := lockConnection(ctx, ts, id)
		if err != nil || current.Paused || m.grantInFlight(current) || current.AuthorizationEncrypted != account.sealed {
			return err
		}
		row, err := topicRow(ctx, ts, id, topic)
		if err != nil || !m.reapplicable(row) {
			return err
		}
		asked := row.AskedParameters
		if err := ts.ConnectionTopicSubscription().UpdateOneID(row.ID).
			SetOperation(credentials.GenerateIngestKey()).SetLeaseEndsAt(m.now().Add(topicLease)).
			SetAskedParameters(askedWith(asked, row.Parameters)).Exec(ctx); err != nil {
			return err
		}
		call.previous = asked
		call.row, err = topicRow(ctx, ts, id, topic)
		return err
	})
	return call, err
}

// recordReapply records the answer to a re-apply. One the service could not give says nothing of the
// registration, so the subscription keeps its state and is tried again.
func (m *Module) recordReapply(ctx context.Context, s *scoped.Scoped, account AccountBinding, sent *ent.ConnectionTopicSubscription, answer topicAnswer) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), answerRecordTimeout)
	defer cancel()
	wait := topicRetry(answer.held)
	// A throttle waits for the retry, as no answer does: the job does not wait it out.
	if _, ok := errors.AsType[*providerexecutor.ThrottledError](answer.held); ok {
		answer.held = nil
	}
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		if answer.held == nil && answer.issue != IssueTemporarilyUnavailable {
			_, err := m.recordTopicAnswer(ctx, ts, sent, answer, account)
			return err
		}
		current, err := topicRow(ctx, ts, sent.ConnectionID, sent.TopicID)
		if err != nil || current == nil {
			return err
		}
		replaced, err := authorizationReplaced(ctx, ts, sent.ConnectionID, account)
		if err != nil {
			return err
		}
		if err := m.keepMadeSettings(ctx, ts, current, sent, answer.made); err != nil || current.Operation != sent.Operation {
			return err
		}
		update := ts.ConnectionTopicSubscription().UpdateOneID(current.ID).ClearOperation().ClearLeaseEndsAt()
		// A call that was put off stays due: its job waits and asks again. So does one made with an
		// authorization replaced meanwhile.
		if answer.held == nil && !replaced {
			update.SetReapplyAt(m.now().Add(wait))
		}
		return update.Exec(ctx)
	})
	return errors.Join(answer.held, err)
}

// postponeReapply leaves the subscription as it is and asks again after wait. One written since row was
// read stays as that write left it, which a replaced authorization made due (makeSubscriptionsDue).
func (m *Module) postponeReapply(ctx context.Context, s *scoped.Scoped, row *ent.ConnectionTopicSubscription, wait time.Duration) error {
	return s.ConnectionTopicSubscription().Update().
		Where(connectiontopicsubscription.ID(row.ID), connectiontopicsubscription.UpdatedAtEQ(row.UpdatedAt)).
		SetReapplyAt(m.now().Add(wait)).Exec(ctx)
}

// makeSubscriptionsDue makes the subscriptions of the Connection id due, on the transaction s that
// replaces its authorization: a service may sign its deliveries with the account's own key, which only
// the next answer brings. The job asks for those in effect, so a service that does not answer keeps no
// authorization from being saved.
func makeSubscriptionsDue(ctx context.Context, s *scoped.Scoped, id int64) error {
	return s.ConnectionTopicSubscription().Update().
		Where(connectiontopicsubscription.ConnectionID(id)).ClearReapplyAt().Exec(ctx)
}

// authorizationReplaced reports whether the Connection id has another authorization than account, which
// the Provider was asked with: its answer may name the old key, so the subscription stays due
// (makeSubscriptionsDue). It holds the Connection's row to the end of the transaction of s, so a
// replacement is either seen or waits, and it comes before a write of the subscription: a replacement
// takes the two rows in that order.
func authorizationReplaced(ctx context.Context, s *scoped.Scoped, id int64, account AccountBinding) (bool, error) {
	row, err := lockConnection(ctx, s, id)
	if err != nil {
		return false, err
	}
	return !account.heldBy(row), nil
}
