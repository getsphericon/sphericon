// Package connectionsubscribers keeps which email addresses the service of a Connection said are
// subscribed, and verifies them while an Owner or Admin vouches for that Connection's subscribers (ADR
// 0428). The setting is the Connection's (connections), the fact and its Event the Contact's (contacts),
// and the consent the Confirmation's: only an address with one is ever verified here.
package connectionsubscribers

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionsubscriber"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// The unique constraint of the table (ADR 0106): one row per address of a Connection.
var _ = db.Declare(
	db.Fault("connectionsubscriber_workspace_id_connection_id_email", "keep reads the rows of the addresses under the Workspace lock before it adds one"),
)

// Module records and verifies the subscribers of the Connections.
type Module struct {
	bus      *events.Bus
	contacts *contacts.Module
}

// New builds the module over the bus its batches open their transactions on and the Contacts it verifies.
func New(bus *events.Bus, people *contacts.Module) *Module {
	return &Module{bus: bus, contacts: people}
}

// Subscriber is an address a service said is subscribed, and the Contact it said so of.
type Subscriber struct {
	ContactID int64
	Email     emailaddress.Address
}

// RecordIn keeps what the service of the Connection id said of its subscribers, once their Contacts and
// their consent are written, and verifies their addresses while somebody vouches for them. It runs in
// the transaction s is bound to, which holds the Workspace lock, so a change of the setting sees either
// the rows of this one or is seen by it. The Events of the addresses are of the cause of ctx.
func (m *Module) RecordIn(ctx context.Context, s *ent.Scoped, id int64, told []Subscriber) error {
	// The last word on an address stands: one statement cannot write a row twice.
	byEmail := lo.SliceToMap(told, func(t Subscriber) (emailaddress.Address, int64) { return t.Email, t.ContactID })
	if len(byEmail) == 0 {
		return nil
	}
	if err := m.keep(ctx, s, id, byEmail); err != nil {
		return err
	}
	vouched, err := vouchedFor(ctx, s, id)
	if err != nil || !vouched {
		return err
	}
	found, err := s.ConnectionSubscriber().Query().
		Where(connectionsubscriber.ConnectionID(id), connectionsubscriber.EmailIn(lo.Keys(byEmail)...), covered(unverified())).All(ctx)
	if err != nil {
		return err
	}
	return m.contacts.VouchIn(ctx, s, id, addressesOf(found))
}

// keep writes the rows of byEmail, the Contact each address was last named with. What a repeated read of the
// service says again is not written. The Workspace lock leaves no other writer.
func (m *Module) keep(ctx context.Context, s *ent.Scoped, id int64, byEmail map[emailaddress.Address]int64) error {
	kept, err := s.ConnectionSubscriber().Query().
		Where(connectionsubscriber.ConnectionID(id), connectionsubscriber.EmailIn(lo.Keys(byEmail)...)).All(ctx)
	if err != nil {
		return err
	}
	added := lo.Assign(byEmail)
	for _, row := range kept {
		delete(added, row.Email)
		if contactID := byEmail[row.Email]; contactID != row.ContactID {
			if err := s.ConnectionSubscriber().UpdateOneID(row.ID).SetContactID(contactID).Exec(ctx); err != nil {
				return err
			}
		}
	}
	return s.ConnectionSubscriber().CreateBulk(lo.MapToSlice(added, func(email emailaddress.Address, contactID int64) *ent.ConnectionSubscriberScopedCreate {
		return s.ConnectionSubscriber().Create().SetConnectionID(id).SetEmail(email).SetContactID(contactID)
	})...).Exec(ctx)
}

// Told is what a Member is told of the subscribers of a Connection.
type Told struct {
	// Unverified is how many of them have an address that is not verified.
	Unverified int64
}

// Any reports whether the Connection id brought a subscriber whose consent is recorded.
func (m *Module) Any(ctx context.Context, s *ent.Scoped, id int64) (bool, error) {
	return s.ConnectionSubscriber().Query().Where(connectionsubscriber.ConnectionID(id), covered()).Exist(ctx)
}

// Read is what a Member is told of the subscribers of the Connection id, nil when it brought none.
func (m *Module) Read(ctx context.Context, s *ent.Scoped, id int64) (*Told, error) {
	brought, err := m.Any(ctx, s, id)
	if err != nil || !brought {
		return nil, err
	}
	left, err := s.ConnectionSubscriber().Query().
		Where(connectionsubscriber.ConnectionID(id), covered(unverified())).Count(ctx)
	if err != nil {
		return nil, err
	}
	return &Told{Unverified: int64(left)}, nil
}

// settleBatch is how many Contacts one transaction of a settling writes, each through the save path of a
// Contact and all under the Workspace lock; settleBudget is how many batches one run works, so that it
// fits the job's timeout.
const (
	settleBatch  = 100
	settleBudget = 20
)

// SettleArgs is the job that brings the Contacts of a Connection in line with its setting: On verifies
// its subscribers from the row after After, and off takes the word back from the Contacts that rest on
// it. Every change of the setting queues its own in its transaction.
type SettleArgs struct {
	jobkind.Workspace

	ConnectionID int64 `json:"connection_id"`
	On           bool  `json:"on"`
	After        int64 `json:"after"`
}

func (SettleArgs) Kind() string { return "connection_subscribers_settle" }

// QueueSettleIn queues the job for the Connection id, whose setting the transaction s is bound to turned
// on or off, or which it deleted.
func (m *Module) QueueSettleIn(ctx context.Context, s *ent.Scoped, id int64, on bool) error {
	return m.bus.EnqueueIn(ctx, s, SettleArgs{WorkspaceID: s.WorkspaceID(), ConnectionID: id, On: on}, nil)
}

// Settle runs the job: up to its budget of batches, each in a transaction of its own, and then queues
// the rest. A run that stopped half way is run again from its start and passes over what is done.
func (m *Module) Settle(ctx context.Context, s *ent.Scoped, args SettleArgs) error {
	for range settleBudget {
		more, err := m.settleBatch(ctx, s, &args)
		if err != nil || !more {
			return err
		}
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error { return m.bus.EnqueueIn(ctx, ts, args, nil) })
}

// settleBatch does one batch and says whether more may be left. It reads the setting under the Workspace
// lock: a job whose setting was changed again does nothing, since that change queued its own.
func (m *Module) settleBatch(ctx context.Context, s *ent.Scoped, args *SettleArgs) (more bool, err error) {
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked) error {
		ts := l.Scope()
		vouched, err := vouchedFor(ctx, ts, args.ConnectionID)
		if err != nil || vouched != args.On {
			return err
		}
		if args.On {
			more, err = m.verifyBatch(ctx, ts, args)
		} else {
			more, err = m.withdrawBatch(ctx, ts, args.ConnectionID)
		}
		return err
	})
	return more, err
}

// verifyBatch verifies the next subscribers. They came before somebody vouched for them, so their Events
// are history, which starts nothing (ADR 0044).
func (m *Module) verifyBatch(ctx context.Context, s *ent.Scoped, args *SettleArgs) (bool, error) {
	rows, err := s.ConnectionSubscriber().Query().
		Where(connectionsubscriber.ConnectionID(args.ConnectionID), connectionsubscriber.IDGT(args.After), covered(unverified())).
		Order(ent.Asc(connectionsubscriber.FieldID)).Limit(settleBatch).All(ctx)
	if err != nil || len(rows) == 0 {
		return false, err
	}
	if err := m.contacts.VouchIn(events.WithCause(ctx, events.Backfill()), s, args.ConnectionID, addressesOf(rows)); err != nil {
		return false, err
	}
	args.After = rows[len(rows)-1].ID
	return len(rows) == settleBatch, nil
}

// withdrawBatch takes the word for the Connection id back from the next Contacts that rest on it. One
// whose address another Connection brought, for which somebody still vouches, rests on that one. When
// none is left, the subscribers of a deleted Connection go.
func (m *Module) withdrawBatch(ctx context.Context, s *ent.Scoped, id int64) (bool, error) {
	ids, err := s.Contact().Query().Where(contact.EmailVerifiedConnectionID(id)).
		Order(ent.Asc(contact.FieldID)).Limit(settleBatch).IDs(ctx)
	if err != nil {
		return false, err
	}
	if len(ids) == 0 {
		return dropDeleted(ctx, s, id)
	}
	rows, err := s.ConnectionSubscriber().Query().Where(
		connectionsubscriber.ContactIDIn(ids...), connectionsubscriber.ConnectionIDNEQ(id), covered(),
		connectionsubscriber.HasConnectionWith(connection.SubscribersVouchedSinceNotNil(), connection.DiscardedAtIsNil()),
	).Order(ent.Desc(connectionsubscriber.FieldConnectionID)).All(ctx)
	if err != nil {
		return false, err
	}
	others := lo.SliceToMap(ids, func(id int64) (int64, int64) { return id, 0 })
	for _, row := range rows {
		others[row.ContactID] = row.ConnectionID
	}
	return true, m.contacts.WithdrawVouchIn(ctx, s, id, others)
}

// dropDeleted deletes the next subscribers of the Connection id if it is deleted, and says whether more
// may be left.
func dropDeleted(ctx context.Context, s *ent.Scoped, id int64) (bool, error) {
	kept, err := s.Connection().Query().Where(connection.ID(id)).Exist(ctx)
	if err != nil || kept {
		return false, err
	}
	ids, err := s.ConnectionSubscriber().Query().Where(connectionsubscriber.ConnectionID(id)).
		Order(ent.Asc(connectionsubscriber.FieldID)).Limit(settleBatch).IDs(ctx)
	if err != nil || len(ids) == 0 {
		return false, err
	}
	_, err = s.ConnectionSubscriber().Delete().Where(connectionsubscriber.IDIn(ids...)).Exec(ctx)
	return len(ids) == settleBatch, err
}

// vouchedFor reports whether somebody vouches for the subscribers of the Connection id. Nobody does for
// a deleted one's; a paused one keeps its setting.
func vouchedFor(ctx context.Context, s *ent.Scoped, id int64) (bool, error) {
	return s.Connection().Query().Where(connection.ID(id), connection.SubscribersVouchedSinceNotNil()).Exist(ctx)
}

func addressesOf(rows []*ent.ConnectionSubscriber) map[int64]emailaddress.Address {
	return lo.SliceToMap(rows, func(row *ent.ConnectionSubscriber) (int64, emailaddress.Address) { return row.ContactID, row.Email })
}

// unverified keeps the Contacts without a Verified address: one a person confirmed in a Captured message
// alone is verified for captured sends only, and gives way to the word (ADR 0058).
func unverified() predicate.Contact {
	return contact.Or(contact.EmailVerifiedAtIsNil(), contact.EmailVerifiedCaptured(true))
}

// covered keeps the subscribers a word for their Connection is about: those whose Contact holds the
// address still and is where, and whose consent to email is recorded and stands. A consent shown by a
// Captured message alone is none (ADR 0058).
func covered(where ...predicate.Contact) predicate.ConnectionSubscriber {
	return func(sel *sql.Selector) {
		people, consents := sql.Table(contact.Table), sql.Table(confirmation.Table)
		holder := sql.Dialect(sel.Dialect()).Select(people.C(contact.FieldID)).From(people).Where(sql.And(
			sql.ColumnsEQ(people.C(contact.FieldWorkspaceID), sel.C(connectionsubscriber.FieldWorkspaceID)),
			sql.ColumnsEQ(people.C(contact.FieldID), sel.C(connectionsubscriber.FieldContactID)),
			sql.ColumnsEQ(people.C(contact.FieldEmail), sel.C(connectionsubscriber.FieldEmail)),
		))
		for _, p := range where {
			p(holder)
		}
		consent := sql.Dialect(sel.Dialect()).Select(consents.C(confirmation.FieldID)).From(consents).Where(sql.And(
			sql.ColumnsEQ(consents.C(confirmation.FieldWorkspaceID), sel.C(connectionsubscriber.FieldWorkspaceID)),
			sql.EQ(consents.C(confirmation.FieldChannel), string(channels.Email)),
			sql.ColumnsEQ(consents.C(confirmation.FieldDestination), sel.C(connectionsubscriber.FieldEmail)),
			sql.EQ(consents.C(confirmation.FieldCaptured), false),
		))
		sel.Where(sql.And(sql.Exists(holder), sql.Exists(consent)))
	}
}
