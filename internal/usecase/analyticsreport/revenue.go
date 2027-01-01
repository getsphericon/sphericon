package analyticsreport

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
)

// Revenue reads the revenue of the Orders the Workspace behind s sent to Sphericon (ADR 0064)
// over the Report days of p in its time zone. The orders module reads it.
func (m *UseCase) Revenue(ctx context.Context, s *scoped.Scoped, p reportday.Period) (*orders.WorkspaceRevenue, error) {
	return readOver(ctx, m, s, p, func(ctx context.Context, s *scoped.Scoped, days reportday.Window) (*orders.WorkspaceRevenue, error) {
		return m.revenues.WorkspaceRevenueOver(ctx, s, days, days.Steps())
	})
}
