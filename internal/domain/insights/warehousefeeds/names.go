package warehousefeeds

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
)

// The names of the Broadcasts and the Automations, tables sent whole (definition.whole). An archived one is
// sent too, since what it sent stays in the other tables. Neither is ever deleted (ADR 0100), and neither
// table is about a person, so no removal takes a row out of them.

func broadcastNames(ctx context.Context, s *scoped.Scoped, after int64, limit int, version int64) ([]record, error) {
	broadcasts, err := s.Broadcast().QueryWithArchived().Where(broadcast.IDGT(after)).Order(ent.Asc(broadcast.FieldID)).Limit(limit).All(ctx)
	return wholeOf(broadcasts, err, func(b *ent.Broadcast) (int64, *v1.WarehouseRow) {
		return b.ID, &v1.WarehouseRow{Row: &v1.WarehouseRow_Broadcast{Broadcast: rowsOf.Broadcast(b, version)}}
	})
}

func automationNames(ctx context.Context, s *scoped.Scoped, after int64, limit int, version int64) ([]record, error) {
	automations, err := s.Automation().QueryWithArchived().Where(automation.IDGT(after)).Order(ent.Asc(automation.FieldID)).Limit(limit).All(ctx)
	return wholeOf(automations, err, func(a *ent.Automation) (int64, *v1.WarehouseRow) {
		return a.ID, &v1.WarehouseRow{Row: &v1.WarehouseRow_Automation{Automation: rowsOf.Automation(a, version)}}
	})
}

// wholeOf are the records of a table sent whole, of what its query read.
func wholeOf[T any](read []T, err error, row func(of T) (id int64, row *v1.WarehouseRow)) ([]record, error) {
	if err != nil {
		return nil, err
	}
	return lo.Map(read, func(of T, _ int) record {
		id, row := row(of)
		return record{at: analyticsstore.Mark{Last: id}, row: row}
	}), nil
}
