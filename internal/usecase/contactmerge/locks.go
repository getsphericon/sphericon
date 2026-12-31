package contactmerge

import (
	"cmp"
	"context"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts/contactsunchecked"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// Lock deliveries before their referenced Contact. A confirmation locks the Contact
// before its consent stamp, while opt-outs reference it after holding the stamp.
// Take NO KEY UPDATE first so both orders work, upgrading to FOR UPDATE only after
// holding the stamps. Recheck tentative reads before moving history.
func (u *UseCase) lockedPlan(ctx context.Context, s *ent.Scoped, id int64, choice Choice) (*plan, error) {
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
	if !slices.Equal(held, current) || !slices.Equal(tentative, p.copies) {
		return nil, ErrChanged
	}
	return p, nil
}

func (u *UseCase) holdCopies(ctx context.Context, s *ent.Scoped, id int64, choice Choice) ([]copyRefusal, error) {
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
