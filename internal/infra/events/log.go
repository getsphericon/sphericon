package events

import (
	"context"
	"maps"
	"slices"
	"strings"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The reads of the Event log (GLOSSARY): the bus owns the Events (ADR 0102), so the app and the
// API list them, filter them and name their distinct actions and recent property keys here. Recording a customer's Event
// is the Event recording, internal/domain/contacts/eventrecording.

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

// OnChannel matches a cross-Channel System event by its occurrence's recorded Channel, any of chs,
// which names at least one.
func OnChannel(chs ...channels.Channel) predicate.Event {
	values := make([]any, len(chs))
	for i, ch := range chs {
		values[i] = string(ch)
	}
	return func(sel *sql.Selector) {
		sel.Where(sqljson.ValueIn(sel.C(event.FieldProperties), values, sqljson.Path("channel")))
	}
}

// OutboundMessageID is the Outbound message an email Event is about, from the id the send or the
// Delivery notice stamped on it; false for any other Event, whose own property of that name is
// the customer's.
func OutboundMessageID(e *ent.Event) (int64, bool) {
	if !strings.HasPrefix(e.Action, "email.") && !slices.Contains(systemevent.MessageActions, e.Action) {
		return 0, false
	}
	return messageIDOf(e)
}

// UnsubscribedSource is the Sending source an email.unsubscribed Event says the address left: its
// `sendingSource` property, with the Event's Automation for an `automation` source and its `topicId`
// property for a `topic` one. False for any other Event and for one that names no valid source.
// sms.unsubscribed and telegram.unsubscribed carry none.
func UnsubscribedSource(e *ent.Event) (sendingsource.Source, bool) {
	if e.Action != systemevent.EmailUnsubscribed {
		return sendingsource.Source{}, false
	}
	kind, ok := textOf(e, SendingSourceProperty)
	if !ok {
		return sendingsource.Source{}, false
	}
	src, err := sourceOf(e, kind)
	return src, err == nil
}

// UnsubscribedFrom matches an email.unsubscribed Event by the Sending source the Contact left.
// An Automation source uses the Event’s Automation field. A Topic source uses its topicId property,
// since the Event’s Automation can then name the message that prompted the opt-out.
func UnsubscribedFrom(sources ...sendingsource.Source) predicate.Event {
	return func(sel *sql.Selector) {
		props := sel.C(event.FieldProperties)
		matches := make([]*sql.Predicate, 0, len(sources))
		for _, source := range sources {
			kind := sqljson.ValueEQ(props, string(source.Kind()), sqljson.Path(SendingSourceProperty))
			if id, ok := source.AutomationID(); ok {
				kind = sql.And(kind, sql.EQ(sel.C(event.FieldAutomationID), id))
			}
			if id, ok := source.TopicID(); ok {
				kind = sql.And(kind, sqljson.ValueEQ(props, id, sqljson.Path(TopicIDProperty), sqljson.Cast("bigint")))
			}
			matches = append(matches, kind)
		}
		sel.Where(sql.And(sql.EQ(sel.C(event.FieldAction), systemevent.EmailUnsubscribed), sql.Or(matches...)))
	}
}

// sourceOf is the Sending source of the kind an Event names: its Automation for `automation` and its
// Topic (the `topicId` property) for `topic`. An Event of a Topic names its own Automation beside
// it, the Automation of the message the opt-out answered, which is not the source's.
func sourceOf(e *ent.Event, text string) (sendingsource.Source, error) {
	kind, ok := sendingsource.ParseKind(text)
	if !ok {
		return sendingsource.Source{}, sendingsource.ErrInvalid
	}
	if kind == sendingsource.KindTopic {
		return sendingsource.Of(sendingsource.KindTopic, nil, new(integerOf(e, TopicIDProperty)))
	}
	return sendingsource.Of(kind, e.AutomationID, nil)
}

// ResubscribedSource is the Sending source an email.resubscribed or telegram.resubscribed Event
// came back to: its `source` property. False for any other Event and for one that names none.
func ResubscribedSource(e *ent.Event) (sendingsource.Source, bool) {
	if e.Action != systemevent.EmailResubscribed && e.Action != systemevent.TelegramResubscribed {
		return sendingsource.Source{}, false
	}
	kind, ok := textOf(e, "source")
	if !ok {
		return sendingsource.Source{}, false
	}
	src, err := sourceOf(e, kind)
	return src, err == nil
}

// IntegrationOf is the Integration an Event names (its `integrationId` property): the bot a
// Telegram consent Event came through, when it says; 0 when it names none.
func IntegrationOf(e *ent.Event) int64 { return integerOf(e, "integrationId") }

// TopicOf is the Topic an email.unsubscribed or email.resubscribed Event names: its `topicId`
// property. False for any other Event and for one that names none.
func TopicOf(e *ent.Event) (int64, bool) {
	if e.Action != systemevent.EmailUnsubscribed && e.Action != systemevent.EmailResubscribed {
		return 0, false
	}
	id := integerOf(e, TopicIDProperty)
	return id, id > 0
}

// ClickedMessageID is the Outbound message a click Event (message.clicked) was on, from the id the
// recorder stamped on it; false for any other Event and for a click that names none.
func ClickedMessageID(e *ent.Event) (int64, bool) {
	if e.Action != systemevent.MessageClicked {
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
	return textOf(e, TagProperty)
}

// FieldKeyOf is the key of the Custom field a field change (ContactFieldChanged) recorded; false
// for any other Event, whose own property of that name is the customer's, and for a change that
// names none.
func FieldKeyOf(e *ent.Event) (string, bool) {
	if e.Action != systemevent.ContactFieldChanged {
		return "", false
	}
	return textOf(e, FieldKeyProperty)
}

// textOf is the Event's property key as text; false when it is absent, empty or not text.
func textOf(e *ent.Event, key string) (string, bool) {
	v, ok := e.Properties[key].(string)
	return v, ok && v != ""
}

// MessageIDExpr reads the bigint Outbound message ID from an email Event's properties column.
func MessageIDExpr(column string) sql.Querier {
	return sqljson.ValuePath(column, sqljson.Path(OutboundMessageIDProperty), sqljson.Cast("bigint"))
}

// NamesMessage narrows a query of Events to the ones that carry the id of an Outbound message.
func NamesMessage() predicate.Event {
	return func(selector *sql.Selector) {
		selector.Where(sqljson.HasKey(selector.C(event.FieldProperties), sqljson.Path(OutboundMessageIDProperty)))
	}
}

// NamesMessageIn narrows a query of Events to the ones that name one of the Outbound messages ids,
// the id read as a bigint (the default cast of an integer, int, would overflow one); no ids match
// nothing.
func NamesMessageIn(ids []int64) predicate.Event {
	args := lo.ToAnySlice(ids)
	return func(selector *sql.Selector) {
		if len(args) == 0 {
			selector.Where(sql.False())
			return
		}
		selector.Where(sqljson.ValueIn(selector.C(event.FieldProperties), args,
			sqljson.Path(OutboundMessageIDProperty), sqljson.Cast("bigint")))
	}
}

// messageIDOf is the stored id of the Outbound message an Event names, a JSON number however it
// was decoded.
func messageIDOf(e *ent.Event) (int64, bool) {
	id := integerOf(e, OutboundMessageIDProperty)
	return id, id > 0
}
