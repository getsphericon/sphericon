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
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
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
	// ReceivedAt fixes the live window at the receipt of a durable delivery.
	ReceivedAt time.Time
}

// eventSourceDoor uses the input's retry namespace and records a late live Event as a Backfill.
func eventSourceDoor(input *ent.EventSourceInput) *Door {
	return &Door{Namespace: events.EventSourceInputNamespace(input.EventSourceID, input.ID, input.IsDefault), LateAsBackfill: true}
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
	if in.Door != nil && in.Door.LateAsBackfill && !in.Backfill && !in.OccurredAt.IsZero() && in.OccurredAt.Before(m.liveBoundary(in)) {
		in.Backfill = true
	}
	return in
}

func (m *Module) liveBoundary(in Input) time.Time {
	if in.Door != nil && !in.Door.ReceivedAt.IsZero() {
		return in.Door.ReceivedAt.Add(-m.live.Window)
	}
	return m.live.Now().Add(-m.live.Window)
}

// validate refuses an Event the module must not publish: one without an identity or an
// action, one that claims a reserved action, a client event id outside the contract's bounds, a
// Backfill without a time that has passed, and a live Event old enough to be history.
func (m *Module) validate(in Input) error {
	if strings.TrimSpace(in.SubjectID) == "" {
		return eventintake.Reject(i18n.Msg(i18n.ErrorsEventActionRequired, nil))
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
		return eventintake.Reject(i18n.Msg(i18n.ErrorsEventBackfillTimeRequired, nil))
	case in.Backfill && in.OccurredAt.After(now):
		return eventintake.Reject(i18n.Msg(i18n.ErrorsEventBackfillTimeFuture, nil))
	case !in.Backfill && !in.OccurredAt.IsZero() && in.OccurredAt.Before(m.liveBoundary(in)):
		return eventintake.Reject(i18n.Msg(i18n.ErrorsEventTooOld, map[string]any{"Hours": int(m.live.Window.Hours())}))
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
			if err := m.accept(itemCtx, ts, in, collected, nil); err != nil {
				return err
			}
		}
		return nil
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
	return &events.CollectedEvent{
		WorkspaceID: ts.WorkspaceID(),
		OrderFeed:   feed,

		SubjectID:  in.SubjectID,
		Action:     in.Action,
		OccurredAt: in.OccurredAt,
		Properties: in.Properties,
		DedupID:    dedupID,
		Email:      lo.FromPtr(in.Email),
		Phone:      lo.FromPtr(in.Phone),
	}
}

// accept publishes collected through the order check, which holds the one rule of an Event's
// identity. complete supplies any Track-specific effects after the identity is reserved.
func (m *Module) accept(ctx context.Context, ts *ent.Scoped, in Input, collected *events.CollectedEvent, complete func() error) error {
	return m.orders.AcceptIn(causedBy(ctx, in), ts, collected, func(context.Context) error {
		if orders.IsOrderAction(in.Action) {
			if err := m.validateTime(in); err != nil {
				return err
			}
		}
		if complete != nil {
			return complete()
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
	return m.accept(ctx, ts, in, collected, nil)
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
				eventintake.RefuseEach(trackingintake.At(ctx, i), result.Items[i].Err)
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
