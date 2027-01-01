// Package eventlogpage reads the Event log a page at a time: the bus owns the Events (ADR 0102), and
// the paged reads sit beside it so that the bus imports no catalogue (ADR 0263).
package eventlogpage

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// LogFilter narrows the Events ListLog returns; a zero field does not filter.
type LogFilter struct {
	Action string
	// ContactID selects a Contact's activity by the stable identity link, which includes
	// anonymous Events stitched onto the Contact at Identify (ADR 0002).
	ContactID *int64
	// BroadcastID and AutomationID select the Events that name the Broadcast or the Automation
	// (their own columns, which an Erasure clears from an erased Contact's Events).
	BroadcastID, AutomationID *int64
	// IncludeMachine lists the opens and clicks made by software too (ADR 0053); by default
	// they stay in the log and out of the page.
	IncludeMachine bool
	// OccurredAfter and OccurredBefore keep the Events that happened from the one moment up to, and
	// not including, the other (occurred_at, the time of the list's order): a zero one is unbounded.
	OccurredAfter, OccurredBefore time.Time
}

// ListLog returns one page of the Workspace's Events matching f, the newest first by when they
// happened (occurred_at), and by id among those of one moment (ADR 0342).
func ListLog(ctx context.Context, s *scoped.Scoped, f LogFilter, p pagination.Params) (pagination.Page[*ent.Event], error) {
	q := s.Event().Query()
	if f.Action != "" {
		q = q.Where(event.ActionEQ(f.Action))
	}
	if f.ContactID != nil {
		q = q.Where(event.ContactID(*f.ContactID))
	}
	if f.BroadcastID != nil {
		q = q.Where(event.BroadcastID(*f.BroadcastID))
	}
	if f.AutomationID != nil {
		q = q.Where(event.AutomationID(*f.AutomationID))
	}
	if !f.OccurredAfter.IsZero() {
		q = q.Where(event.OccurredAtGTE(f.OccurredAfter))
	}
	if !f.OccurredBefore.IsZero() {
		q = q.Where(event.OccurredAtLT(f.OccurredBefore))
	}
	if !f.IncludeMachine {
		// The machine column is the projection's (Projection.Machine), set by an open or a click
		// alone: a customer's property of that name never reaches it.
		q = q.Where(events.HumanOnly())
	}
	return pagination.List(ctx, p, q.Order(ent.Desc(event.FieldOccurredAt), ent.Desc(event.FieldID)))
}

// ErrEventNotFound is the refusal of an Event the Workspace does not have; an Event of another Workspace reads the same.
var ErrEventNotFound = validation.NotFound("events: event not found", i18n.ErrorsEventNotFound)

// Read returns the Workspace's Event of the id, one made by software too, or ErrEventNotFound.
func Read(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Event, error) {
	e, err := s.Event().Get(ctx, id)
	return e, db.NotFoundAs(err, ErrEventNotFound)
}

// DistinctActions returns the Workspace's distinct Event actions, sorted. The Events are the only
// record of the actions: no catalogue is kept, so an action whose last Event an Erasure removed is
// gone from it.
//
// It reads the Events' (workspace_id, action, ...) index by a loose index scan: the first action,
// then the first after that, one index probe per distinct action, so the read grows with the number
// of actions and not of Events. The scan stands in
// for the events table in the ent query, as a source named events with the workspace_id column the
// scope's predicate binds to. An Event's action is never empty (`NotEmpty` in the ent schema, and
// ingest refuses an empty one), so the scan's first probe, which asks for the first action after the empty string, misses none.
func DistinctActions(ctx context.Context, s *scoped.Scoped) ([]string, error) {
	var actions []string
	err := s.Event().Query().
		Select(event.FieldAction).
		Modify(func(sel *sql.Selector) {
			ws := s.WorkspaceID()
			// raw sql: ent has no recursive query, so it cannot express a loose index scan, and
			// PostgreSQL 18's skip scan does not cover DISTINCT or GROUP BY, which read every Event
			// of the Workspace.
			sel.FromExpr(sql.ExprFunc(func(b *sql.Builder) {
				b.WriteString("(WITH RECURSIVE actions (action) AS ((SELECT action FROM events WHERE workspace_id = ").Arg(ws).
					WriteString(" AND action > '' ORDER BY action LIMIT 1) UNION ALL SELECT (SELECT e.action FROM events e WHERE e.workspace_id = ").Arg(ws).
					WriteString(" AND e.action > actions.action ORDER BY e.action LIMIT 1) FROM actions WHERE actions.action IS NOT NULL) SELECT ").Arg(ws).
					WriteString("::bigint AS workspace_id, action FROM actions WHERE action IS NOT NULL) AS events")
			}))
			// The scope's predicate is added after this, and names its column by the alias.
			sel.As("events").OrderBy(event.FieldAction)
		}).
		Scan(ctx, &actions)
	if err != nil {
		return nil, err
	}
	return actions, nil
}
