// Package messageobservation records what the provider reported of an Outbound message and, when it
// is a hard bounce of a Broadcast's message, asks whether the Broadcast bounces too much (ADR 0269).
package messageobservation

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

// UseCase records message observations over the Outbound messages and the Broadcasts.
type UseCase struct {
	messages   *outboundmessages.Messages
	broadcasts *broadcasts.Module
}

// New builds the use case.
func New(held *broadcasts.Module) *UseCase {
	return &UseCase{messages: outboundmessages.NewMessages(), broadcasts: held}
}

// Record keeps the observation on its message (outboundmessages.Messages.RecordObservation), then, for
// a hard bounce, lets the Broadcast the message belongs to judge its bounces
// (broadcasts.Module.HoldOnBounces): a hold is decided over the stamps, so the stamp comes first.
func (u *UseCase) Record(ctx context.Context, s *scoped.Scoped, o outboundmessages.Observation) error {
	if err := u.messages.RecordObservation(ctx, s, o); err != nil {
		return err
	}
	if o.HardBounce() {
		return u.broadcasts.HoldOnBounces(ctx, s, o.MessageID)
	}
	return nil
}
