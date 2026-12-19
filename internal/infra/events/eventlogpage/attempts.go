package eventlogpage

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

// AttemptFilter narrows the tracking attempts ListAttempts returns; a zero field does not filter.
type AttemptFilter struct {
	Source, Outcome, Action, Identifier string
	Call                                trackingcall.Call
	InputID                             int64
}

func ListAttempts(ctx context.Context, s *ent.Scoped, now time.Time, f AttemptFilter, p pagination.Params) (pagination.Page[*ent.TrackingAttempt], error) {
	q := s.TrackingAttempt().Query().Where(trackingattempt.CreatedAtGTE(now.Add(-events.AttemptRetention))).Order(ent.Desc(trackingattempt.FieldCreatedAt, trackingattempt.FieldID))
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
