// Package confirmationsunchecked holds the Confirmation part of a Contact's Erasure that the
// foreign keys cannot do. It is a step of a Contact's Erasure (ADR 0021), which harms a live
// Contact when it runs alone: the use case internal/usecase/contacterasure runs each owner's step
// in its order, in the one transaction of the Erasure, and builds its Module; only a use case may
// import this one (ADR 0110). The confirmations module does not import it.
package confirmationsunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Module is the Confirmation step of a Contact's Erasure.
type Module struct{}

// New builds the Confirmation step of a Contact's Erasure.
func New() *Module { return &Module{} }

// EraseNumber is the Confirmation part of a Contact's Erasure (ADR 0021) that the foreign keys
// cannot do, run inside the Erasure's transaction (s comes from it): the sms and whatsapp
// Confirmations of the Contact's phone name no Contact when it was recorded before any Contact had the number (by the
// API or a START), so it does not go with the Contact row, whose own Confirmations cascade.
// Losing it fails safe (re-confirmation). phone is "" for a Contact with no phone.
func (m *Module) EraseNumber(ctx context.Context, s *scoped.Scoped, phone string) error {
	if phone == "" {
		return nil
	}
	_, err := s.Confirmation().Delete().
		Where(confirmation.ChannelIn(channels.PhoneKeyed()...), confirmation.DestinationEQ(phone)).
		Exec(ctx)
	return err
}
