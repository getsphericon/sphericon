// Package visitors resolves the anonymous visitors of a customer site to Contacts: it tells which
// Contact a tracked visitor id is, once an identify call has linked them (BindIn, which stitches
// the Visitor's earlier anonymous Events and its Orders onto the Contact). It owns the rule of a Visitor id
// (VisitorID).
package visitors

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/visitorbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// Module resolves Visitors and collects their Events. The bus opens the transaction each collected
// Event is published in; now is the Instance clock a Visitor is marked seen by.
type Module struct {
	bus     *events.Bus
	orders  *orders.Module
	sources *contactsources.Module
	now     func() time.Time
}

// New builds the module.
func New(bus *events.Bus, shop *orders.Module, sources *contactsources.Module, now func() time.Time) *Module {
	return &Module{bus: bus, orders: shop, sources: sources, now: now}
}

// CollectEventInput is one Event a tracker sent.
type CollectEventInput struct {
	VisitorID  string
	Action     string
	Properties map[string]any
	OccurredAt *time.Time
	// ClientEventID is the client's own id for the event: a repeat of an id in a Workspace is a no-op.
	ClientEventID string
	// Bytes is the size of the event as JSON.
	Bytes int
}

// CollectInput is one batch of a tracker.
type CollectInput struct {
	Events []CollectEventInput
	// SentAt is the client's clock as it sent the batch, against which an event's OccurredAt is an age.
	SentAt time.Time
	// MaxEventBytes is the most one event may measure.
	MaxEventBytes int64
}

// maxActionLength is the most characters the action of a collected event has, as the contract says in
// words: a bound there would refuse the whole batch for it.
const maxActionLength = 255

// ErrVisitorIDRequired refuses a Visitor id that is blank: there is no device to bind or collect
// for.
var ErrVisitorIDRequired = validation.RefuseField(fieldname.VisitorID, "visitors: visitorId is required", i18n.ErrorsVisitorIdRequired)

// VisitorID is the Visitor id raw names, trimmed: blank is ErrVisitorIDRequired, and one outside
// the contract's bounds (visitorbounds.ID) is refused on visitorId. Every operation of the module
// reads a Visitor id through it; a caller that must refuse a blank one before anything else (an
// Identify, before its token is read) asks it first.
func VisitorID(raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if id == "" {
		return "", ErrVisitorIDRequired
	}
	if err := validation.Length(fieldname.VisitorID, id, visitorbounds.IDMinLength, visitorbounds.IDMaxLength); err != nil {
		return "", err
	}
	return id, nil
}

// EventsStitchedArgs is the job that says an Identify stitched a Visitor's earlier Events onto a
// Contact: stitching announces none of them. One job stands for all of a Visitor's, which its worker
// may take a part at a time (AfterEventID), and names rows alone, nothing of a person.
type EventsStitchedArgs struct {
	jobkind.Workspace

	VisitorRowID int64 `json:"visitorRowId"`
	ContactID    int64 `json:"contactId"`
	// AfterEventID is the last Event row an earlier job of the same Identify read; zero for the first.
	AfterEventID int64 `json:"afterEventId,omitempty"`
}

func (EventsStitchedArgs) Kind() string { return "visitor_events_stitched" }
func (EventsStitchedArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: events.QueueEvents}
}

// BindInput binds the Visitor VisitorID to the Contact ContactID.
type BindInput struct {
	// Visitor is the Visitor to bind, in the tracker's namespace or an Event source's.
	Visitor   Ref
	ContactID int64
	// Claimed binds as a claim does (ADR 0171): only a Visitor that is anonymous or the Contact's
	// already. A proven bind moves the Visitor from any Contact.
	Claimed bool
}

// BindIn binds the Visitor to the Contact, inside the transaction s is bound to: the device an
// Identify resolved. It creates the Visitor when it has not been seen, marks it seen now, binds it
// and stitches its earlier anonymous Events onto the Contact (events.StitchVisitor), so
// pre-identify behavior becomes visible to segmentation, queues the fact that it stitched
// some (EventsStitchedArgs), and gives it the Visitor's Orders of no
// Contact (orders.AttachVisitorIn). A claim leaves a Visitor of another Contact where it is and
// stitches nothing. It returns the Visitor as it was seen, before the
// bind, whose Bindings a proven Identify hands over.
func (m *Module) BindIn(ctx context.Context, s *scoped.Scoped, in BindInput) (*ent.Visitor, error) {
	ref, err := in.Visitor.checked()
	if err != nil {
		return nil, err
	}
	vis, err := findOrCreateVisitor(ctx, s, ref, m.now())
	if err != nil {
		return nil, err
	}
	if in.Claimed && vis.ContactID != nil && *vis.ContactID != in.ContactID {
		return vis, nil
	}
	if err := s.Visitor().UpdateOneID(vis.ID).SetContactID(in.ContactID).SetLastSeenAt(m.now()).Exec(ctx); err != nil {
		return nil, err
	}
	visitorRef := events.VisitorRef{EventSourceID: ref.EventSourceID, VisitorID: ref.VisitorID}
	if err := trackingattempts.StitchVisitor(ctx, s, visitorRef, in.ContactID); err != nil {
		return nil, err
	}
	stitched, err := events.StitchVisitor(ctx, s, visitorRef, in.ContactID)
	if err != nil {
		return nil, err
	}
	if stitched > 0 {
		args := EventsStitchedArgs{WorkspaceID: s.WorkspaceID(), VisitorRowID: vis.ID, ContactID: in.ContactID}
		if err := m.bus.EnqueueIn(ctx, s, args, nil); err != nil {
			return nil, fmt.Errorf("queue the job of the stitched Events: %w", err)
		}
		if err := m.sources.LaterIn(ctx, s, in.ContactID); err != nil {
			return nil, err
		}
	}
	if err := m.orders.AttachVisitorIn(ctx, s, visitorRef, in.ContactID); err != nil {
		return nil, err
	}
	return vis, nil
}

// EnsureIn returns the Visitor visitorID (VisitorID), creating it when it has not been seen; a
// Visitor that exists is left as it is. A chat started on its behalf binds to it
// (internal/domain/contacts/bindings).
func (m *Module) EnsureIn(ctx context.Context, s *scoped.Scoped, visitorID string) (*ent.Visitor, error) {
	visitorID, err := VisitorID(visitorID)
	if err != nil {
		return nil, err
	}
	// A Visitor already there is left as it is, and read below like a new one.
	err = s.Visitor().Create().SetVisitorID(visitorID).SetLastSeenAt(m.now()).
		OnConflictColumns(visitor.FieldWorkspaceID, visitor.FieldEventSourceID, visitor.FieldVisitorID).
		DoNothing().
		Exec(ctx)
	_, err = db.Inserted(err)
	if err != nil {
		return nil, fmt.Errorf("create visitor: %w", err)
	}
	return s.Visitor().Query().Where(Ref{VisitorID: visitorID}.Match()...).Only(ctx)
}

// The unique constraint of the Visitor's table (ADR 0106): one Visitor per Visitor id in the tracker's
// namespace and in each Event source's, which EnsureIn and findOrCreateVisitor insert ON CONFLICT on.
var _ = db.Declare(
	db.Fault(visitornamespace.VisitorIndex, "a Visitor is inserted ON CONFLICT (workspace_id, event_source_id, visitor_id), and neither its Visitor id nor its Event source ever changes"),
)

// Collect records each event of the batch on its own (ADR 0356) and says what became of each, in order.
// An event is refused, and the others are not, when it is outside the contract's bounds (its visitor
// id, action, client event id or size) and with events.ErrRejected when it claims a reserved action:
// delivery, consent and Contact lifecycle facts are the system's alone. Only a visit, which nobody but
// the browser sees start, is taken (recordVisit). Any other error ends the batch
// and is returned: the client sends all of it again, and the events recorded before are not repeated.
// Every Visitor of the batch is marked seen at the one time the batch arrived.
func (m *Module) Collect(ctx context.Context, s *scoped.Scoped, in CollectInput) (batch.Result[struct{}], error) {
	result := batch.Result[struct{}]{Items: make([]batch.Item[struct{}], len(in.Events))}
	// The tracker's entry (ADR 0260): each Event is counted as it is read, stored or refused; an
	// Event after the one that failed is not stored either, so it counts as refused too.
	err := eventintake.Intake(ctx, intakemetrics.TrackerEntry, len(in.Events), func(ctx context.Context) error {
		c := collection{module: m, scoped: s, now: m.now(), in: in, resolved: map[string]Identity{}}
		for i, evt := range in.Events {
			err := c.record(trackingintake.At(ctx, i), evt)
			switch {
			case err == nil:
			case eventintake.IntakeReason(err) == intakemetrics.ReasonFailed:
				return &eventintake.PartialError{Done: i, Err: err}
			default:
				result.Items[i].Err = err
				eventintake.RefuseEach(trackingintake.At(ctx, i), err)
			}
		}
		return nil
	})
	return result, err
}

// collection is one batch as it is recorded.
type collection struct {
	module *Module
	scoped *scoped.Scoped
	now    time.Time
	in     CollectInput
	// resolved is the identified Visitors of the batch: it is mostly one device's, so the Contact found
	// for one of its Events stands for the later ones.
	resolved map[string]Identity
}

// record records evt in a transaction of its own.
func (c *collection) record(ctx context.Context, evt CollectEventInput) error {
	if err := checkEvent(evt, c.in.MaxEventBytes); err != nil {
		return err
	}
	if evt.Action == systemevent.VisitStarted {
		return c.recordVisit(ctx, evt)
	}
	ev := &events.CollectedEvent{
		WorkspaceID: c.scoped.WorkspaceID(), VisitorID: strings.TrimSpace(evt.VisitorID), Action: evt.Action,
		Properties: evt.Properties, OccurredAt: c.happened(evt.OccurredAt),
		DedupID: events.DedupKey(events.SourceCollect, c.scoped.WorkspaceID(), evt.ClientEventID),
	}
	who, known := c.resolved[ev.VisitorID]
	if err := c.module.bus.WithinScopedTx(ctx, c.scoped, func(ts *scoped.Scoped) error {
		_, err := c.module.orders.AcceptIn(ctx, ts, ev, func(context.Context) error {
			if !known {
				var err error
				if who, err = resolveIdentity(ctx, ts, Ref{VisitorID: ev.VisitorID}, c.now); err != nil {
					return err
				}
			}
			ev.ContactID, ev.SubjectID, ev.Email, ev.Phone = who.ContactID, who.SubjectID, who.Email, who.Phone
			trackingintake.Attribute(ctx, who.ContactID)
			return nil
		})
		return err
	}); err != nil {
		return err
	}
	// Only a Contact is remembered: an Identify may bind an anonymous Visitor while its batch is recorded.
	if who.ContactID != 0 {
		c.resolved[ev.VisitorID] = who
	}
	trackingintake.Committed(ctx)
	return nil
}

// happened is Happened for an event of the batch; one with no time happened as it was received.
func (c *collection) happened(at *time.Time) time.Time {
	if at == nil {
		return c.now
	}
	return Happened(c.now, c.in.SentAt, *at)
}

// Happened is when something the client dates occurredAt happened by the server's clock: the receipt
// less its age by the client's, sentAt less occurredAt (ADR 0356). What the client dates after it was
// sent happened as it was received.
func Happened(receipt, sentAt, occurredAt time.Time) time.Time {
	if occurredAt.After(sentAt) {
		return receipt
	}
	return receipt.Add(-sentAt.Sub(occurredAt))
}

// Identity is the Contact a device resolves to at event-ingest time. A
// zero ContactID means anonymous (the device is not yet identified); the event is
// recorded with a null contact_id and stitched onto a Contact at the next Identify.
type Identity struct {
	ContactID int64
	SubjectID string
	Email     string
	Phone     string
}

// Ref names a Visitor: its id, in the tracker's namespace (no Event source) or an Event source's.
type Ref struct {
	// EventSourceID is the Event source whose anonymousId the Visitor is; nil for the tracker's.
	EventSourceID *int64
	VisitorID     string
}

// Match is the predicates that select the Visitor the Ref names: its id in the namespace of its
// Event source, or in the tracker's when it has none.
func (r Ref) Match() []predicate.Visitor {
	if r.EventSourceID == nil {
		return []predicate.Visitor{visitor.VisitorID(r.VisitorID), visitor.EventSourceIDIsNil()}
	}
	return []predicate.Visitor{visitor.VisitorID(r.VisitorID), visitor.EventSourceID(*r.EventSourceID)}
}

// checked is the Ref with its Visitor id checked (VisitorID).
func (r Ref) checked() (Ref, error) {
	id, err := VisitorID(r.VisitorID)
	r.VisitorID = id
	return r, err
}

// SeeIn creates the Visitor ref names when it has not been seen and marks it seen now, inside the
// transaction ts is bound to, and says which Contact it is, if any: an Event of an anonymousId an
// identify has bound belongs to its Contact.
func (m *Module) SeeIn(ctx context.Context, ts *scoped.Scoped, ref Ref) (Identity, error) {
	return resolveIdentity(ctx, ts, ref, m.now())
}

func resolveIdentity(ctx context.Context, s *scoped.Scoped, ref Ref, now time.Time) (Identity, error) {
	vis, err := findOrCreateVisitor(ctx, s, ref, now)
	if err != nil {
		return Identity{}, err
	}
	if vis.ContactID == nil {
		return Identity{}, nil // anonymous
	}
	c, err := s.Contact().Query().
		Where(contact.ID(*vis.ContactID)).
		Select(contact.FieldID, contact.FieldSubjectID, contact.FieldEmail, contact.FieldPhone).
		Only(ctx)
	if ent.IsNotFound(err) {
		return Identity{}, nil // contact gone; treat as anonymous
	}
	if err != nil {
		return Identity{}, err
	}
	return Identity{
		ContactID: c.ID,
		SubjectID: lo.FromPtr(c.SubjectID),
		Email:     lo.FromPtr(c.Email).String(),
		Phone:     lo.FromPtr(c.Phone),
	}, nil
}

// checkEvent refuses a collected event outside the contract's bounds: its size, its visitor id
// (VisitorID), its action and its client event id (visitorbounds.ClientEventID). An action of the
// system's is refused too, but for the visit, which the tracker reports.
func checkEvent(evt CollectEventInput, maxBytes int64) error {
	if int64(evt.Bytes) > maxBytes {
		return &http.MaxBytesError{Limit: maxBytes}
	}
	if _, err := VisitorID(evt.VisitorID); err != nil {
		return err
	}
	if err := validation.Length(fieldname.Action, evt.Action, 1, maxActionLength); err != nil {
		return err
	}
	if err := CheckClientEventID(evt.ClientEventID); err != nil {
		return err
	}
	if evt.Action == systemevent.VisitStarted {
		return nil
	}
	return eventintake.CheckAction(evt.Action)
}

// CheckClientEventID validates a required client event id. A caller accepting events without
// an id skips this check when the id is absent.
func CheckClientEventID(id string) error {
	return validation.Length(fieldname.ClientEventID, id, visitorbounds.ClientEventIDMinLength, visitorbounds.ClientEventIDMaxLength)
}

// findOrCreateVisitor creates the Visitor visitorID seen now, or marks the one there seen now: one
// statement, so two batches of a new device do not race to create it.
func findOrCreateVisitor(ctx context.Context, s *scoped.Scoped, ref Ref, now time.Time) (*ent.Visitor, error) {
	ref, err := ref.checked()
	if err != nil {
		return nil, err
	}
	id, err := s.Visitor().Create().
		SetVisitorID(ref.VisitorID).
		SetNillableEventSourceID(ref.EventSourceID).
		SetLastSeenAt(now).
		OnConflictColumns(visitor.FieldWorkspaceID, visitor.FieldEventSourceID, visitor.FieldVisitorID).
		Update(func(u *scoped.VisitorScopedUpsert) { u.UpdateLastSeenAt().UpdateUpdatedAt() }).
		ID(ctx)
	if err != nil {
		return nil, err
	}
	return s.Visitor().Get(ctx, id)
}
