package workspaceresults

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/resultcredit"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// What the reports over a period read of one Result (ADR 0404): a count is by the Report day of the
// Event, and a rate by the day of the message.

// Occurrences is the Events of the window w that match the Result, credited or not, counted by
// Report day. It is read from the Events: credits hold only what followed a click.
func (m *Module) Occurrences(ctx context.Context, s *scoped.Scoped, r *ent.WorkspaceResult, w reportday.Window) (map[string]int, error) {
	match, err := occurrenceOf(s.WorkspaceID(), r)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		// Day is the 1-based place of the Report day in the window.
		Day   int `sql:"day"`
		Count int `sql:"count"`
	}
	starts := w.DayStarts()
	err = s.Event().Query().
		Where(match, event.OccurredAtGTE(w.Since), event.OccurredAtLT(w.Until)).
		Modify(func(sel *sql.Selector) {
			// raw sql: ent has no width_bucket expression. A Report-day label of every row
			// (reportday.Label) takes several times as long as the count itself.
			day := sql.ExprFunc(func(b *sql.Builder) {
				b.WriteString("width_bucket(").WriteString(sel.C(event.FieldOccurredAt)).
					WriteString(", ").Arg(starts).WriteString("::timestamptz[])")
			})
			sel.Select(sql.As(sql.Count("*"), "count")).AppendSelectExprAs(day, "day").GroupBy("day")
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("count the Events of the Result %d: %w", r.ID, err)
	}
	byDay := make(map[string]int, len(rows))
	for _, row := range rows {
		byDay[w.Dates[row.Day-1]] = row.Count
	}
	return byDay, nil
}

// CreditDay is the credited Events of one Report day whose clicked message was on one Channel.
type CreditDay struct {
	Channel channels.Channel `sql:"channel"`
	Day     string           `sql:"day"`
	Count   int              `sql:"count"`
}

// CreditsByDay counts the Result's credits of the window w by the Report day of their Event and the
// Channel of the clicked message.
func (m *Module) CreditsByDay(ctx context.Context, s *scoped.Scoped, resultID int64, w reportday.Window) ([]CreditDay, error) {
	var rows []CreditDay
	err := s.ResultCredit().Query().
		Where(resultcredit.ResultID(resultID), resultcredit.OccurredAtGTE(w.Since), resultcredit.OccurredAtLT(w.Until)).
		Modify(func(sel *sql.Selector) {
			sel.Select(sel.C(resultcredit.FieldChannel), sql.As(sql.Count("*"), "count")).
				AppendSelectExprAs(reportday.Label(sel.C(resultcredit.FieldOccurredAt), w.Loc), "day").
				GroupBy(sel.C(resultcredit.FieldChannel), "day")
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("count the credits of the Result %d: %w", resultID, err)
	}
	return rows, nil
}

// RatedInput selects the messages a Result's rate over a period is of.
type RatedInput struct {
	ResultID int64
	// SentSince is the first instant of the period: no credit of one of its messages is of an
	// earlier Event.
	SentSince time.Time
	// Sent is the messages of the period, the rate's denominator once they are tracked.
	Sent predicate.OutboundMessage
}

// RatedMessages counts, by Channel, the sent tracked messages that in.Sent selects with at least one
// Event of the Result credited to their click, whenever it came: a rate's numerator, over the very
// messages its denominator counts (ADR 0191).
func (m *Module) RatedMessages(ctx context.Context, s *scoped.Scoped, in RatedInput) (map[channels.Channel]int, error) {
	var rows []struct {
		Channel  channels.Channel `json:"channel"`
		Messages int              `json:"messages"`
	}
	err := s.ResultCredit().Query().
		Where(
			resultcredit.ResultID(in.ResultID),
			resultcredit.OccurredAtGTE(in.SentSince),
			inRate(in.Sent),
		).
		GroupBy(resultcredit.FieldChannel).
		Aggregate(ent.As(distinct(resultcredit.FieldMessageID), "messages")).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("count the rated messages of the Result %d: %w", in.ResultID, err)
	}
	byChannel := make(map[channels.Channel]int, len(rows))
	for _, row := range rows {
		byChannel[row.Channel] = row.Messages
	}
	return byChannel, nil
}
