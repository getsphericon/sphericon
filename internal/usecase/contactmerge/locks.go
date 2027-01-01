package contactmerge

import (
	"cmp"
	"context"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts/contactsunchecked"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// Lock deliveries before their referenced Contact. A confirmation locks the Contact
// before its consent stamp, while opt-outs reference it after holding the stamp.
// Take NO KEY UPDATE first so both orders work, upgrading to FOR UPDATE only after
// holding the stamps. Recheck tentative reads before moving history.
// The User a Contact refers to comes before all of them, as in the User's deletion and the Instance
// activity: the foreign key of the moved reference needs the User's row once the Contacts are locked.
func (u *UseCase) lockedPlan(ctx context.Context, s *scoped.Scoped, id int64, choice Choice) (*plan, error) {
	users, err := u.holdUsers(ctx, s, id, choice)
	if err != nil {
		return nil, err
	}
	deliveries := func() *ent.BusinessEventDeliveryQuery {
		return s.BusinessEventDelivery().Query().Where(businesseventdelivery.IdentifiedContact(choice.OtherID)).Order(ent.Asc(businesseventdelivery.FieldID))
	}
	held, err := deliveries().ForUpdate().IDs(ctx)
	if err != nil {
		return nil, err
	}
	tentative, err := u.holdCopies(ctx, s, id, choice)
	if err != nil {
		return nil, err
	}
	p, err := u.plan(ctx, s, id, choice)
	if err != nil {
		return nil, err
	}
	current, err := deliveries().IDs(ctx)
	if err != nil {
		return nil, err
	}
	if !slices.Equal(held, current) || !slices.Equal(tentative, p.copies) || !slices.Equal(users, usersOf(p.pair)) {
		return nil, ErrChanged
	}
	return p, nil
}

// holdUsers holds the Users the pair refers to against their deletion, in the order of their ids, and
// returns the ids. Key share is enough: only a deletion, or a change of the User's email, waits for it.
func (u *UseCase) holdUsers(ctx context.Context, s *scoped.Scoped, id int64, choice Choice) ([]int64, error) {
	pair, err := s.Contact().Query().Where(contact.IDIn(id, choice.OtherID), contact.UserIDNotNil()).
		Order(ent.Asc(contact.FieldUserID)).All(ctx)
	if err != nil {
		return nil, err
	}
	ids := lo.Map(pair, func(c *ent.Contact, _ int) int64 { return *c.UserID })
	for _, userID := range ids {
		// A User deleted since the read took their Contact along, which the lock of the Contacts finds.
		if _, err := u.owners.Users.HoldIn(ctx, s, userID); err != nil && !ent.IsNotFound(err) {
			return nil, err
		}
	}
	return ids, nil
}

// usersOf are the Users the locked pair refers to. A plan has at most one (ErrTwoUsers).
func usersOf(pair contactsunchecked.Merge) []int64 {
	return lo.FilterMap([]*ent.Contact{pair.Survivor, pair.Other}, func(c *ent.Contact, _ int) (int64, bool) {
		return lo.FromPtr(c.UserID), c.UserID != nil
	})
}

func (u *UseCase) holdCopies(ctx context.Context, s *scoped.Scoped, id int64, choice Choice) ([]copyRefusal, error) {
	if id == choice.OtherID {
		return nil, ErrInvalidPair
	}
	locked, err := u.locks.LockAll(ctx, s, []int64{id, choice.OtherID})
	if err != nil {
		return nil, err
	}
	if len(locked) != 2 {
		return nil, ErrContactNotFound
	}
	a, b := locked[0].Contact(), locked[1].Contact()
	if a.ID != id {
		a, b = b, a
	}
	p := &plan{pair: contactsunchecked.Merge{Survivor: a, Other: b, TakeEmail: choice.TakeEmail, TakePhone: choice.TakePhone}}
	if err := u.destinations(ctx, s, p); err != nil {
		return nil, err
	}
	// Overlapping merges may copy the same scopes from histories recorded
	// in a different order. Take their common stamps in one order too.
	keys := make([]consentstamps.Key, 0, len(p.copies))
	for _, r := range p.copies {
		source := r.source
		if source.IsZero() {
			source = sendingsource.Everything()
		}
		keys = append(keys, consentstamps.Key{Channel: r.channel, Destination: r.to, Source: source})
	}
	slices.SortFunc(keys, func(a, b consentstamps.Key) int {
		return cmp.Or(cmp.Compare(a.Channel, b.Channel), cmp.Compare(a.Destination, b.Destination), cmp.Compare(a.Source.String(), b.Source.String()))
	})
	for _, key := range slices.Compact(keys) {
		if _, err := u.stamps.Hold(ctx, s, key); err != nil {
			return nil, err
		}
	}
	return p.copies, nil
}
