package workspaceresults

import (
	"context"

	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// ResultEvents is one Result of the list and the predicate of the Events that are its, for a report
// that reads the Events of each Result itself.
type ResultEvents struct {
	ResultID int64
	Name     string
	Events   predicate.Event
}

// Events is every Result of the list with its Events, in the list's order; empty while the list is.
// The predicate says which Events are the Result's, whenever they were recorded: the caller narrows
// it to the ones it counts.
func (m *Module) Events(ctx context.Context, s *scoped.Scoped) ([]ResultEvents, error) {
	listed, err := m.List(ctx, s)
	if err != nil {
		return nil, err
	}
	out := make([]ResultEvents, len(listed))
	for i, r := range listed {
		events, err := occurrenceOf(s.WorkspaceID(), r)
		if err != nil {
			return nil, err
		}
		out[i] = ResultEvents{ResultID: r.ID, Name: r.Name, Events: events}
	}
	return out, nil
}
