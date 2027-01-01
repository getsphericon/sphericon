package confirmations

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/clientip"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// RecordConfirmationIn writes the derived Confirmation read-model row (provenance
// double_opt_in) and publishes the immutable email.confirmed Event in the transaction s is bound to
// (ADR 0013) — the positive mirror of the unsubscribe link. The click on an unexpired
// link is the person's own act on fresh proof, so before the Confirmation it lifts the address's
// opt-out of everything (liftEverything); a per-source opt-out stays. It is keyed
// by destination, so it records even if the contact was deleted between send and
// click. A repeated POST (mailbox retry, double click) is a complete no-op: the
// confirmation stands and no second Event is logged. The same click verifies the address (ADR 0428),
// which is the Contact's: contacts.Module.ConfirmEmail opens the transaction and does both. The link is
// followed now, by the module's clock.
func (m *Module) RecordConfirmationIn(ctx context.Context, s *scoped.Scoped, target linktarget.Confirmation, proof destinationproof.Proof) error {
	address, err := emailaddress.Parse(target.Destination)
	if errors.Is(err, emailaddress.ErrRequired) || (err == nil && target.WorkspaceID == 0) {
		return nil
	}
	if err != nil {
		return err // the link was signed with it: a string that is no address is a fault, not a no-op
	}
	ret := emailReturn{module: m, address: address, via: events.ResubscribedViaConfirmation, proof: proof}
	return ret.record(ctx, s, target)
}

// ReturnFromEverythingIn confirms the return of the address holder has from its standing opt-out of
// everything, in the transaction s is bound to, and reports whether one stood: without it the return
// has nothing to record. contacts.Module.ReturnFromEverything opens the transaction.
func (m *Module) ReturnFromEverythingIn(ctx context.Context, s *scoped.Scoped, holder contactlock.Locked, proof destinationproof.Proof) (bool, error) {
	c := holder.Contact()
	if c == nil || c.Email == nil {
		return false, nil
	}
	left, err := m.leftEverything(ctx, s, *c.Email)
	if err != nil || !left {
		return false, err
	}
	ret := emailReturn{module: m, address: *c.Email, via: events.ResubscribedViaPage, proof: proof}
	return true, ret.record(ctx, s, linktarget.Confirmation{WorkspaceID: s.WorkspaceID(), Destination: c.Email.String(), ContactID: c.ID})
}

// emailReturn is the confirmed return by link or through the Preference page.
type emailReturn struct {
	module  *Module
	address emailaddress.Address
	via     string
	proof   destinationproof.Proof
}

func (r emailReturn) record(ctx context.Context, s *scoped.Scoped, target linktarget.Confirmation) error {
	dest := r.address.String()
	m := r.module
	if err := r.proof.Require(s.WorkspaceID(), channels.Email, dest); err != nil {
		return err
	}

	at := m.now()
	// A link of an erased Workspace has nothing left to record into.
	erased, err := workspaces.NewErasures().Erased(ctx, s)
	if err != nil || erased {
		return err
	}
	if err := r.liftEverything(ctx, s, target.ContactID, at); err != nil {
		return err
	}
	_, err = m.recordIn(ctx, s, grant{
		channel: channels.Email, destination: dest, provenance: provenance.DoubleOptIn,
		contactID: target.ContactID, ip: clientip.FromContext(ctx), at: consentorder.At(at), form: target.Form,
		captured: r.proof.Captured(),
	})
	if errors.Is(err, ErrSuperseded) {
		// The address left after the link was followed: the click changed nothing, and is in the
		// Contact's history as such (ADR 0154).
		return m.superseded.Publish(ctx, s, consentstamps.Everything(channels.Email, dest), contactevents.ConsentSuperseded{
			Observation: events.ObservationStart, ObservedAt: at,
		})
	}
	if err != nil || target.FormEngagementConsentAt == 0 {
		return err
	}
	return m.grantFormTracking(ctx, s, engagementtracking.RecordInput{
		Destination: dest, OccurredAt: time.Unix(target.FormEngagementConsentAt, 0), Captured: r.proof.Captured(),
	})
}

// grantFormTracking records the Engagement tracking consent a form's permission gave in's email
// Destination when it occurred, captured when the link that proved it was. A refusal of tracking the person made stands: nothing is recorded then
// and it is no error (ErrRefusalStands).
func (m *Module) grantFormTracking(ctx context.Context, s *scoped.Scoped, in engagementtracking.RecordInput) error {
	in.Channel, in.State, in.Provenance = channels.Email, engagementtracking.Granted, engagementtracking.OnsiteForm
	_, err := m.tracking.RecordIn(ctx, s, in)
	if errors.Is(err, engagementtracking.ErrRefusalStands) {
		return nil
	}
	return err
}

// ObserveForm decides what a form submit observing target's address does to its consent, in the
// transaction s is bound to. It reports whether the person must confirm the address (double
// opt-in): the Workspace sends marketing email only to a Verified address or the address opted out of everything, and the
// caller then sends the confirmation request, which this module cannot. Otherwise it grants what the
// submit permitted (grantFormPermission). The confirmation
// carry (Carry) and the import (contactimports) keep their own rules: Carry moves a Confirmation
// that already exists and an import records consent its file names with evidence; neither asks a
// person to confirm.
func (m *Module) ObserveForm(ctx context.Context, s *scoped.Scoped, target linktarget.Confirmation, observedAt time.Time) (bool, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return false, err
	}
	if ws.RequireVerifiedAddress {
		return true, nil
	}
	optedOut, err := m.unsubs.OptedOutOfEverything(ctx, s, channels.Email, target.Destination)
	if err != nil || optedOut {
		return optedOut, err
	}
	return false, m.grantFormPermission(ctx, s, target, observedAt)
}

// GrantFormPermission applies the permission of a form submit that no confirmation email can ask for,
// since the Workspace has none set up: no click would bring it later. An address that opted out of
// everything is left as it is, since only the person's own confirmation returns it.
func (m *Module) GrantFormPermission(ctx context.Context, s *scoped.Scoped, target linktarget.Confirmation, observedAt time.Time) error {
	optedOut, err := m.unsubs.OptedOutOfEverything(ctx, s, channels.Email, target.Destination)
	if err != nil || optedOut {
		return err
	}
	return m.grantFormPermission(ctx, s, target, observedAt)
}

// grantFormPermission grants target's address Engagement tracking consent as of observedAt when the
// submit carried the permission (target.FormEngagementConsentAt), a standing refusal of tracking left as it is.
func (m *Module) grantFormPermission(ctx context.Context, s *scoped.Scoped, target linktarget.Confirmation, observedAt time.Time) error {
	if target.FormEngagementConsentAt == 0 {
		return nil
	}
	return m.grantFormTracking(ctx, s, engagementtracking.RecordInput{Destination: target.Destination, OccurredAt: observedAt})
}

// leftEverything reports whether an opt-out of everything stands on the address, read under the stamp
// that orders an opt-out. One the person returned from through a Captured message stands too.
func (m *Module) leftEverything(ctx context.Context, s *scoped.Scoped, address emailaddress.Address) (bool, error) {
	key := consentstamps.Everything(channels.Email, address.String())
	if _, err := m.stamps.Hold(ctx, s, key); err != nil {
		return false, err
	}
	_, err := m.unsubs.Get(ctx, s, unsubscribes.Key{Channel: key.Channel, Destination: key.Destination, Source: key.Source})
	if ent.IsNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

// liftEverything lifts the opt-out of everything of address, the person returning by the link at
// at, and records the return as email.resubscribed for the Contact the link was issued to (one gone
// by now has nobody to name), ordered with the opt-out by when each occurred (ADR 0154). Nothing to
// lift records nothing, so a repeated click is a no-op.
func (r emailReturn) liftEverything(ctx context.Context, s *scoped.Scoped, contactID int64, at time.Time) error {
	lifted, err := r.module.unsubs.LiftEmail(ctx, s, unsubscribes.LiftEmailInput{Address: r.address.String(), At: consentorder.At(at)}, r.proof)
	if err != nil || !lifted {
		return err
	}
	holder, err := r.module.locks.Referenced(ctx, s, contactID)
	if err != nil {
		return fmt.Errorf("lock the returning contact: %w", err)
	}
	return r.module.unsubs.PublishEmailReturn(ctx, s, unsubscribes.EmailReturn{
		ContactID: holder, Email: r.address.String(), Source: sendingsource.Everything(), Via: r.via, ObservedAt: at, Captured: r.proof.Captured(),
	})
}
