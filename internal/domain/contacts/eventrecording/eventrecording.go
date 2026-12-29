// Package eventrecording is the Event recording (GLOSSARY): it records a customer's Events in the
// Event log. Record resolves each Event's identity to a Contact by any of its alias keys (contacts,
// ADR 0002), claims a Contact for someone new (ADR 0396), checks an order Event's shape (orders) and
// publishes the batch on the bus in a single transaction. It is a domain module of the contacts context without a table (ADR 0112): the bus
// stores the Events, and the Event log's reads are the bus's (eventlogpage.ListLog,
// eventlogpage.DistinctActions).
//
// Publishing an Event writes its row in Record's transaction; what reacts to it
// (Automations, Rules, webhooks) runs asynchronously, so Record is accept-then-process.
package eventrecording

import (
	"context"
	"errors"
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
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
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

// errBackfillWithoutID refuses a backfilled Event of the external API with no ClientEventID.
var errBackfillWithoutID = validation.RefuseField(fieldname.ClientEventID, "eventrecording: a backfilled event needs a clientEventId",
	i18n.ErrorsEventBackfillIdRequired).Coded(validation.CodeRequired)

// Input is one customer Event to record. Action and Properties are the customer's
// own and are stored as-is; the alias keys (SubjectID, Email, Phone), at least one of
// them, identify the Contact it belongs to.
type Input struct {
	SubjectID  string // "" => none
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

// validate refuses an Event the module must not publish: one without an alias key or an
// action, one that claims a reserved action, a client event id outside the contract's bounds, a
// Backfill without a time that has passed, and a live Event old enough to be history.
func (m *Module) validate(in Input) error {
	named := func(key string) bool { return strings.TrimSpace(key) != "" }
	if !named(in.SubjectID) && !named(lo.FromPtr(in.Email)) && !named(lo.FromPtr(in.Phone)) {
		return eventintake.Reject(i18n.Msg(i18n.ErrorsEventIdentityRequired, nil))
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

// Record attaches each Event to the Contact its alias keys name and publishes the whole batch
// atomically: either every Event is accepted or none is. A live Event of someone the Workspace does
// not know creates the Contact as a claim (ADR 0396); a Backfill creates none and stays without a
// Contact. An Event that fails validate refuses the whole batch with an events.ErrRejected.
func (m *Module) Record(ctx context.Context, s *ent.Scoped, inputs []Input) error {
	recordings, err := m.recordings(ctx, s, inputs)
	if err != nil {
		return err
	}
	return m.record(ctx, s, recordings, 0)
}

// recording is an Event ready to be recorded in its transaction: what was read of it before, and
// what the recording found.
type recording struct {
	Input

	// refusal is why the Event is not recorded, nil when it is.
	refusal error
	// claim is the Contact the Event creates when its keys still name none, nil when it creates none.
	claim *contacts.UpsertInput
	// outcome is what the recording found beyond acceptance; it holds once the transaction commits.
	outcome Outcome
}

// Warning is a trait of an accepted Event worth the importer's attention.
type Warning string

// WarningContactNotFound says a Backfill was recorded without a Contact, since its keys name none.
// It is not linked to one later (ADR 0044, ADR 0396).
const WarningContactNotFound Warning = "contact_not_found"

// Outcome is what became of an accepted Event of RecordEach.
type Outcome struct {
	Warnings []Warning
}

func (m *Module) record(ctx context.Context, s *ent.Scoped, inputs []*recording, offset int) error {
	for _, in := range inputs {
		if in.refusal != nil {
			return in.refusal
		}
	}
	hasOrders := slices.ContainsFunc(inputs, func(in *recording) bool { return orders.IsOrderAction(in.Action) })
	txCtx, cancel := batch.Commit(ctx)
	defer cancel()
	return m.bus.WithinScopedTx(txCtx, s, func(ts *ent.Scoped) error {
		if hasOrders {
			// Before the first Contact write of the batch: one transaction at a time takes order
			// facts into a Workspace.
			if err := m.orders.LockIntake(ctx, ts); err != nil {
				return err
			}
		}
		for i, in := range inputs {
			collected := m.collected(ts, in.Input, in.Door.namespace())
			itemCtx := trackingintake.At(ctx, offset+i)
			contactID, err := m.contacts.ResolveID(ctx, ts, in.keys())
			if err != nil {
				return err
			}
			collected.ContactID = contactID
			ignored, err := m.accept(itemCtx, ts, in.Input, collected, func() error {
				if collected.ContactID != 0 || in.claim == nil {
					return nil
				}
				claimed, err := m.claimContact(itemCtx, ts, in.keys(), *in.claim)
				collected.ContactID = claimed.contactID
				return err
			})
			if err != nil {
				return err
			}
			trackingintake.Attribute(itemCtx, collected.ContactID)
			// A repeat of a Backfill records nothing and is told what its keys name now, so a retry of
			// an answer that was lost still learns of an unknown person.
			in.outcome = Outcome{}
			if in.Backfill && !ignored && collected.ContactID == 0 {
				in.outcome.Warnings = []Warning{WarningContactNotFound}
			}
		}
		return nil
	})
}

// keys are the alias keys in names its Contact by.
func (in Input) keys() contacts.AliasKeys {
	return contacts.AliasKeys{SubjectID: &in.SubjectID, Email: in.Email, Phone: in.Phone}
}

// recordings prepares inputs: each settled by its door and checked, and a live one of someone the
// Workspace does not know with the Contact it creates (ADR 0396). It reads the domains of their
// addresses, all together, so it runs before the transactions. An Event whose only key is an
// address that cannot receive mail (ADR 0117) is refused, since it would be recorded of nobody.
func (m *Module) recordings(ctx context.Context, s *ent.Scoped, inputs []Input) ([]*recording, error) {
	out := make([]*recording, len(inputs))
	var (
		unknown []int
		claims  []contacts.UpsertInput
	)
	for i, in := range inputs {
		in = m.settled(in)
		out[i] = &recording{Input: in, refusal: m.validate(in)}
		if out[i].refusal != nil || in.Backfill {
			continue
		}
		known, err := m.contacts.Resolve(ctx, s, in.keys())
		if err != nil {
			return nil, err
		}
		if known != nil {
			continue
		}
		unknown = append(unknown, i)
		claims = append(claims, claimOf(in.keys(), nil))
	}
	claims, err := m.contacts.WithReachableEmails(ctx, s, claims)
	if err != nil {
		return nil, err
	}
	for n, i := range unknown {
		claim := claims[n]
		if claim.SubjectID == nil && claim.Email == nil && claim.Phone == nil {
			out[i].refusal = eventintake.Reject(i18n.Msg(i18n.ErrorsEmailDomainNoMail, nil))
			continue
		}
		out[i].claim = &claim
	}
	return out, nil
}

// claimed is what a claim came to.
type claimed struct {
	contactID int64
	// leftOut names what the Contact was written without.
	leftOut []businesseventprocessing.LeftOut
}

// claimContact creates the Contact of claim. A request that created the same person first wins the
// key, and the Event is that Contact's, with nothing of the claim written or named as left out.
func (m *Module) claimContact(ctx context.Context, ts *ent.Scoped, keys contacts.AliasKeys, claim contacts.UpsertInput) (claimed, error) {
	result, err := m.contacts.UpsertIn(ctx, ts, contactsource.DataSource, claim)
	switch {
	case err == nil:
		return claimed{contactID: result.Contact.ID, leftOut: leftOutOf(result)}, nil
	case errors.Is(err, contacts.ErrSubjectIDTaken), errors.Is(err, contacts.ErrEmailTaken), errors.Is(err, contacts.ErrPhoneTaken):
		id, err := m.contacts.ResolveID(ctx, ts, keys)
		return claimed{contactID: id}, err
	default:
		return claimed{}, err
	}
}

// leftOutOf names what the upsert of result left out, the phone first as Live Events says it, and
// nil when nothing.
func leftOutOf(result contacts.Result) []businesseventprocessing.LeftOut {
	var out []businesseventprocessing.LeftOut
	if result.PhoneLeftOut {
		out = append(out, businesseventprocessing.LeftOutPhone)
	}
	for _, trait := range result.DroppedTraits {
		out = append(out, businesseventprocessing.LeftOut(trait.Name))
	}
	return out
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
func (m *Module) accept(ctx context.Context, ts *ent.Scoped, in Input, collected *events.CollectedEvent, complete func() error) (ignored bool, err error) {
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
	_, err := m.accept(ctx, ts, in, collected, nil)
	return err
}

// RecordEach records each Event in its own transaction, so an invalid or failing item
// does not affect the others (Record, by contrast, is all-or-nothing). The outcomes are in the
// order of inputs; an item without an error is an accepted Event, its Value what else to say of it.
// It stops before ctx's time is up, the Events left batch.ErrNotProcessed. A Backfill without a ClientEventID is refused, since a
// load of history is repeated safely by its ids (ADR 0044). A batch of fewer or more Events than the
// contract's EventBatch is refused whole.
func (m *Module) RecordEach(ctx context.Context, s *ent.Scoped, inputs []Input) (batch.Result[Outcome], error) {
	// The external API's entry (ADR 0260): each Event is counted as it is read, stored or refused.
	var result batch.Result[Outcome]
	err := eventintake.Intake(ctx, intakemetrics.APIEntry, len(inputs), func(ctx context.Context) error {
		if err := validation.Items(fieldname.Events, len(inputs), eventrecordingbounds.EventBatchMinItems, eventrecordingbounds.EventBatchMaxItems); err != nil {
			return err
		}
		itemsCtx, cancel := batch.Deadline(ctx)
		defer cancel()
		// A read cut off by the deadline leaves no recordings, and InTime then starts no item.
		recordings, err := m.recordings(itemsCtx, s, inputs)
		if err != nil && itemsCtx.Err() == nil {
			return err
		}
		requireBackfillIDs(recordings)
		result = batch.InTime(itemsCtx, lo.Range(len(inputs)), func(ctx context.Context, i int) (Outcome, error) {
			if err := m.record(ctx, s, []*recording{recordings[i]}, i); err != nil {
				return Outcome{}, err
			}
			return recordings[i].outcome, nil
		})
		for i, item := range result.Items {
			if item.Err != nil {
				eventintake.RefuseEach(trackingintake.At(ctx, i), item.Err)
			}
		}
		return nil
	})
	return result, err
}

// requireBackfillIDs refuses each Backfill of the external API's batch that has no ClientEventID and
// no other refusal (ADR 0044). Record and the other doors take one without.
func requireBackfillIDs(recordings []*recording) {
	for _, in := range recordings {
		if in.Backfill && in.ClientEventID == "" && in.refusal == nil {
			in.refusal = errBackfillWithoutID
		}
	}
}

// causedBy is ctx for publishing the Event of in: a Backfill's is history (events.Backfill), and a
// live one keeps whatever cause ctx carries.
func causedBy(ctx context.Context, in Input) context.Context {
	if in.Backfill {
		return events.WithCause(ctx, events.Backfill())
	}
	return ctx
}
