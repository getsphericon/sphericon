package integrations

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
)

// RecordDeliveryNotice records when a notice arrived, in the transaction that accepted it.
// Concurrent callbacks preserve the latest receipt even if they finish in a different order.
func (m *Module) RecordDeliveryNotice(ctx context.Context, s *ent.Scoped, id int64, receivedAt time.Time) error {
	return stateOf(s, id).
		Where(integrationproviderstate.Or(
			integrationproviderstate.LastDeliveryNoticeAtIsNil(),
			integrationproviderstate.LastDeliveryNoticeAtLT(receivedAt),
		)).
		SetLastDeliveryNoticeAt(receivedAt).
		Modify(func(a *ent.ScopedAssign) {
			// raw sql: Ent has no typed assignment that preserves the current credentials fence.
			a.Set(integrationproviderstate.FieldUpdatedAt, sql.ExprFunc(func(b *sql.Builder) {
				b.Ident(integrationproviderstate.FieldUpdatedAt)
			}))
		}).
		Exec(ctx)
}
