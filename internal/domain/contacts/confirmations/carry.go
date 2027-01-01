package confirmations

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
)

// CarryInput is the change of a Contact's email address a Confirmation follows: from the old
// address to the new one, which the Contact holds, at At.
type CarryInput struct {
	From, To  string
	ContactID int64
	At        time.Time
}

// Carry records the Confirmation of the old email address for the new one with provenance carried,
// the weakest (ADR 0274), in the transaction s is bound to. The old address keeps its own. Nothing
// is recorded when the old address has none, when an opt-out of everything stands on the new one
// (call it after the Unsubscribes were carried, so one carried counts) or when a Confirmation as
// strong stands there: a carried one never replaces another (recordIn). A Suppression of the new
// address is not touched. Its email.confirmed Event is history that names the change of
// address, so it starts no Automation and reaches no webhook. It reports whether it recorded one.
func (m *Module) Carry(ctx context.Context, s *scoped.Scoped, in CarryInput) (bool, error) {
	from, err := standingOf(ctx, s, channels.Email, in.From)
	if err != nil {
		if ent.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	// The new address's stamp is held before the opt-out is read, as LiftRecorded holds it before the row
	// it reads: an opt-out of everything that commits at the same time is either before this read, and
	// seen, or waits for it. Every writer of the key takes its stamp before the Contact's key-share lock
	// (Add, recordIn), which the update of the Contact this runs after does not conflict with, and Carry
	// takes no stamp but this one, so no two writers wait for each other. recordIn holds it again
	// below, which is free.
	if _, err := m.stamps.Hold(ctx, s, consentstamps.Everything(channels.Email, in.To)); err != nil {
		return false, err
	}
	left, err := m.unsubs.OptedOutOfEverything(ctx, s, channels.Email, in.To)
	if err != nil || left {
		return false, err
	}
	history := events.WithCause(ctx, events.Backfill())
	wrote, err := m.recordIn(history, s, grant{
		channel: channels.Email, destination: in.To, provenance: provenance.Carried,
		contactID: in.ContactID, via: contactevents.CarriedByAddressChange, at: consentorder.At(in.At),
		captured: from.Captured,
	})
	switch {
	case errors.Is(err, ErrSuperseded):
		// The address's consent state was set after now by its own clock: nothing to carry.
		return false, nil
	case err != nil:
		return false, fmt.Errorf("carry the confirmation: %w", err)
	}
	return wrote, nil
}
