package integrations

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// RecordDeliveryNotice records when a notice arrived, in the transaction that accepted it. It is the
// one thing an Integration keeps of what its provider says (ADR 0327): the route's own. Concurrent
// callbacks preserve the latest receipt even if they finish in a different order.
func (m *Ingest) RecordDeliveryNotice(ctx context.Context, s *scoped.Scoped, id int64, receivedAt time.Time) error {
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

// RecordNumberlessMessage records that a WhatsApp message came to the Integration without the
// number of a person known by their user id (ADR 0155), at receivedAt.
func (m *Ingest) RecordNumberlessMessage(ctx context.Context, s *scoped.Scoped, id int64, receivedAt time.Time) error {
	return s.IntegrationProviderState().Update().
		Where(
			integrationproviderstate.IntegrationID(id),
			integrationproviderstate.Or(
				integrationproviderstate.NumberlessMessageAtIsNil(),
				integrationproviderstate.NumberlessMessageAtLT(receivedAt),
			),
		).
		SetNumberlessMessageAt(receivedAt).
		Exec(ctx)
}
