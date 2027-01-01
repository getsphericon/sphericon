// Package contactlock is the one row lock that orders the writes about one Contact: an Enrollment
// made or ended (#751), a change of its Tags or of its Custom fields recorded as a System event
// (#897), its Erasure. Each takes it first and holds it to the end of its transaction, so two of
// them run one after the other and each reads what the other committed.
//
// First means before any other row about the Contact, an Enrollment's above all (#811): a
// transaction that writes an Enrollment and then the Contact (a tag step, an Erasure) and one that
// locks the Contact and then ends the Enrollment (an exit Event) would otherwise wait for each
// other, and Postgres would abort one of them.
package contactlock

import (
	"context"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Locked stands for the Contact's row locked by Lock to the end of the transaction (ADR 0108): a
// write the lock orders (the making of an Enrollment) takes it, so it cannot be made before the lock
// is taken. Only this package makes one.
type Locked struct {
	contact *ent.Contact
}

// Contact is the Contact as read under the lock.
func (l Locked) Contact() *ent.Contact { return l.contact }

// Module takes the Contact's row lock. It holds nothing: every call takes the scope whose
// transaction the lock is held to the end of.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// Lock reads the Contact under FOR NO KEY UPDATE, to the end of the transaction s is bound to. Not
// FOR UPDATE: a row that references the Contact (an Event stored for it, the Outbound message of a
// step's send) takes the key-share lock, which this one leaves free, so neither an Events consumer
// nor a send in flight ever waits for it. The update of the Contact that follows takes the same
// lock anyway. An ent not-found error when the Contact is not in the Workspace.
func (m *Module) Lock(ctx context.Context, s *scoped.Scoped, contactID int64) (Locked, error) {
	return lock(ctx, s, contactID, entsql.LockNoKeyUpdate)
}

// LockAll is Lock of several Contacts, those of contactIDs that are in the Workspace, in the order of
// their ids, so two calls that share some of them wait for each other and never deadlock. A transaction
// that locks several one by one in another order (a page of a customer Import) can deadlock with it:
// Postgres then aborts one of the two, which writes nothing.
func (m *Module) LockAll(ctx context.Context, s *scoped.Scoped, contactIDs []int64) ([]Locked, error) {
	q := s.Contact().Query().Where(contact.IDIn(contactIDs...)).Order(ent.Asc(contact.FieldID))
	q.Modify(func(sel *entsql.Selector) { sel.For(entsql.LockNoKeyUpdate) })
	cs, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(cs, func(c *ent.Contact, _ int) Locked { return Locked{contact: c} }), nil
}

// LockForErasure also waits for a Contact's referencing facts to commit, so a subsequent
// eligibility check can see them before an Erasure deletes them.
func (m *Module) LockForErasure(ctx context.Context, s *scoped.Scoped, contactID int64) (Locked, error) {
	return lock(ctx, s, contactID, entsql.LockUpdate)
}

func lock(ctx context.Context, s *scoped.Scoped, contactID int64, strength entsql.LockStrength) (Locked, error) {
	q := s.Contact().Query().Where(contact.ID(contactID))
	q.Modify(func(sel *entsql.Selector) { sel.For(strength) })
	c, err := q.Only(ctx)
	if err != nil {
		return Locked{}, err
	}
	return Locked{contact: c}, nil
}

// Referenced is contactID while the Contact is in the Workspace, read under FOR KEY SHARE, the lock
// the foreign key of a row that references it takes, so the Contact cannot go before that row
// commits (ADR 0106); 0 when it is gone already (erased between a send and the click on its link).
// A row keyed by its Destination is then written unlinked, rather than violating the foreign key.
// contactID 0 is 0.
func (m *Module) Referenced(ctx context.Context, s *scoped.Scoped, contactID int64) (int64, error) {
	if contactID == 0 {
		return 0, nil
	}
	ids, err := referenced(s, contact.ID(contactID)).IDs(ctx)
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	return contactID, nil
}

// Reference reads the Contact matching by under FOR KEY SHARE for a fact about to reference it.
// An ent not-found means the Contact was erased or the destination has no owner.
func (m *Module) Reference(ctx context.Context, s *scoped.Scoped, by predicate.Contact) (*ent.Contact, error) {
	return referenced(s, by).Only(ctx)
}

// ReferenceAll is Reference of every Contact matching by.
func (m *Module) ReferenceAll(ctx context.Context, s *scoped.Scoped, by predicate.Contact) ([]*ent.Contact, error) {
	return referenced(s, by).All(ctx)
}

// Holder is the Contact whose address (on email) or phone (on sms) destination is, read as
// Reference reads it; nil when none has it. A Telegram chat is held through its Bindings, by no
// column of the Contact: nil there too.
func (m *Module) Holder(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination string) (*ent.Contact, error) {
	var holds predicate.Contact
	switch channel {
	case channels.Email:
		address, err := emailaddress.Parse(destination)
		if err != nil {
			return nil, nil //nolint:nilerr // no Contact holds what is no address
		}
		holds = contact.Email(address)
	case channels.SMS, channels.WhatsApp:
		holds = contact.Phone(destination)
	case channels.Telegram:
		return nil, nil
	}
	c, err := m.Reference(ctx, s, holds)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return c, err
}

func referenced(s *scoped.Scoped, by predicate.Contact) *ent.ContactQuery {
	q := s.Contact().Query().Where(by)
	q.Modify(func(sel *entsql.Selector) { sel.For(entsql.LockKeyShare) })
	return q
}
