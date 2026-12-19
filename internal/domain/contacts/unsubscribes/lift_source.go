package unsubscribes

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// LiftSourceInput describes the source and the time of the return.
type LiftSourceInput struct {
	Key Key
	At  consentorder.Occurrence
}

// SupportsSourceReturn reports whether a person can return to one source of the Channel: email and
// Telegram can, and an SMS opt-out is lifted only as a whole (LiftSMS).
func SupportsSourceReturn(channel channels.Channel) bool {
	return channel == channels.Email || channel == channels.Telegram
}

var errSourceReturnUnavailable = validation.InvalidReference("unsubscribe: source return not available", i18n.ErrorsSendingSourceInvalid)

// LiftSource lifts one email or Telegram source opt-out using fresh Destination proof. It joins
// the caller's transaction, which also records the return event when a row is deleted.
func (m *Module) LiftSource(ctx context.Context, s *ent.Scoped, in LiftSourceInput, proof destinationproof.Proof) (bool, error) {
	key := in.Key
	if err := proof.Require(s.WorkspaceID(), key.Channel, key.Destination); err != nil {
		return false, err
	}
	if !SupportsSourceReturn(key.Channel) {
		return false, errSourceReturnUnavailable
	}
	if key.Source == sendingsource.Everything() {
		return false, errSourceReturnUnavailable
	}
	if err := validation.RequireSendingSource(key.Source); err != nil {
		return false, err
	}
	admitted, err := m.stamps.Admit(ctx, s, consentstamps.Observation{
		Key: consentstamps.Key(key), Fact: consentstamps.OptOut, Occurred: in.At,
	})
	if err != nil || !admitted {
		return false, err
	}
	deleted, err := s.Unsubscribe().Delete().Where(
		unsubscribe.ChannelEQ(key.Channel), unsubscribe.DestinationEQ(key.Destination), FromSource(key.Source),
	).Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("lift source opt-out: %w", err)
	}
	return deleted > 0, nil
}
