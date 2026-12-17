// Package eventrecording is the Event recording (GLOSSARY): it records a customer's Events in the
// Event log. Record resolves each Event's identity to an existing Contact (contacts, ADR 0002),
// checks an order Event's shape (orders) and publishes the batch on the bus in a single
// transaction. It is a domain module of the contacts context without a table (ADR 0112): the bus
// stores the Events, and the Event log's reads are the bus's (eventlogpage.ListLog,
// eventlogpage.DistinctActions).
//
// Publishing an Event writes its row in Record's transaction; what reacts to it
// (Automations, Rules, webhooks) runs asynchronously, so Record is accept-then-process.
package eventrecording

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/eventrecordingbounds"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/visitorbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// Module records a customer's Events.
type Module struct {
	bus      *events.Bus
	contacts *contacts.Module
	orders   *orders.Module
	visitors *visitors.Module
	live     LivePolicy
}

// LivePolicy says how old a live Event may be: an older one is history and arrives as a
// Backfill, never as a live Event that could enroll an Automation. Now is the clock the
// age is judged against.
type LivePolicy struct {
	Window time.Duration
	Now    func() time.Time
}

// New builds the module over the domain-event bus (transactional publish) and the contacts module
// an Event's Contact is resolved through, by the Workspace-scoped client each call receives; visits
// finds the Visitor an anonymous Event of an Event source is recorded on.
func New(bus *events.Bus, people *contacts.Module, shop *orders.Module, visits *visitors.Module, live LivePolicy) *Module {
	return &Module{bus: bus, contacts: people, orders: shop, visitors: visits, live: live}
}

// Input is one customer Event to record. Action and Properties are the customer's
// own and are stored as-is; the alias keys (SubjectID, Email, Phone) identify the
// Contact it belongs to, if one exists.
type Input struct {
	SubjectID  string
	Email      *string
	Phone      *string
	Action     string
	OccurredAt time.Time // zero => publish time
	Properties map[string]any
	// ClientEventID is the client's own id for the Event ("" = none). A repeat of an id in
	// a Workspace is a no-op when any financial input agrees with the accepted fact.
	ClientEventID string
	// Backfill records the Event as history: no Automation enrolls on it and no webhook
	// endpoint receives it.
	Backfill bool
	// Door is the rules of the door the Event came through; nil is the external API's.
	Door *Door
}

// Door is what a caller of Event recording decides for its own door: the namespace of its client
// event ids and what becomes of a live Event older than the live window (ADR 0236). A nil Door
// is the external API's: the ids of events.SourceAPI, and a late live Event refused.
type Door struct {
	// Namespace is the space of the door's client event ids ("" = events.SourceAPI).
	Namespace string
	// LateAsBackfill records a live Event older than the live window as a Backfill instead of
	// refusing it (ADR 0044, amended by ADR 0236).
	LateAsBackfill bool
}

// EventSourceDoor is the door of an Event source (ADR 0236): its client event ids are deduped in the
// source's own namespace, and a late live Event is a Backfill.
func EventSourceDoor(sourceID int64) *Door {
	return &Door{Namespace: events.EventSourceNamespace(sourceID), LateAsBackfill: true}
}

func (d *Door) namespace() string {
	if d == nil || d.Namespace == "" {
		return events.SourceAPI
	}
	return d.Namespace
}

// settled is in with its door's rule for a late live Event applied: a Backfill when the door takes
// it as one.
func (m *Module) settled(in Input) Input {
	if in.Door != nil && in.Door.LateAsBackfill && !in.Backfill && !in.OccurredAt.IsZero() && in.OccurredAt.Before(m.live.Now().Add(-m.live.Window)) {
		in.Backfill = true
	}
	return in
}

// validate refuses an Event the module must not publish: one without an identity or an
// action, one that claims a reserved action, a client event id outside the contract's bounds, a
// Backfill without a time that has passed, and a live Event old enough to be history.
func (m *Module) validate(in Input) error {
	if strings.TrimSpace(in.SubjectID) == "" {
		return eventintake.Reject("subject id and action are required")
	}
	return m.validateEvent(in)
}

// validateEvent is validate for what an Event is, whoever it is of.
func (m *Module) validateEvent(in Input) error {
	if err := eventintake.CheckAction(in.Action); err != nil {
		return err
	}
	if in.ClientEventID != "" {
		if err := validation.Length(fieldname.ClientEventID, in.ClientEventID,
			visitorbounds.ClientEventIDMinLength, visitorbounds.ClientEventIDMaxLength); err != nil {
			return err
		}
	}
	if orders.IsOrderAction(in.Action) {
		// A retry reuses the accepted time, including after its live window closed.
		return nil
	}
	return m.validateTime(in)
}

func (m *Module) validateTime(in Input) error {
	now := m.live.Now()
	switch {
	case in.Backfill && in.OccurredAt.IsZero():
		return eventintake.Reject("a backfilled event needs occurredAt")
	case in.Backfill && in.OccurredAt.After(now):
		return eventintake.Reject("occurredAt of a backfilled event must not be in the future")
	case !in.Backfill && !in.OccurredAt.IsZero() && in.OccurredAt.Before(now.Add(-m.live.Window)):
		return eventintake.Reject(fmt.Sprintf("occurredAt is more than %d hours ago: send history with backfill", int(m.live.Window.Hours())))
	}
	return nil
}

// Record attaches each Event to an existing Contact by stable identity (an unknown
// identity stays anonymous; a Contact is never created) and publishes the whole batch
// atomically: either every Event is accepted or none is. An Event that fails validate
// refuses the whole batch with an events.ErrRejected.
func (m *Module) Record(ctx context.Context, s *ent.Scoped, inputs []Input) error {
	return m.record(ctx, s, inputs, 0)
}

func (m *Module) record(ctx context.Context, s *ent.Scoped, inputs []Input, offset int) error {
	inputs = lo.Map(inputs, func(in Input, _ int) Input { return m.settled(in) })
	for _, in := range inputs {
		if err := m.validate(in); err != nil {
			return err
		}
	}
	hasOrders := slices.ContainsFunc(inputs, func(in Input) bool { return orders.IsOrderAction(in.Action) })
	return m.bus.WithinCollectionTx(ctx, s, func(ts *ent.Scoped) error {
		if hasOrders {
			// Before the first Contact write of the batch: one transaction at a time takes order
			// facts into a Workspace.
			if err := m.orders.LockIntake(ctx, ts); err != nil {
				return err
			}
		}
		for i, in := range inputs {
			collected := m.collected(ts, in, in.Door.namespace())
			itemCtx := trackingintake.At(ctx, offset+i)
			contactID, err := m.contacts.ResolveID(ctx, ts, contacts.AliasKeys{SubjectID: &in.SubjectID, Email: in.Email, Phone: in.Phone})
			if err != nil {
				return err
			}
			collected.ContactID = contactID
			trackingintake.Attribute(itemCtx, contactID)
			if err := m.accept(itemCtx, ts, in, collected); err != nil {
				return err
			}
		}
		return nil
	})
}

// AnonymousInput is one Event of an anonymousId an Event source forwarded (ADR 0236): the Event of a
// Visitor of that Event source, not of a Contact the caller names.
type AnonymousInput struct {
	// EventSourceID is the Event source, the namespace of the Visitor id and of ClientEventID.
	EventSourceID int64
	VisitorID     string
	Action        string
	OccurredAt    time.Time // zero => publish time
	Properties    map[string]any
	ClientEventID string
}

// RecordAnonymous records the Event of the Visitor an Event source's anonymousId is, made on first
// sight. The Event is anonymous until an identify binds the Visitor to a Contact and stitches it
// (visitors.BindIn); a Visitor bound already records it on its Contact. It takes the rules of the
// Event source's door as Record does with its Door: a late live Event is a Backfill, and the client
// event id is deduped in the Event source's namespace.
func (m *Module) RecordAnonymous(ctx context.Context, s *ent.Scoped, in AnonymousInput) error {
	visitorID, err := visitors.VisitorID(in.VisitorID)
	if err != nil {
		return err
	}
	door := EventSourceDoor(in.EventSourceID)
	input := m.settled(Input{
		Action: in.Action, OccurredAt: in.OccurredAt, Properties: in.Properties, ClientEventID: in.ClientEventID, Door: door,
	})
	if err := m.validateEvent(input); err != nil {
		return err
	}
	return m.bus.WithinCollectionTx(ctx, s, func(ts *ent.Scoped) error {
		if orders.IsOrderAction(in.Action) {
			if err := m.orders.LockIntake(ctx, ts); err != nil {
				return err
			}
		}
		ref := visitors.Ref{EventSourceID: &in.EventSourceID, VisitorID: visitorID}
		who, err := m.visitors.SeeIn(ctx, ts, ref)
		if err != nil {
			return err
		}
		source, err := ts.EventSource().Get(ctx, in.EventSourceID)
		if err != nil {
			return err
		}
		collected := m.collected(ts, input, door.Namespace)
		collected.VisitorID, collected.EventSourceID = visitorID, in.EventSourceID
		collected.VisitorNamespace = visitornamespace.OfPlatform(string(source.Platform))
		collected.ContactID, collected.SubjectID, collected.Email, collected.Phone = who.ContactID, who.SubjectID, who.Email, who.Phone
		itemCtx := trackingintake.At(ctx, 0)
		trackingintake.Attribute(itemCtx, who.ContactID)
		return m.accept(itemCtx, ts, input, collected)
	})
}

// collected is the Event in as the intake publishes it, before its Contact is resolved. External
// API, tracker and Instance receipts have separate namespaces in the Workspace; source names the one.
func (m *Module) collected(ts *ent.Scoped, in Input, source string) *events.CollectedEvent {
	dedupID := ""
	if in.ClientEventID != "" {
		dedupID = events.DedupKey(source, ts.WorkspaceID(), in.ClientEventID)
	}
	feed := orderorigin.Direct
	if source != events.SourceAPI {
		feed = orderorigin.Forwarded
	}
	collected := &events.CollectedEvent{
		WorkspaceID: ts.WorkspaceID(),
		OrderFeed:   feed,

		SubjectID:  in.SubjectID,
		Action:     in.Action,
		OccurredAt: in.OccurredAt,
		Properties: in.Properties,
		DedupID:    dedupID,
	}
	if in.Email != nil {
		collected.Email = *in.Email
	}
	if in.Phone != nil {
		collected.Phone = *in.Phone
	}
	return collected
}

// accept publishes collected through the order check, which holds the one rule of an Event's
// identity: a repeat of a ClientEventID is not published again.
func (m *Module) accept(ctx context.Context, ts *ent.Scoped, in Input, collected *events.CollectedEvent) error {
	return m.orders.AcceptIn(causedBy(ctx, in), ts, collected, func(context.Context) error {
		if orders.IsOrderAction(in.Action) {
			return m.validateTime(in)
		}
		return nil
	})
}

// RecordFor records the Event in of the Contact contactID, which the caller has found, in the
// transaction ts is bound to. It is how the Instance records what one of its Users did, through the
// Contact that refers to the User (ADR 0231): the Event takes the same intake as a customer's, with
// no alias key to resolve, and the action is the Instance's own, which Record would refuse as
// reserved. A repeat of in.ClientEventID is no new Event, and the id is in the Instance's own
// namespace, which no customer's Event can take.
func (m *Module) RecordFor(ctx context.Context, ts *ent.Scoped, contactID int64, in Input) error {
	collected := m.collected(ts, in, events.SourceInstance)
	collected.ContactID = contactID
	return m.accept(ctx, ts, in, collected)
}

// RecordEach records each Event in its own transaction, so an invalid or failing item
// does not affect the others (Record, by contrast, is all-or-nothing). The outcomes are in the
// order of inputs; an outcome without an error is an accepted Event. A batch of fewer or more
// Events than the contract's EventBatch is refused whole.
func (m *Module) RecordEach(ctx context.Context, s *ent.Scoped, inputs []Input) (batch.Result[struct{}], error) {
	// The external API's entry (ADR 0260): each Event is counted as it is read, stored or refused.
	var result batch.Result[struct{}]
	err := eventintake.Intake(ctx, intakemetrics.APIEntry, len(inputs), func(ctx context.Context) error {
		if err := validation.Items(fieldname.Events, len(inputs), eventrecordingbounds.EventBatchMinItems, eventrecordingbounds.EventBatchMaxItems); err != nil {
			return err
		}
		result.Items = make([]batch.Item[struct{}], len(inputs))
		for i, in := range inputs {
			result.Items[i].Err = m.record(ctx, s, []Input{in}, i)
			if result.Items[i].Err != nil {
				eventintake.RefuseEach(ctx, result.Items[i].Err)
			}
		}
		return nil
	})
	return result, err
}

// causedBy is ctx for publishing the Event of in: a Backfill's is history (events.Backfill), and a
// live one keeps whatever cause ctx carries.
func causedBy(ctx context.Context, in Input) context.Context {
	if in.Backfill {
		return events.WithCause(ctx, events.Backfill())
	}
	return ctx
}
