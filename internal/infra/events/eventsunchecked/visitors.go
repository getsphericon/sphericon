package eventsunchecked

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// CountOfVisitors is how many Events of each Visitor name no Contact, in the order of visitors: what
// EraseSubject reaches of it, for a caller that sizes its batches by it.
func (m *Module) CountOfVisitors(ctx context.Context, s *scoped.Scoped, visitors []events.VisitorRef) ([]int, error) {
	match, ok := Subject{Visitors: visitors}.Events()
	if !ok {
		return nil, nil
	}
	// The tracker's Visitors have no Event source, which reads as 0 here.
	type key struct {
		EventSourceID int64
		VisitorID     string
	}
	var rows []struct {
		EventSourceID *int64 `json:"event_source_id"`
		VisitorID     string `json:"visitor_id"`
		Count         int    `json:"count"`
	}
	err := s.Event().Query().Where(match).
		GroupBy(event.FieldEventSourceID, event.FieldVisitorID).Aggregate(ent.Count()).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	counts := make(map[key]int, len(rows))
	for _, r := range rows {
		counts[key{lo.FromPtr(r.EventSourceID), r.VisitorID}] = r.Count
	}
	return lo.Map(visitors, func(v events.VisitorRef, _ int) int {
		return counts[key{lo.FromPtr(v.EventSourceID), v.VisitorID}]
	}), nil
}
