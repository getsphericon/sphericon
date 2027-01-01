package warehousefeeds

import (
	"context"
	"fmt"
	"maps"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/warehouse"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds/warehouserows"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// definition is a table of a feed: what of the app goes into it. Its name, its columns and their types are
// the contract's (warehouse.Tables). A new table is a constant of warehousefeedstate.Table, a
// method of warehouserows.Converter and a definition here, which sets one of rows and whole. A feed that was turned
// on before gains the table by itself (Module.takeUp).
type definition struct {
	// removed is what the log of removals calls a deleted row of the table. An erased Contact leaves every table
	// beside it.
	removed analyticsremovalkind.Kind
	// rows is of a table followed by the write stamp: it reads the rows written within the span, in the
	// order they were written.
	rows func(ctx context.Context, s *scoped.Scoped, span analyticsstore.Span) ([]record, error)
	// whole is of a table of names, few enough to be sent whole in each run, so that it has no write stamp:
	// it reads the rows with an id above after, by id, limit of them at most. All take version, a
	// transaction's id taken before the read (analyticsstore.Removals.Stamp), so that what a later run
	// read wins, a rename included. A row that is gone is sent no more, and leaves the database by the
	// removal its delete records.
	whole func(ctx context.Context, s *scoped.Scoped, after int64, limit int, version int64) ([]record, error)
	// columnsGained counts how often the table gained columns of the contract that the rows sent before lack. Raise
	// it by one with the columns: a table that was filled with fewer is then loaded anew (Module.takeUp), which also
	// takes out of it what an earlier release left behind.
	columnsGained int
}

// record is a row of a table and its place: among those written, or by id in a table sent whole.
type record struct {
	at  analyticsstore.Mark
	row *v1.WarehouseRow
}

var rowsOf = &warehouserows.ConverterImpl{}

func definitionOf(table warehousefeedstate.Table) definition {
	switch table {
	case warehousefeedstate.Contacts:
		// 1: the first and the last Source.
		return definition{removed: analyticsremovalkind.ContactMerged, rows: contactRows, columnsGained: 1}
	case warehousefeedstate.Tags:
		return definition{removed: analyticsremovalkind.Tag, whole: tagNames}
	case warehousefeedstate.Broadcasts:
		return definition{whole: broadcastNames}
	case warehousefeedstate.Automations:
		return definition{whole: automationNames}
	case warehousefeedstate.Events:
		return definition{removed: analyticsremovalkind.Event, rows: eventRows}
	case warehousefeedstate.Orders:
		return definition{removed: analyticsremovalkind.Order, rows: orderRows}
	case warehousefeedstate.OrderMovements:
		return definition{removed: analyticsremovalkind.OrderMovement, rows: movementRows}
	case warehousefeedstate.AdSpend:
		return definition{removed: analyticsremovalkind.AdSpend, rows: spendRows}
	}
	// Read as another table, it would send that one's rows and pass over its own.
	panic(fmt.Errorf("warehousefeeds: no definition of the table %q, which only a known one is asked for", table))
}

// tablesOfAFeed are every table the app has.
func tablesOfAFeed() []warehousefeedstate.Table {
	return lo.Map(warehousefeedstate.Table("").Values(), func(name string, _ int) warehousefeedstate.Table {
		return warehousefeedstate.Table(name)
	})
}

// contractOf is what the contract says of the table: its name, its columns and its keys.
func contractOf(table warehousefeedstate.Table) *v1.WarehouseTable {
	found, _ := lo.Find(warehouse.Tables(), func(t *v1.WarehouseTable) bool { return t.GetName() == string(table) })
	return found
}

// eventRows leaves out the Events about a message a Test inbox captured: it reached nobody.
func eventRows(ctx context.Context, s *scoped.Scoped, span analyticsstore.Span) ([]record, error) {
	events, err := s.Event().Query().
		Where(event.Captured(false), analyticsstore.Within[predicate.Event](span)).
		Order(ent.Asc(event.FieldWrittenXid, event.FieldID)).
		Limit(span.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	ids := lo.Map(events, func(e *ent.Event, _ int) int64 { return e.ID })
	// The properties go as they were sent, numbers included.
	properties, err := db.ExactDocuments[map[string]any](ctx, s.Event().Query().Where(event.IDIn(ids...)).Modify, event.FieldProperties)
	if err != nil {
		return nil, err
	}
	out := make([]record, len(events))
	for i, e := range events {
		e.Properties = properties[e.ID]
		// A System event keeps copies of the address and the phone, which go in `contacts` alone (ADR 0417), and
		// what a server answered, which may quote them.
		// A customer's own event goes with all its properties.
		maps.DeleteFunc(e.Properties, func(key string, _ any) bool { return systemevent.HoldsContactAddress(e.Action, key) })
		row, err := rowsOf.Event(e)
		if err != nil {
			return nil, err
		}
		out[i] = record{
			at:  analyticsstore.Mark{XID: e.WrittenXid, Last: e.ID},
			row: &v1.WarehouseRow{Row: &v1.WarehouseRow_Event{Event: row}},
		}
	}
	return out, nil
}
