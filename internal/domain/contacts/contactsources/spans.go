package contactsources

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitsource"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitstart"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourcekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// visitFields are the columns a visit or a lead is read with.
var visitFields = []string{event.FieldID, event.FieldContactID, event.FieldAction, event.FieldOccurredAt, event.FieldProperties}

// nearFields are the columns a visit is read with beside the clicks that may have led to it.
var nearFields = slices.Concat(visitFields, []string{event.FieldURL, event.FieldMachine, event.FieldBroadcastID, event.FieldAutomationID})

// columnsOf is what eventsIn reads of table: nearFields, and the Workspace the scope's predicate names.
func columnsOf(table string) string {
	return strings.Join(lo.Map(append([]string{event.FieldWorkspaceID}, nearFields...), func(column string, _ int) string {
		return table + "." + column
	}), ", ")
}

// Span is a stretch of a Contact's history: from From, up to and not including Before.
type Span struct {
	ContactID    int64
	From, Before time.Time
}

const (
	// firstLook is how many visits and leads of each Span LastIn reads first. A Span of more that are all
	// direct is read again with lookFurther times as many.
	firstLook   = 4
	lookFurther = 16
	// visitsAtOnce bounds the visits one query of LastIn reads.
	visitsAtOnce = 8000
)

// LastIn is the last Source in each of the Spans that is not direct, by the same rule as the Sources kept of a
// Contact; nil when the Span has none. The Events are read as they are now, from the newest of each Span
// back, so a long history costs no more than a short one unless its visits are direct.
func (*Module) LastIn(ctx context.Context, s *scoped.Scoped, spans []Span) ([]*visitsource.Source, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the hosts the Workspace leaves out: %w", err)
	}
	found := make([]*visitsource.Source, len(spans))
	open := lo.Range(len(spans))
	for look := firstLook; len(open) > 0; look *= lookFurther {
		var further []int
		for _, chunk := range lo.Chunk(open, max(1, visitsAtOnce/look)) {
			visits, err := eventsIn(ctx, s, lo.Map(chunk, func(i, _ int) Span { return spans[i] }), read{actions: sourceActions, newest: look})
			if err != nil {
				return nil, fmt.Errorf("read the last visits: %w", err)
			}
			near, err := readNear(ctx, s, lo.Flatten(visits))
			if err != nil {
				return nil, err
			}
			for at, i := range chunk {
				found[i] = near.lastSource(visits[at], LeftOut(ws))
				if found[i] == nil && len(visits[at]) == look {
					further = append(further, i)
				}
			}
		}
		open = further
	}
	return found, nil
}

// nearby is, by the id of a visit, the Events of its Contact in visitsource.ClickWindow up to it.
type nearby map[int64][]*ent.Event

// readNear reads what is near the visits among evs: the clicks that may have led to each, and the visits
// that may have come of those clicks before it.
func readNear(ctx context.Context, s *scoped.Scoped, evs []*ent.Event) (nearby, error) {
	visits := lo.Filter(evs, func(ev *ent.Event, _ int) bool { return ev.Action == systemevent.VisitStarted })
	rows, err := eventsIn(ctx, s, lo.Map(visits, func(ev *ent.Event, _ int) Span {
		// The moment of the visit counts, and Postgres keeps moments to the microsecond.
		return Span{ContactID: *ev.ContactID, From: ev.OccurredAt.Add(-visitsource.ClickWindow), Before: ev.OccurredAt.Add(time.Microsecond)}
	}), read{actions: []string{systemevent.VisitStarted, systemevent.MessageClicked}})
	if err != nil {
		return nil, fmt.Errorf("read the clicks before the visits: %w", err)
	}
	near := make(nearby, len(visits))
	for i, ev := range visits {
		near[ev.ID] = rows[i]
	}
	return near, nil
}

// lastSource is the Source of the first of evs, the newest first, that has one that is not direct.
func (n nearby) lastSource(evs []*ent.Event, excluded []string) *visitsource.Source {
	for _, ev := range evs {
		if at, ok := n.momentOf(ev, excluded); ok && at.Kind != sourcekind.Direct {
			return &at.Source
		}
	}
	return nil
}

// momentOf is the Source ev says; false when it says none.
func (n nearby) momentOf(ev *ent.Event, excluded []string) (moment, bool) {
	if ev.Action == visitsource.ActionLead {
		source, ok := visitsource.OfLead(ev.Properties)
		return moment{Source: source, at: ev.OccurredAt}, ok
	}
	entry := visitstart.Kept(ev.Properties)
	click := visitsource.MessageBefore(entry, ev.OccurredAt, lo.FilterMap(n[ev.ID], clickOf))
	// A click opens one page: the visit after that one came another way.
	if click != nil && lo.ContainsBy(n[ev.ID], func(o *ent.Event) bool {
		return o.Action == systemevent.VisitStarted && !o.OccurredAt.Before(click.At) && isBefore(o, ev)
	}) {
		click = nil
	}
	source, ok := visitsource.OfVisit(entry, click, excluded)
	return moment{Source: source, at: ev.OccurredAt}, ok
}

// clickOf is ev as the click of a person on a message of a Broadcast or an Automation; false when it is none.
func clickOf(ev *ent.Event, _ int) (visitsource.Click, bool) {
	return visitsource.Click{
		ID: ev.ID, At: ev.OccurredAt, URL: lo.FromPtr(ev.URL), BroadcastID: lo.FromPtr(ev.BroadcastID), AutomationID: lo.FromPtr(ev.AutomationID),
	}, ev.Action == systemevent.MessageClicked && !ev.Machine && (ev.BroadcastID != nil || ev.AutomationID != nil)
}

// isBefore reports whether o is earlier in the history than ev, in the order of before.
func isBefore(o, ev *ent.Event) bool {
	return o.OccurredAt.Before(ev.OccurredAt) || o.OccurredAt.Equal(ev.OccurredAt) && o.ID < ev.ID
}

// read is what eventsIn reads of each Span: the Events of the actions, the newest ones when newest is set.
type read struct {
	actions []string
	newest  int
}

// spanColumn numbers the Span an Event was read for, from 1.
const spanColumn = "span_no"

// eventsIn reads the Events in each of the Spans, the newest first.
func eventsIn(ctx context.Context, s *scoped.Scoped, spans []Span, r read) ([][]*ent.Event, error) {
	out := make([][]*ent.Event, len(spans))
	if len(spans) == 0 {
		return out, nil
	}
	q := s.Event().Query().Order(ent.Desc(event.FieldOccurredAt, event.FieldID))
	q.Modify(func(sel *sql.Selector) {
		// raw sql: ent has no lateral join, and without one each of thousands of Spans is a query of its own
		// or the whole history of its Contact is read.
		sel.FromExpr(sql.ExprFunc(func(b *sql.Builder) {
			b.WriteString("(SELECT " + columnsOf("e") + ", span.no AS " + spanColumn + " FROM unnest(").
				Arg(lo.Map(spans, func(at Span, _ int) int64 { return at.ContactID })).WriteString("::bigint[], ").
				Arg(lo.Map(spans, func(at Span, _ int) time.Time { return at.From })).WriteString("::timestamptz[], ").
				Arg(lo.Map(spans, func(at Span, _ int) time.Time { return at.Before })).
				WriteString("::timestamptz[]) WITH ORDINALITY AS span (contact_id, since, before, no) CROSS JOIN LATERAL (SELECT " + columnsOf("events") + " FROM events WHERE workspace_id = ").
				Arg(s.WorkspaceID()).
				WriteString(" AND contact_id = span.contact_id AND occurred_at >= span.since AND occurred_at < span.before AND action = ANY(").Arg(r.actions).
				WriteString("::varchar[])")
			if r.newest > 0 {
				b.WriteString(" ORDER BY occurred_at DESC, id DESC LIMIT ").Arg(r.newest)
			}
			b.WriteString(") AS e) AS events")
		}))
		// The scope's predicate is added after this, and names its column by the alias.
		sel.As(event.Table).AppendSelect(sel.C(spanColumn))
	})
	rows, err := q.Select(nearFields...).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		no, err := row.Value(spanColumn)
		if err != nil {
			return nil, err
		}
		at, ok := no.(int64)
		if !ok {
			return nil, fmt.Errorf("the number of a span is a %T", no)
		}
		out[at-1] = append(out[at-1], row)
	}
	return out, nil
}
