// Package connectionsubscribers keeps which email addresses the service of a Connection said are
// subscribed, and verifies them on a click of the person that the service recorded, or while an Owner or
// Admin vouches for that Connection's subscribers (ADR 0428). The setting is the Connection's (connections),
// the fact and its Event the Contact's (contacts), and the consent the Confirmation's: only an address with
// one is ever verified here.
package connectionsubscribers

import (
	"cmp"
	"context"
	"maps"
	"time"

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
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// The unique constraint of the table (ADR 0106): one row per address of a Connection.
var _ = db.Declare(
	db.Fault("connectionsubscriber_workspace_id_connection_id_email", "keep reads the rows of the addresses under the Workspace lock before it adds one"),
)

// Module records and verifies the subscribers of the Connections.
type Module struct {
	bus      *events.Bus
	contacts *contacts.Module
	now      func() time.Time
}

// New builds the module over the bus its batches open their transactions on and the Contacts it verifies,
// with the Instance clock.
func New(bus *events.Bus, people *contacts.Module, now func() time.Time) *Module {
	return &Module{bus: bus, contacts: people, now: now}
}

// Saying is what one record of a service says of an address.
type Saying struct {
	// Record is the service's own id of the record, empty for the answer to a form.
	Record string
	// Email is empty of a record that names no address any more.
	Email emailaddress.Address
	// Subscribed says that the record calls the address subscribed.
	Subscribed bool
	// ContactID is the Contact that consent was recorded for, 0 when it was for none.
	ContactID int64
	// Refused says that the person left the list, which a record without an answer does not.
	Refused bool
	// Click is the click in an email to the address that the record says the person made, nil when it says
	// nothing of one, which takes none back.
	Click *Click
}

// Click is a person's click in an email to their address, as a service recorded it.
type Click struct {
	// At is the zero time when the service does not say it.
	At time.Time
}

// after reports whether the click is another than the one read before it, at last. One without a time is
// told from no other. The database keeps last to the microsecond.
func (c *Click) after(last *time.Time) bool {
	return last == nil || c.At.Truncate(time.Microsecond).After(*last)
}

// Covered is the Contact of each address a word for the Connection was about before a write of it.
type Covered map[emailaddress.Address]int64

// CoveredIn reads which of the addresses a word for the Connection id is about, before the Contacts and the
// consent of what the service says are written (Report.Before). What is no address is about nobody.
func (m *Module) CoveredIn(ctx context.Context, s *ent.Scoped, id int64, emails []string) (Covered, error) {
	addresses := lo.FilterMap(emails, func(email string, _ int) (emailaddress.Address, bool) {
		address, err := emailaddress.Parse(email)
		return address, err == nil
	})
	if len(addresses) == 0 {
		return nil, nil
	}
	rows, err := s.ConnectionSubscriber().Query().
		Where(connectionsubscriber.ConnectionID(id), connectionsubscriber.EmailIn(addresses...), covered()).All(ctx)
	return lo.SliceToMap(rows, func(row *ent.ConnectionSubscriber) (emailaddress.Address, int64) { return row.Email, row.ContactID }), err
}

// Report is what a service said at once, in its order.
type Report struct {
	Before  Covered
	Sayings []Saying
}

// RecordIn keeps what the service of the Connection id said of its subscribers, once their Contacts and
// their consent are written. It verifies the addresses whose person made a click the service had not told of
// before, and then those it made subscribers of while somebody vouches for them. An address that was covered
// before is not verified on that word again: the customer's server may have taken its verification back
// since (ADR 0428). One whose person left the list is no subscriber any more, and stays
// verified if it was, as when they take their consent back: whose address it is did not change.
//
// It runs in the transaction s is bound to, which holds the Workspace lock, so a change of the setting
// sees either the rows of this one or is seen by it. The Events of the addresses are of the cause of ctx.
func (m *Module) RecordIn(ctx context.Context, s *ent.Scoped, id int64, report Report) error {
	if len(report.Sayings) == 0 {
		return nil
	}
	subscribed, err := m.keep(ctx, s, id, report.Sayings)
	if err != nil || len(subscribed) == 0 {
		return err
	}
	// Before the word, which the person's own proof is stronger than.
	if err := m.verifyClicked(ctx, s, id, report.Sayings); err != nil {
		return err
	}
	vouched, err := vouchedFor(ctx, s, id)
	if err != nil || !vouched {
		return err
	}
	found, err := s.ConnectionSubscriber().Query().
		Where(connectionsubscriber.ConnectionID(id), connectionsubscriber.EmailIn(subscribed...), covered(unverified())).All(ctx)
	if err != nil {
		return err
	}
	return m.contacts.VouchIn(ctx, s, id, addressesOf(lo.Reject(found, func(row *ent.ConnectionSubscriber, _ int) bool {
		return report.Before[row.Email] == row.ContactID
	})))
}

// verifyClicked verifies the subscribers whose click is another than the last one read of them, and keeps
// that it was read: the customer's server may take the verification back, and the same record read again does
// not undo that. A click of a person whose consent does not stand is not read, so it counts once it does.
//
// A click is known as read per Connection and as long as its row stands: after a server's false, another
// Connection to the same store verifies again, and so does a record that stops and starts naming the person
// subscribed. A false given before the first read does not outweigh the click.
func (m *Module) verifyClicked(ctx context.Context, s *ent.Scoped, id int64, sayings []Saying) error {
	clicks := map[emailaddress.Address]*Click{}
	for _, say := range sayings {
		if say.ContactID != 0 && say.Click != nil && (clicks[say.Email] == nil || say.Click.At.After(clicks[say.Email].At)) {
			clicks[say.Email] = say.Click
		}
	}
	if len(clicks) == 0 {
		return nil
	}
	rows, err := s.ConnectionSubscriber().Query().
		Where(connectionsubscriber.ConnectionID(id), connectionsubscriber.EmailIn(lo.Keys(clicks)...), covered()).All(ctx)
	if err != nil {
		return err
	}
	rows = lo.Filter(rows, func(row *ent.ConnectionSubscriber, _ int) bool { return clicks[row.Email].after(row.EmailProvenAt) })
	for _, row := range rows {
		at := clicks[row.Email].At
		if at.IsZero() {
			at = m.now()
		}
		if err := s.ConnectionSubscriber().UpdateOneID(row.ID).SetEmailProvenAt(at.Truncate(time.Microsecond)).Exec(ctx); err != nil {
			return err
		}
	}
	return m.contacts.VerifyClickedIn(ctx, s, addressesOf(rows))
}

// keep brings the rows of the addresses in line with the sayings, one after the other, and returns the
// addresses that are subscribed. A record speaks for one address, so what it said of another ends. One that
// says nothing of the list ends only what it said itself: a service may keep its customers and its list
// apart. The Workspace lock leaves no other writer.
//
// The click read of a record at one address goes with it to the next: a store may keep its time when the
// address changes, and nobody clicked in the new one. An address the record names before its Contact holds it
// is kept for that, with the Contact of the one before, whom no word or click reaches there yet (covered).
func (m *Module) keep(ctx context.Context, s *ent.Scoped, id int64, sayings []Saying) ([]emailaddress.Address, error) {
	type said struct {
		record    string
		contactID int64
		// clicked is the time of the last click read, zero when none was.
		clicked time.Time
	}
	saidIn := func(row *ent.ConnectionSubscriber) said {
		return said{record: row.Record, contactID: row.ContactID, clicked: lo.FromPtr(row.EmailProvenAt)}
	}
	// The answers to forms have no record.
	records := lo.FilterMap(sayings, func(say Saying, _ int) (string, bool) { return say.Record, say.Record != "" })
	rows, err := s.ConnectionSubscriber().Query().Where(connectionsubscriber.ConnectionID(id), connectionsubscriber.Or(
		connectionsubscriber.EmailIn(lo.Map(sayings, func(say Saying, _ int) emailaddress.Address { return say.Email })...),
		connectionsubscriber.RecordIn(records...),
	)).All(ctx)
	if err != nil {
		return nil, err
	}
	now := lo.SliceToMap(rows, func(row *ent.ConnectionSubscriber) (emailaddress.Address, said) {
		return row.Email, saidIn(row)
	})
	for _, say := range sayings {
		if say.Record != "" {
			maps.DeleteFunc(now, func(email emailaddress.Address, standing said) bool {
				return standing.record == say.Record && email != say.Email
			})
		}
		standing, stands := now[say.Email]
		// elsewhere is what the record said of another address whose click was read, the newest one.
		var elsewhere said
		for _, row := range rows {
			if say.Record != "" && row.Record == say.Record && row.Email != say.Email && saidIn(row).clicked.After(elsewhere.clicked) {
				elsewhere = saidIn(row)
			}
		}
		switch {
		case say.ContactID != 0:
			// An answer to a form leaves the record that speaks for the address.
			next := said{record: cmp.Or(say.Record, standing.record), contactID: say.ContactID, clicked: standing.clicked}
			if next.contactID != standing.contactID && next.record != standing.record {
				// The click read was another person's.
				next.clicked = time.Time{}
			}
			if elsewhere.clicked.After(next.clicked) {
				next.clicked = elsewhere.clicked
			}
			now[say.Email] = next
		case say.Subscribed && !stands && !elsewhere.clicked.IsZero():
			now[say.Email] = elsewhere
		case stands && !say.Subscribed && (say.Refused || standing.record == say.Record):
			delete(now, say.Email)
		}
	}
	subscribed := lo.Keys(now)
	var gone []int64
	for _, row := range rows {
		next, stands := now[row.Email]
		delete(now, row.Email)
		switch {
		case !stands:
			gone = append(gone, row.ID)
		case next != saidIn(row):
			update := s.ConnectionSubscriber().UpdateOneID(row.ID).SetRecord(next.record).SetContactID(next.contactID)
			if next.clicked.IsZero() {
				update.ClearEmailProvenAt()
			} else {
				update.SetEmailProvenAt(next.clicked)
			}
			if err := update.Exec(ctx); err != nil {
				return nil, err
			}
		}
	}
	if len(gone) != 0 {
		if _, err := s.ConnectionSubscriber().Delete().Where(connectionsubscriber.IDIn(gone...)).Exec(ctx); err != nil {
			return nil, err
		}
	}
	return subscribed, s.ConnectionSubscriber().CreateBulk(lo.MapToSlice(now, func(email emailaddress.Address, added said) *ent.ConnectionSubscriberScopedCreate {
		return s.ConnectionSubscriber().Create().SetConnectionID(id).SetEmail(email).SetRecord(added.record).SetContactID(added.contactID).
			SetNillableEmailProvenAt(lo.EmptyableToPtr(added.clicked))
	})...).Exec(ctx)
}

// Told is what a Member is told of the subscribers of a Connection.
type Told struct {
	// Unverified is how many of them have an address that is not verified.
	Unverified int64
	// Applying says that a job still brings their addresses in line with the setting.
	Applying bool
}

// ApplyingIn reports whether a job still brings the addresses of the Connection id in line with its setting,
// as the bus transaction s is bound to sees it. A job that failed for good is over.
func (m *Module) ApplyingIn(ctx context.Context, s *ent.Scoped, id int64) (bool, error) {
	return m.bus.UnfinishedIn(ctx, s, SettleArgs{}.Kind(), map[string]any{jobkind.WorkspaceArg: s.WorkspaceID(), settleConnectionArg: id})
}

// Unread reports whether an address holds a consent that the service named source brought and that the
// Connection id has no subscriber for.
func (m *Module) Unread(ctx context.Context, s *ent.Scoped, id int64, source string) (bool, error) {
	return s.Confirmation().Query().Where(
		confirmation.ChannelEQ(channels.Email), confirmation.Source(source), confirmation.Captured(false),
		func(sel *sql.Selector) {
			people, kept := sql.Table(contact.Table), sql.Table(connectionsubscriber.Table)
			holder := sql.Dialect(sel.Dialect()).Select(people.C(contact.FieldID)).From(people).Where(sql.And(
				sql.ColumnsEQ(people.C(contact.FieldWorkspaceID), sel.C(confirmation.FieldWorkspaceID)),
				sql.ColumnsEQ(people.C(contact.FieldEmail), sel.C(confirmation.FieldDestination)),
			))
			row := sql.Dialect(sel.Dialect()).Select(kept.C(connectionsubscriber.FieldID)).From(kept).Where(sql.And(
				sql.ColumnsEQ(kept.C(connectionsubscriber.FieldWorkspaceID), sel.C(confirmation.FieldWorkspaceID)),
				sql.EQ(kept.C(connectionsubscriber.FieldConnectionID), id),
				sql.ColumnsEQ(kept.C(connectionsubscriber.FieldEmail), sel.C(confirmation.FieldDestination)),
			))
			sel.Where(sql.And(sql.Exists(holder), sql.NotExists(row)))
		},
	).Exist(ctx)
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
// it, After being the last of those it could not change. Every change of the setting queues its own in its
// transaction.
type SettleArgs struct {
	jobkind.Workspace

	ConnectionID int64 `json:"connection_id"`
	On           bool  `json:"on"`
	After        int64 `json:"after"`
}

// settleConnectionArg is SettleArgs' connection_id, as a job's args name it.
const settleConnectionArg = "connection_id"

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
			more, err = m.withdrawBatch(ctx, ts, args)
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
// none is left, the subscribers of a deleted Connection go. Every batch either changes a Contact, which
// then rests on the word no more, or passes over those it read, so the job ends.
func (m *Module) withdrawBatch(ctx context.Context, s *ent.Scoped, args *SettleArgs) (bool, error) {
	id := args.ConnectionID
	// The release before this one writes another proof and leaves the Connection's id, which then says
	// nothing (ADR 0368).
	ids, err := s.Contact().Query().Where(
		contact.EmailVerifiedConnectionID(id), contact.EmailVerifiedViaEQ(emailverifiedvia.Connection), contact.IDGT(args.After)).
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
	changed, err := m.contacts.WithdrawVouchIn(ctx, s, id, others)
	if changed == 0 {
		args.After = ids[len(ids)-1]
	}
	return true, err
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
