// Package confirmations is the one place a Confirmation is written (ADR 0013,
// ADR 0077, ADR 0102): the derived destination-keyed row with the immutable confirmed Event of its
// Channel. It records the consent a double opt-in link, a START texted to the Workspace or the
// evidence an API client or an import collected gives, reads the SMS consent of a Contact's phone, and drops a
// Confirmation an opt-out of everything ends. On SMS the opt-in and the opt-out are one number's:
// a START lifts the opt-out (unsubscribes) as it records the Confirmation.
package confirmations

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
)

// Module records, reads and withdraws the Confirmations of a Workspace. It publishes each
// Confirmation's proof in the transaction of the scope it is given, through the bus.
type Module struct {
	bus *events.Bus
	// unsubs is the opt-outs a START lifts and the SMS consent of a phone reads.
	unsubs *unsubscribes.Module
	// stamps orders the consent observations of a Destination (ADR 0154), and locks holds the
	// Contact a Confirmation names.
	stamps     *consentstamps.Module
	superseded *consentstamps.Superseded
	locks      *contactlock.Module
	tracking   *engagementtracking.Module
	now        func() time.Time
}

// New builds the confirmations module over the bus whose transactions its operations join, the
// opt-outs and the Instance clock, which dates a consent given now.
func New(bus *events.Bus, unsubs *unsubscribes.Module, now func() time.Time) *Module {
	return &Module{
		bus: bus, unsubs: unsubs, tracking: engagementtracking.New(bus, now), stamps: consentstamps.New(), superseded: consentstamps.NewSuperseded(bus), locks: contactlock.New(), now: now,
	}
}

// ErrNotFound is the refusal of a Confirmation the Workspace does not have.
var ErrNotFound = validation.NotFound("confirmation: not found", i18n.ErrorsConfirmationNotFound)

// List returns one page of the Workspace's Confirmations, newest first by id, the one list /api reads (ADR 0342).
func (m *Module) List(ctx context.Context, s *scoped.Scoped, p pagination.Params) (pagination.Page[*ent.Confirmation], error) {
	return pagination.List(ctx, p, s.Confirmation().Query().Order(ent.Desc(confirmation.FieldID)))
}

// Read returns the Confirmation of the Workspace with the given id; ErrNotFound when it has none.
func (m *Module) Read(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Confirmation, error) {
	row, err := s.Confirmation().Get(ctx, id)
	return row, db.NotFoundAs(err, ErrNotFound)
}

// Evidence is the evidence of consent collected outside sphericon (ADR 0077): the wording the
// person was shown, where it was collected and the brand they agreed to hear from. It is kept in
// the immutable confirmed Event of its Channel and projected on the Confirmation.
type Evidence struct {
	Wording, Source, Brand string
	kind                   evidenceKind
	// OccurredAt is when the person gave the consent (ADR 0154); the zero time, or one after now,
	// is now.
	OccurredAt time.Time
}

// evidenceKind is who states the consent, which decides what the Evidence must hold beside its source.
type evidenceKind int

const (
	// collected is a consent a customer collected: the wording and the brand.
	collected evidenceKind = iota
	// storeSubscription is a store's own subscription state: neither.
	storeSubscription
	// signUpItem is a consent to the Instance's own Sign-up item: the wording alone.
	signUpItem
)

// StoreEmailSubscription records the store's own subscription state (ADR 0339).
// The adapter reports neither the original question nor the brand shown to the customer.
func StoreEmailSubscription(source string) Evidence {
	return Evidence{Source: source, kind: storeSubscription}
}

// SignUpItemConsent is the consent a User gave on a Sign-up item of the Instance (ADR 0231): the
// line they agreed to, where they answered and when. The Instance knows no brand to name.
func SignUpItemConsent(line, source string, occurredAt time.Time) Evidence {
	return Evidence{Wording: line, Source: source, OccurredAt: occurredAt, kind: signUpItem}
}

// grant is one Confirmation to record.
type grant struct {
	channel     channels.Channel
	destination string
	provenance  provenance.Confirmation
	// evidence is nil for a Confirmation that carries none (a double opt-in, a keyword).
	evidence *Evidence
	// contactID is the Contact the Destination belongs to, 0 when none does.
	contactID int64
	// held is true when contactID was read referenced already (holderOf), so recordIn need not
	// reference it again.
	held bool
	// ip is the confirming client's address, on a double opt-in.
	ip string
	// via names the change that brought a carried Confirmation; "" on every other.
	via string
	// at is when the consent was given (ADR 0154).
	at   consentorder.Occurrence
	form *linktarget.ConfirmationForm
	// liftedRefusal is present for keyword proof.
	liftedRefusal *bool
	// captured says possession was shown by the link of a Captured message: the Confirmation counts
	// only for a captured send, moves no consent stamp and replaces no other proof.
	captured bool
}

// ErrSuperseded refuses a Confirmation given before the destination's consent was withdrawn: it
// changes nothing (ADR 0154).
var ErrSuperseded = validation.Conflict("consent: withdrawn after this confirmation was given", i18n.ErrorsConsentSuperseded)

// The unique constraint of the Confirmation's table (ADR 0106): one Confirmation
// per (Channel, Destination), which recordIn writes ON CONFLICT DO NOTHING.
var _ = db.Declare(
	db.Fault("confirmations_ws_channel_dest", "recordIn inserts ON CONFLICT (workspace_id, channel, destination) DO NOTHING"),
)

// recordIn writes g as the Confirmation of its (Channel, Destination) unless one as strong or
// stronger stands, and publishes its Channel's proof (grant.proof) when it writes, in the
// transaction s is bound to. A weaker or equal one leaves everything as it was and
// publishes nothing, so a repeated request is a no-op; so does one that a concurrent request beat
// to the row. It reports whether it wrote g's Confirmation now. One
// given before the destination's Confirmation state was last set (an opt-out of everything
// withdrew it later) records nothing either, and is ErrSuperseded when no Confirmation stands (ADR
// 0154): provenance is checked first, then time. A captured grant (ADR 0058) is weaker than every
// other: it writes only where none stands, leaves the consent stamp as it was and is replaced by any
// proof that is not captured.
func (m *Module) recordIn(ctx context.Context, s *scoped.Scoped, g grant) (bool, error) {
	key := consentstamps.Everything(g.channel, g.destination)
	held, err := m.stamps.Hold(ctx, s, key)
	if err != nil {
		return false, err
	}
	standing, err := s.Confirmation().Query().Where(
		confirmation.ChannelEQ(g.channel),
		confirmation.DestinationEQ(g.destination),
	).Only(ctx)
	switch {
	case ent.IsNotFound(err):
		standing, err = nil, nil
	case err != nil:
		return false, fmt.Errorf("find confirmation: %w", err)
	case g.captured:
		return false, nil
	case !standing.Captured && !consentorder.Stronger(g.provenance, standing.Provenance):
		return false, nil
	}
	admitted := true
	if !g.captured {
		admitted, err = m.stamps.AdmitHeld(ctx, s, held, consentstamps.Observation{Key: key, Fact: consentstamps.Confirmation, Occurred: g.at})
	}
	switch {
	case err != nil:
		return false, err
	// A captured Confirmation is no consent a later one is ordered after.
	case !admitted && (standing == nil || standing.Captured):
		return false, ErrSuperseded
	case !admitted:
		return false, nil
	case standing != nil:
		if !standing.Captured {
			g.form = nil // A stronger proof for a standing Confirmation is not a new opt-in.
		}
		// The stronger Confirmation replaces the row whole, so its evidence and time are its own;
		// the replaced one's Event stays in the log.
		if err := s.Confirmation().DeleteOneID(standing.ID).Exec(ctx); err != nil {
			return false, fmt.Errorf("replace confirmation: %w", err)
		}
	}
	// The Contact may be gone by now (erased between the send and the click): the Confirmation is
	// keyed by its destination and is recorded unlinked.
	if !g.held {
		if g.contactID, err = m.locks.Referenced(ctx, s, g.contactID); err != nil {
			return false, fmt.Errorf("lock the confirmation's contact: %w", err)
		}
	}
	create := s.Confirmation().Create().
		SetChannel(g.channel).
		SetDestination(g.destination).
		SetProvenance(g.provenance).
		SetCaptured(g.captured)
	if g.contactID != 0 {
		create.SetContactID(g.contactID)
	}
	if ev := g.evidence; ev != nil {
		create.SetSource(ev.Source).
			SetNillableWording(lo.EmptyableToPtr(ev.Wording)).
			SetNillableBrand(lo.EmptyableToPtr(ev.Brand))
	}
	proof, err := g.proof(s.WorkspaceID())
	if err != nil {
		return false, err
	}
	err = create.
		OnConflictColumns(confirmation.FieldWorkspaceID, confirmation.FieldChannel, confirmation.FieldDestination).
		DoNothing().
		Exec(ctx)
	inserted, err := db.Inserted(err)
	if err != nil {
		return false, fmt.Errorf("record confirmation: %w", err)
	}
	if !inserted {
		// A concurrent request recorded the destination first: its Confirmation stands, and its
		// proof is its own.
		return false, nil
	}
	if g.captured {
		// History: it starts no Automation and reaches no Webhook endpoint.
		ctx = events.WithCause(ctx, events.Backfill())
	}
	if err := m.bus.PublishIn(ctx, s, proof); err != nil {
		return false, err
	}
	return true, nil
}

// standingOf reads the Confirmation of destination on channel.
func standingOf(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination string) (*ent.Confirmation, error) {
	standing, err := s.Confirmation().Query().Where(
		confirmation.ChannelEQ(channel),
		confirmation.DestinationEQ(destination),
	).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("read confirmation: %w", err)
	}
	return standing, nil
}

// proof is the immutable Event of g, its Channel's own: email.confirmed for an email address,
// sms.confirmed or whatsapp.confirmed for a phone number. The distinct actions keep a Trigger on one Channel's proof
// from matching the other's.
func (g grant) proof(workspaceID int64) (events.DomainEvent, error) {
	switch g.channel {
	case channels.Email:
		e := &contactevents.EmailConfirmed{
			WorkspaceID: workspaceID, ContactID: g.contactID, Email: g.destination,
			Provenance: g.provenance, IP: g.ip, Via: g.via, Form: g.form, ObservedAt: g.at.At, Captured: g.captured,
		}
		if ev := g.evidence; ev != nil {
			e.Wording, e.Source, e.Brand = ev.Wording, ev.Source, ev.Brand
		}
		return e, nil
	case channels.SMS:
		e := &contactevents.SmsConfirmed{
			WorkspaceID: workspaceID, ContactID: g.contactID, Phone: g.destination, Provenance: g.provenance,
			ObservedAt: g.at.At, LiftedRefusal: g.liftedRefusal,
		}
		if ev := g.evidence; ev != nil {
			e.Wording, e.Source, e.Brand = ev.Wording, ev.Source, ev.Brand
		}
		return e, nil
	case channels.Telegram:
		// A Binding is Telegram's opt-in: no Confirmation is recorded on it, so it has no consent Event.
	case channels.WhatsApp:
		e := &contactevents.WhatsAppConfirmed{
			WorkspaceID: workspaceID, ContactID: g.contactID, Phone: g.destination, Provenance: g.provenance,
			ObservedAt: g.at.At, LiftedRefusal: g.liftedRefusal,
		}
		if ev := g.evidence; ev != nil {
			e.Wording, e.Source, e.Brand = ev.Wording, ev.Source, ev.Brand
		}
		return e, nil
	}
	return nil, fmt.Errorf("record confirmation: no consent Event on channel %q", g.channel)
}

// WithdrawInput is a withdrawal of the consent of a Destination on a Channel.
type WithdrawInput struct {
	Channel     channels.Channel
	Destination string
	// At is when the person withdrew (ADR 0154).
	At consentorder.Occurrence
}

// Withdraw deletes the Confirmation of the Destination on the Channel: an opt-out of everything
// invalidates it (ADR 0013, ADR 0077), so stale consent never silently reactivates and only a new
// Confirmation makes the destination reachable again. The immutable confirmed Event stays as proof
// ("confirmed at T1, left at T2"). A withdrawal older than the Confirmation standing withdraws
// nothing (ADR 0154). Run it inside the transaction s is bound to.
func (m *Module) Withdraw(ctx context.Context, s *scoped.Scoped, in WithdrawInput) error {
	admitted, err := m.stamps.Admit(ctx, s, consentstamps.Observation{
		Key: consentstamps.Everything(in.Channel, in.Destination), Fact: consentstamps.Confirmation, Occurred: in.At, Refusal: true,
	})
	if err != nil || !admitted {
		return err
	}
	_, err = s.Confirmation().Delete().Where(
		confirmation.ChannelEQ(in.Channel),
		confirmation.DestinationEQ(in.Destination),
	).Exec(ctx)
	return err
}
