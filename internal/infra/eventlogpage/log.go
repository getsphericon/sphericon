// Package eventlogpage reads the Event log a page at a time: the bus owns the Events (ADR 0102), and
// the paged reads sit beside it so that the bus imports no catalogue (ADR 0263).
package eventlogpage

import (
	"context"
	"math"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// LogFilter narrows the Events ListLog returns; a zero field does not filter.
type LogFilter struct {
	Action string
	// ContactID selects a Contact's activity by the stable identity link, which includes
	// anonymous Events stitched onto the Contact at Identify (ADR 0002).
	ContactID *int64
	// Email selects the Events of an address, typed in any form: it is parsed into the Email case
	// the log stores, and an address that does not parse matches no Event.
	Email string
	// BroadcastID and AutomationID select the Events that name the Broadcast or the Automation
	// (their own columns, which an Erasure clears from an erased Contact's Events).
	BroadcastID, AutomationID *int64
	// IncludeMachine lists the opens and clicks made by software too (ADR 0053); by default
	// they stay in the log and out of the page.
	IncludeMachine bool
}

// ListLog returns one page of the Workspace's Events matching f, newest first (id breaks ties).
func ListLog(ctx context.Context, s *ent.Scoped, f LogFilter, p pagination.Params) (pagination.Page[*ent.Event], error) {
	q := s.Event().Query()
	if f.Action != "" {
		q = q.Where(event.ActionEQ(f.Action))
	}
	if f.ContactID != nil {
		q = q.Where(event.ContactID(*f.ContactID))
	}
	if f.Email != "" {
		if address, err := emailaddress.Parse(f.Email); err != nil {
			q = q.Where(event.IDIn())
		} else {
			q = q.Where(event.Email(address))
		}
	}
	if f.BroadcastID != nil {
		q = q.Where(event.BroadcastID(*f.BroadcastID))
	}
	if f.AutomationID != nil {
		q = q.Where(event.AutomationID(*f.AutomationID))
	}
	if !f.IncludeMachine {
		// The machine column is the projection's (Projection.Machine), set by an open or a click
		// alone: a customer's property of that name never reaches it.
		q = q.Where(events.HumanOnly())
	}
	return pagination.List(ctx, p, q.Order(ent.Desc(event.FieldCreatedAt), ent.Desc(event.FieldID)))
}

// DistinctActions returns the Workspace's distinct Event actions, sorted.
func DistinctActions(ctx context.Context, s *ent.Scoped) ([]string, error) {
	return actionsAfter(ctx, s, "", math.MaxInt32)
}

// ActionsPage returns one page of the Workspace's distinct Event actions read by cursor (ADR 0222):
// in alphabetical order, since an action is a name and has no creation instant. Its Next is the
// cursor of the page after it. A cursor no page handed out is pagination.ErrBadCursor.
func ActionsPage(ctx context.Context, s *ent.Scoped, p pagination.NewestParams) (pagination.NewestPage[string], error) {
	if p.Limit < 1 {
		p.Limit = pagination.DefaultPageSize
	}
	after, err := pagination.ParseNameCursor(p.Cursor)
	if err != nil {
		return pagination.NewestPage[string]{}, err
	}
	rows, err := actionsAfter(ctx, s, after, p.Limit+1)
	if err != nil {
		return pagination.NewestPage[string]{}, err
	}
	page := pagination.NewestPage[string]{Items: append([]string{}, rows[:min(len(rows), p.Limit)]...)}
	if len(rows) > p.Limit {
		page.Next = pagination.NameCursor(page.Items[p.Limit-1])
	}
	return page, nil
}

// actionsAfter returns up to limit of the Workspace's distinct Event actions after the given one,
// in order. The Events are the only record of the actions: no catalogue is kept, so an action whose
// last Event an Erasure removed is gone from it.
//
// It reads the Events' (workspace_id, action, ...) index by a loose index scan: the first action
// after the given one, then the first after that, one index probe per distinct action, so the read
// grows with the number of actions and not of Events, and stops after limit. The scan stands in
// for the events table in the ent query, as a source named events with the workspace_id column the
// scope's predicate binds to. An Event's action is never empty (`NotEmpty` in the ent schema, and
// ingest refuses an empty one), so the scan's first probe, which asks for the first action after the empty string, misses none.
func actionsAfter(ctx context.Context, s *ent.Scoped, after string, limit int) ([]string, error) {
	var actions []string
	err := s.Event().Query().
		Select(event.FieldAction).
		Modify(func(sel *sql.Selector) {
			ws := s.WorkspaceID()
			// raw sql: ent has no recursive query, so it cannot express a loose index scan, and
			// PostgreSQL 18's skip scan does not cover DISTINCT or GROUP BY, which read every Event
			// of the Workspace.
			sel.FromExpr(sql.ExprFunc(func(b *sql.Builder) {
				b.WriteString("(WITH RECURSIVE actions (action, n) AS ((SELECT action, 1 FROM events WHERE workspace_id = ").Arg(ws).
					WriteString(" AND action > ").Arg(after).
					WriteString(" ORDER BY action LIMIT 1) UNION ALL SELECT (SELECT e.action FROM events e WHERE e.workspace_id = ").Arg(ws).
					WriteString(" AND e.action > actions.action ORDER BY e.action LIMIT 1), actions.n + 1 FROM actions WHERE actions.action IS NOT NULL AND actions.n < ").Arg(limit).
					WriteString(") SELECT ").Arg(ws).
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
