package analyticsreport

import (
	"context"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// HourCell is the human opens of one weekday and hour of day in the Workspace time zone.
// Weekday is ISO: 1 is Monday, 7 is Sunday.
type HourCell struct {
	Weekday, Hour, Opens int
}

// OpensByHour is the Opens by hour report: a cell for every weekday and hour, empty ones zero,
// ordered Monday 00:00 first.
type OpensByHour struct {
	Cells []HourCell
	Total int
}

// OpensByHour counts the human opens of the window by hour of day and day of week, both read in
// the Workspace time zone (ADR 0057). Machine opens (ADR 0053) are in no cell. An open happened
// when its `occurred_at` says (ADR 0044).
func (m *UseCase) OpensByHour(ctx context.Context, s *scoped.Scoped, p reportday.Period) (*OpensByHour, error) {
	return readOver(ctx, m, s, p, opensByHourIn)
}

func opensByHourIn(ctx context.Context, s *scoped.Scoped, days reportday.Window) (*OpensByHour, error) {
	var rows []struct {
		Weekday int `sql:"weekday"`
		Hour    int `sql:"hour"`
		Opens   int `sql:"opens"`
	}
	err := s.Event().Query().
		Where(
			event.ActionEQ(systemevent.EmailOpened), events.HumanOnly(),
			event.OccurredAtGTE(days.Since), event.OccurredAtLT(days.Until),
		).
		Modify(func(sel *sql.Selector) {
			happened := reportday.Local(sel.C(event.FieldOccurredAt), days.Loc)
			local := func(field string) sql.Querier {
				// raw sql: ent has no EXTRACT expression.
				return sql.ExprFunc(func(b *sql.Builder) {
					b.WriteString("EXTRACT(" + field + " FROM ").Join(happened).WriteString(")::int")
				})
			}
			sel.Select(sql.As(sql.Count("*"), "opens")).
				AppendSelectExprAs(local("ISODOW"), "weekday").
				AppendSelectExprAs(local("HOUR"), "hour").
				GroupBy("weekday", "hour")
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	var grid [7][24]int
	report := &OpensByHour{}
	for _, r := range rows {
		grid[r.Weekday-1][r.Hour] = r.Opens
		report.Total += r.Opens
	}
	for d := range grid {
		for h, n := range grid[d] {
			report.Cells = append(report.Cells, HourCell{Weekday: d + 1, Hour: h, Opens: n})
		}
	}
	return report, nil
}
