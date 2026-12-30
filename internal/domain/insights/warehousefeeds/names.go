package warehousefeeds

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
)

// The names of the Broadcasts and the Automations, tables sent whole (definition.whole). An archived one is
// sent too, since what it sent stays in the other tables. Neither is ever deleted (ADR 0100), and neither
// table is about a person, so no removal takes a row out of them.

func broadcastNames(ctx context.Context, s *ent.Scoped, after int64, limit int, version int64) ([]record, error) {
	broadcasts, err := s.Broadcast().QueryWithArchived().Where(broadcast.IDGT(after)).Order(ent.Asc(broadcast.FieldID)).Limit(limit).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]record, len(broadcasts))
	for i, b := range broadcasts {
		row := rowsOf.Broadcast(b)
		row.Version = version
		out[i] = record{at: analyticsstore.Mark{Last: b.ID}, row: &v1.WarehouseRow{Row: &v1.WarehouseRow_Broadcast{Broadcast: row}}}
	}
	return out, nil
}

func automationNames(ctx context.Context, s *ent.Scoped, after int64, limit int, version int64) ([]record, error) {
	automations, err := s.Automation().QueryWithArchived().Where(automation.IDGT(after)).Order(ent.Asc(automation.FieldID)).Limit(limit).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]record, len(automations))
	for i, a := range automations {
		row := rowsOf.Automation(a)
		row.Version = version
		out[i] = record{at: analyticsstore.Mark{Last: a.ID}, row: &v1.WarehouseRow{Row: &v1.WarehouseRow_Automation{Automation: row}}}
	}
	return out, nil
}
