package events

import (
	"context"
	"maps"
	"math"
	"slices"
	"strings"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The reads of the Event log (GLOSSARY): the bus owns the Events (ADR 0102), so the app and the
// API list them, filter them and name their distinct actions and recent property keys here. Recording a customer's Event
// is the Event recording, internal/domain/contacts/eventrecording.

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
		q = q.Where(HumanOnly())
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

// propertyKeysSample is how many of an action's most recent Events PropertyKeys reads.
const propertyKeysSample = 50

// PropertyKeys returns the top-level property keys of the Workspace's most recent Events of the
// action (the propertyKeysSample latest by occurred_at, which the action's index serves), distinct
// and sorted: the suggestions of the Enrollment key picker (ADR 0165). Property keys have no
// catalogue, so this is a hint drawn from what was recorded, never a check.
func PropertyKeys(ctx context.Context, s *ent.Scoped, action string) ([]string, error) {
	recent, err := s.Event().Query().
		Where(event.Action(action)).
		Order(ent.Desc(event.FieldOccurredAt), ent.Desc(event.FieldID)).
		Limit(propertyKeysSample).
		Select(event.FieldProperties).
		All(ctx)
	if err != nil {
		return nil, err
	}
	keys := map[string]bool{}
	for _, e := range recent {
		for key := range e.Properties {
			keys[key] = true
		}
	}
	return slices.Sorted(maps.Keys(keys)), nil
}

// OutboundMessageID is the Outbound message an email Event is about, from the id the send or the
// Delivery notice stamped on it; false for any other Event, whose own property of that name is
// the customer's.
func OutboundMessageID(e *ent.Event) (int64, bool) {
	if !strings.HasPrefix(e.Action, "email.") {
		return 0, false
	}
	return messageIDOf(e)
}

// UnsubscribedSource is the Sending source an email.unsubscribed Event says the address left: its
// `sendingSource` property, with the Event's Automation for an `automation` source. False for any
// other Event and for one that names no valid source. sms.unsubscribed and telegram.unsubscribed
// carry none.
func UnsubscribedSource(e *ent.Event) (sendingsource.Source, bool) {
	if e.Action != systemevent.EmailUnsubscribed {
		return sendingsource.Source{}, false
	}
	kind, ok := textOf(e, sendingSourceProperty)
	if !ok {
		return sendingsource.Source{}, false
	}
	src, err := validation.SendingSourceOf(sendingsource.Kind(kind), e.AutomationID)
	return src, err == nil
}

// ClickedMessageID is the Outbound message a click Event (systemevent.ClickActions) was on, from the id the
// recorder stamped on it; false for any other Event and for a click that names none.
func ClickedMessageID(e *ent.Event) (int64, bool) {
	if !slices.Contains(systemevent.ClickActions, e.Action) {
		return 0, false
	}
	return messageIDOf(e)
}

// TagNameOf is the name of the Tag a Tag change (ContactTagChange) recorded; false for any other
// Event, whose own property of that name is the customer's, and for a change that names none.
func TagNameOf(e *ent.Event) (string, bool) {
	if e.Action != systemevent.ContactTagged && e.Action != systemevent.ContactUntagged {
		return "", false
	}
	return textOf(e, tagProperty)
}

// FieldKeyOf is the key of the Custom field a field change (ContactFieldChanged) recorded; false
// for any other Event, whose own property of that name is the customer's, and for a change that
// names none.
func FieldKeyOf(e *ent.Event) (string, bool) {
	if e.Action != systemevent.ContactFieldChanged {
		return "", false
	}
	return textOf(e, fieldKeyProperty)
}

// textOf is the Event's property key as text; false when it is absent, empty or not text.
func textOf(e *ent.Event, key string) (string, bool) {
	v, ok := e.Properties[key].(string)
	return v, ok && v != ""
}

// MessageIDExpr reads the bigint Outbound message ID from an email Event's properties column.
func MessageIDExpr(column string) sql.Querier {
	return sqljson.ValuePath(column, sqljson.Path(outboundMessageIDProperty), sqljson.Cast("bigint"))
}

// NamesMessage narrows a query of Events to the ones that carry the id of an Outbound message.
func NamesMessage() predicate.Event {
	return func(selector *sql.Selector) {
		selector.Where(sqljson.HasKey(selector.C(event.FieldProperties), sqljson.Path(outboundMessageIDProperty)))
	}
}

// NamesMessageIn narrows a query of Events to the ones that name one of the Outbound messages ids,
// the id read as a bigint (the default cast of an integer, int, would overflow one); no ids match
// nothing.
func NamesMessageIn(ids []int64) predicate.Event {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return func(selector *sql.Selector) {
		if len(args) == 0 {
			selector.Where(sql.False())
			return
		}
		selector.Where(sqljson.ValueIn(selector.C(event.FieldProperties), args,
			sqljson.Path(outboundMessageIDProperty), sqljson.Cast("bigint")))
	}
}

// messageIDOf is the stored id of the Outbound message an Event names, a JSON number however it
// was decoded.
func messageIDOf(e *ent.Event) (int64, bool) {
	id := integerOf(e, outboundMessageIDProperty)
	return id, id > 0
}
