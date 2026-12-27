// Package connectioncallback is the use case that receives a callback at a Connection's address
// (ADR 0102). Two kinds of Provider post there: one that sends Business events (ADR 0254), and one
// that sends there what it sends to no sender's own address (ADR 0309).
package connectioncallback

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventintake"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

// UseCase receives callbacks over the Callback interpretation and the intake of Business events.
type UseCase struct {
	senders        *callbackinterpretation.Receiver
	businessEvents *businesseventintake.Module
}

// New builds the use case.
func New(senders *callbackinterpretation.Receiver, businessEvents *businesseventintake.Module) *UseCase {
	return &UseCase{senders: senders, businessEvents: businessEvents}
}

// Receive hands the callback to the Callback interpretation where the Connection's Provider posts
// callbacks of its senders there, and to the intake of Business events at every other address.
func (u *UseCase) Receive(ctx context.Context, in inboundfacts.Callback) (inboundfacts.Answer, error) {
	answer, err := u.senders.ReceiveAccount(ctx, in)
	if errors.Is(err, callbackinterpretation.ErrNotAccountHook) {
		return u.businessEvents.ReceiveDirect(ctx, in)
	}
	return answer, err
}
