package onsiteforms

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

type capture struct {
	day     string
	version int64
	device  onsiteformdef.FigureDevice
	amount  money.Amount
}

// Match all versions before filtering: a later submit of another version supersedes this one.
func (m *Module) captures(ctx context.Context, s *scoped.Scoped, id int64, w reportday.Window) ([]capture, error) {
	submitted := event.And(event.Action(systemevent.OnsiteFormSubmitted), func(sel *sql.Selector) {
		sel.Where(sqljson.ValueIn(sel.C(event.FieldProperties), lo.ToAnySlice(w.Dates), sqljson.Path("reportDay")))
		sel.Where(sqljson.ValueEQ(sel.C(event.FieldProperties), convert.ID[string](id), sqljson.Path("formId")))
	})
	rows, err := m.revenues.CapturedAfter(ctx, s, submitted)
	if err != nil {
		return nil, err
	}
	out := make([]capture, 0, len(rows))
	for _, row := range rows {
		day, _ := row.Event.Properties["reportDay"].(string)
		version, _ := row.Event.Properties["versionId"].(string)
		device, _ := row.Event.Properties["device"].(string)
		out = append(out, capture{day: day, version: convert.Key(version), device: deviceOf(device), amount: row.Amount})
	}
	return out, nil
}
