package integrations

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
)

// RecordDeliveryNotice records when a notice arrived, in the transaction that accepted it. It is the
// one thing an Integration keeps of what its provider says (ADR 0327): the route's own. Concurrent
// callbacks preserve the latest receipt even if they finish in a different order.
func (m *Module) RecordDeliveryNotice(ctx context.Context, s *ent.Scoped, id int64, receivedAt time.Time) error {
	return s.IntegrationProviderState().Update().
		Where(
			integrationproviderstate.IntegrationID(id),
			integrationproviderstate.Or(
				integrationproviderstate.LastDeliveryNoticeAtIsNil(),
				integrationproviderstate.LastDeliveryNoticeAtLT(receivedAt),
			),
		).
		SetLastDeliveryNoticeAt(receivedAt).
		Exec(ctx)
}
