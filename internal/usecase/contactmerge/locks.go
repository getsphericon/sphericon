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

// Delivery processors and consent writers lock their own rows before referencing
// the Contact. Follow that order, then check the tentative reads again under the
// two Contact locks. Never wait for a newly discovered dependency under those locks.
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
	a, err := s.Contact().Get(ctx, id)
	if ent.IsNotFound(err) {
		return nil, ErrContactNotFound
	}
	if err != nil {
		return nil, err
	}
	b, err := s.Contact().Get(ctx, choice.OtherID)
	if ent.IsNotFound(err) {
		return nil, ErrContactNotFound
	}
	if err != nil {
		return nil, err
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
