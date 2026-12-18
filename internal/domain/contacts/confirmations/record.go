// Package confirmations is the one place a Confirmation (confirmed opt-in) is written (ADR 0013,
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

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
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

// Page returns one page of the Workspace's Confirmations read by cursor (ADR 0222), newest first
// with the id as the tiebreaker. A cursor no page handed out is pagination.ErrBadCursor.
func (m *Module) Page(ctx context.Context, s *ent.Scoped, p pagination.NewestParams) (pagination.NewestPage[*ent.Confirmation], error) {
	return pagination.ReadNewest(ctx, s.Confirmation().Query(), p, func(r *ent.Confirmation) pagination.Newest { return pagination.NewestOf(r.CreatedAt, r.ID) })
}

// Read returns the Confirmation of the Workspace with the given id; ErrNotFound when it has none.
func (m *Module) Read(ctx context.Context, s *ent.Scoped, id int64) (*ent.Confirmation, error) {
	row, err := s.Confirmation().Get(ctx, id)
	return row, db.NotFoundAs(err, ErrNotFound)
}

// strength ranks how a Confirmation was obtained, the strongest highest (ADR 0077): the person
// clicking the double opt-in link, the person texting START, consent an API client or an import
// collected with its evidence, and last a prior basis an admin asserted when confirmed opt-in was
// turned on, and below it the one that followed its Contact to a new address (ADR 0274).
var strength = map[provenance.Confirmation]int{
	provenance.Carried:              0,
	provenance.Grandfathered:        1,
	provenance.ImportedConfirmation: 2,
	provenance.Keyword:              3,
	provenance.DoubleOptIn:          4,
}

// Stronger reports whether a Confirmation obtained as a is stronger evidence than one obtained as
// b: only a stronger one replaces a Confirmation that stands, so the evidence on record is the best
// the Workspace has.
func Stronger(a, b provenance.Confirmation) bool {
	return strength[a] > strength[b]
}

// Evidence is the evidence of consent collected outside sphericon (ADR 0077): the wording the
// person was shown, where it was collected and the brand they agreed to hear from. It is kept in
// the immutable confirmed Event of its Channel and projected on the Confirmation.
type Evidence struct {
	Wording, Source, Brand string
	// OccurredAt is when the person gave the consent (ADR 0154); the zero time, or one after now,
	// is now.
	OccurredAt time.Time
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
	at   consentstamps.Occurrence
	form *linktarget.ConfirmationForm
	// liftedRefusal is present for keyword proof.
	liftedRefusal *bool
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
// 0154): provenance is checked first, then time.
func (m *Module) recordIn(ctx context.Context, s *ent.Scoped, g grant) (bool, error) {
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
		standing = nil
	case err != nil:
		return false, fmt.Errorf("find confirmation: %w", err)
	case !Stronger(g.provenance, standing.Provenance):
		return false, nil
	}
	admitted, err := m.stamps.AdmitHeld(ctx, s, held, consentstamps.Observation{Key: key, Fact: consentstamps.Confirmation, Occurred: g.at})
	switch {
	case err != nil:
		return false, err
	case !admitted && standing == nil:
		return false, ErrSuperseded
	case !admitted:
		return false, nil
	case standing != nil:
		g.form = nil // A stronger proof for a standing Confirmation is not a new opt-in.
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
		SetProvenance(g.provenance)
	if g.contactID != 0 {
		create.SetContactID(g.contactID)
	}
	if ev := g.evidence; ev != nil {
		create.SetWording(ev.Wording).SetSource(ev.Source).SetBrand(ev.Brand)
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
	if err := m.bus.PublishIn(ctx, s, proof); err != nil {
		return false, err
	}
	return true, nil
}

// standingOf reads the Confirmation of destination on channel.
func standingOf(ctx context.Context, s *ent.Scoped, channel channels.Channel, destination string) (*ent.Confirmation, error) {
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
// sms.confirmed for a phone number. The distinct actions keep a Trigger on one Channel's proof
// from matching the other's.
func (g grant) proof(workspaceID int64) (events.DomainEvent, error) {
	switch g.channel {
	case channels.Email:
		e := &contactevents.EmailConfirmed{
			WorkspaceID: workspaceID, ContactID: g.contactID, Email: g.destination,
			Provenance: g.provenance, IP: g.ip, Via: g.via, Form: g.form, ObservedAt: g.at.At,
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
	}
	return nil, fmt.Errorf("record confirmation: no consent Event on channel %q", g.channel)
}

// WithdrawInput is a withdrawal of the consent of a Destination on a Channel.
type WithdrawInput struct {
	Channel     channels.Channel
	Destination string
	// At is when the person withdrew (ADR 0154).
	At consentstamps.Occurrence
}

// Withdraw deletes the Confirmation of the Destination on the Channel: an opt-out of everything
// invalidates it (ADR 0013, ADR 0077), so stale consent never silently reactivates and only a new
// Confirmation makes the destination reachable again. The immutable confirmed Event stays as proof
// ("confirmed at T1, left at T2"). A withdrawal older than the Confirmation standing withdraws
// nothing (ADR 0154). Run it inside the transaction s is bound to.
func (m *Module) Withdraw(ctx context.Context, s *ent.Scoped, in WithdrawInput) error {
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
