package connections

import (
	"cmp"
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connectionsubscribers"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/subscriberstanding"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// errNoSubscribers refuses the word for the subscribers of a Connection that brought none.
var errNoSubscribers = validation.RefuseField(fieldname.VouchForSubscribers, "connections: the connection brought no subscribers", i18n.ErrorsConnectionNoSubscribers)

// vouchForSubscribers turns the setting of the Connection id on or off in update, on the transaction s
// (ADR 0428), and queues the job that brings the people already here in line with it. A setting that is
// as asked already is left, so a repeated save queues nothing.
func (m *Module) vouchForSubscribers(ctx context.Context, s *scoped.Scoped, id int64, on bool, update *scoped.ConnectionScopedUpdateOne) error {
	// Held, so that two saves at once run one after the other and each queues what it changed.
	row, err := lockConnection(ctx, s, id)
	if err != nil || on == (row.SubscribersVouchedSince != nil) {
		return err
	}
	if !on {
		update.ClearSubscribersVouchedSince()
		return m.subscribers.QueueSettleIn(ctx, s, id, false)
	}
	brought, err := m.subscribers.Any(ctx, s, id)
	if err != nil {
		return err
	}
	if !brought {
		return errNoSubscribers
	}
	update.SetSubscribersVouchedSince(m.now())
	return m.subscribers.QueueSettleIn(ctx, s, id, true)
}

// toldOfSubscribers is nil of a Connection that brought no subscriber and for whose subscribers nobody
// vouches.
func (m *Module) toldOfSubscribers(ctx context.Context, s *scoped.Scoped, row *ent.Connection) (*connectionsubscribers.Told, error) {
	told, err := m.subscribers.Read(ctx, s, row.ID)
	if err != nil || (told == nil && row.SubscribersVouchedSince == nil) {
		return nil, err
	}
	told = cmp.Or(told, &connectionsubscribers.Told{})
	err = m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) (err error) {
		told.Applying, err = m.subscribers.ApplyingIn(ctx, ts, row.ID)
		return err
	})
	return told, err
}

// subscribersUnread reports whether the Connection holds subscribers only a new run of its import brings:
// the last whole import of its customers was read before the app kept whom a service calls subscribed, and
// brought consents that no subscriber of the Connection has.
func (m *Module) subscribersUnread(ctx context.Context, s *scoped.Scoped, row *ent.Connection) (bool, error) {
	streams, err := s.ConnectionImportStream().Query().
		Where(connectionimportstream.ConnectionID(row.ID), connectionimportstream.ImportStartedAtNotNil()).All(ctx)
	if err != nil {
		return false, err
	}
	before := lo.ContainsBy(streams, func(stream *ent.ConnectionImportStream) bool {
		// A stream that brings no person has no mode.
		mode := stream.Settings.Mode
		return stream.Progress.LacksSubscribers() && mode != "" && mode != customerimportmode.Disabled
	})
	if !before {
		return false, nil
	}
	return m.subscribers.Unread(ctx, s, row.ID, string(row.ProviderID))
}

// CoveredSubscriberIn is which Contact a word for the Connection id is about by the address, before the
// answer to a form is recorded (RecordSubscriberInInput.Before).
func (m *Module) CoveredSubscriberIn(ctx context.Context, s *scoped.Scoped, id int64, email string) (connectionsubscribers.Covered, error) {
	return m.subscribers.CoveredIn(ctx, s, id, []string{email})
}

// RecordSubscriberInInput is the person who answered a consent question: their Contact, the address as the
// service gave it, and what was covered before the answer.
type RecordSubscriberInInput struct {
	ContactID int64
	Email     string
	Before    connectionsubscribers.Covered
}

// RecordSubscriberIn keeps that the service of the Connection id said the address of in is subscribed, by
// the answer to a consent question of one of its forms, on the transaction s, which holds the Workspace
// lock. What is no address has no subscriber.
func (m *Module) RecordSubscriberIn(ctx context.Context, s *scoped.Scoped, id int64, in RecordSubscriberInInput) error {
	address, err := emailaddress.Parse(in.Email)
	if err != nil {
		return nil //nolint:nilerr // no consent was recorded for what is no address
	}
	return m.subscribers.RecordIn(ctx, s, id, connectionsubscribers.Report{
		Before: in.Before, Sayings: []subscriberstanding.Saying{{Email: address, Subscribed: true, ContactID: in.ContactID}},
	})
}
