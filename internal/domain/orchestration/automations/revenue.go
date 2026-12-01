package automations

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// WithRevenue is an Automation and what it earned: the Orders credited to it and their net
// revenue in the Reporting currency (ADR 0064), read through the orders module, and that revenue
// over its tracked messages (ADR 0191). The Automation is a field, not embedded: an embedded entity
// would promote its client's operations onto this value.
type WithRevenue struct {
	Automation          *ent.Automation
	Revenue             orders.Revenue
	RevenuePerRecipient orders.PerRecipient
}

// ListWithRevenue is List with the revenue and the Revenue per recipient of each Automation of the
// page, read in grouped queries whatever the page's size.
func (m *Module) ListWithRevenue(ctx context.Context, s *ent.Scoped, p pagination.Params, f ListFilter) (pagination.Page[WithRevenue], error) {
	page, err := m.List(ctx, s, p, f)
	if err != nil {
		return pagination.Page[WithRevenue]{}, err
	}
	earned, err := m.revenuesOf(ctx, s, lo.Map(page.Items, func(a *ent.Automation, _ int) int64 { return a.ID }))
	if err != nil {
		return pagination.Page[WithRevenue]{}, err
	}
	return page.Map(earned), nil
}

// GetWithRevenue is Get with the Automation's revenue and Revenue per recipient.
func (m *Module) GetWithRevenue(ctx context.Context, s *ent.Scoped, id int64) (WithRevenue, error) {
	a, err := m.Get(ctx, s, id)
	if err != nil {
		return WithRevenue{}, err
	}
	earned, err := m.revenuesOf(ctx, s, []int64{a.ID})
	if err != nil {
		return WithRevenue{}, err
	}
	return earned(a), nil
}

// revenuesOf reads the revenue and the tracked messages of the given Automations, and returns
// what pairs each of them with its own.
func (m *Module) revenuesOf(ctx context.Context, s *ent.Scoped, ids []int64) (func(*ent.Automation) WithRevenue, error) {
	figures, err := m.revenues.CreditedToAutomations(ctx, s, ids...)
	if err != nil {
		return nil, err
	}
	tracked, err := trackedOf(ctx, s, ids)
	if err != nil {
		return nil, err
	}
	return func(a *ent.Automation) WithRevenue {
		return WithRevenue{Automation: a, Revenue: figures.Of(a.ID), RevenuePerRecipient: figures.PerRecipient(a.ID, tracked.of(a.ID))}
	}, nil
}
