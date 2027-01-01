package trackingattempts

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

// Filter narrows the tracking attempts List returns; a zero field does not filter.
type Filter struct {
	Source, Outcome, Action, Identifier string
	Call                                trackingcall.Call
	InputID                             int64
}

// List returns a page of the attempts still within their Retention, the newest first.
func List(ctx context.Context, s *scoped.Scoped, now time.Time, f Filter, p pagination.Params) (pagination.Page[*ent.TrackingAttempt], error) {
	q := s.TrackingAttempt().Query().Where(trackingattempt.CreatedAtGTE(now.Add(-Retention))).Order(ent.Desc(trackingattempt.FieldCreatedAt, trackingattempt.FieldID))
	if f.Source != "" {
		q.Where(trackingattempt.Source(f.Source))
	}
	if f.InputID != 0 {
		q.Where(trackingattempt.EventSourceInputID(f.InputID))
	}
	if f.Call != "" {
		q.Where(trackingattempt.CallEQ(f.Call))
	}
	if f.Action != "" {
		q.Where(trackingattempt.Action(f.Action))
	}
	if f.Outcome != "" {
		q.Where(trackingattempt.Outcome(f.Outcome))
	}
	if f.Identifier != "" {
		q.Where(trackingattempt.Or(trackingattempt.VisitorID(f.Identifier), trackingattempt.SubjectID(f.Identifier), trackingattempt.ClientEventID(f.Identifier)))
	}
	return pagination.List(ctx, p, q)
}
