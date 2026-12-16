// Package messageobservation records what the provider reported of an Outbound message and, when it
// is a hard bounce of a Broadcast's message, asks whether the Broadcast bounces too much (ADR 0269).
package messageobservation

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

// UseCase records message observations over the Outbound send and Broadcasts modules.
type UseCase struct {
	out        *outboundmessages.Module
	broadcasts *broadcasts.Module
}

// New builds the use case.
func New(out *outboundmessages.Module, held *broadcasts.Module) *UseCase {
	return &UseCase{out: out, broadcasts: held}
}

// Record keeps the observation on its message (outboundmessages.Module.RecordObservation), then, for
// a hard bounce, lets the Broadcast the message belongs to judge its bounces
// (broadcasts.Module.HoldOnBounces): a hold is decided over the stamps, so the stamp comes first.
func (u *UseCase) Record(ctx context.Context, s *ent.Scoped, o outboundmessages.Observation) error {
	if err := u.out.RecordObservation(ctx, s, o); err != nil {
		return err
	}
	if o.HardBounce() {
		return u.broadcasts.HoldOnBounces(ctx, s, o.MessageID)
	}
	return nil
}
