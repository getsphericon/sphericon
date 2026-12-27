package sendingevents

import "github.com/getsphericon/sphericon/internal/infra/events"

// What a Contact's Erasure does with the Event row of each type of the context (events.ErasurePolicy):
// the opt-outs, the refusals and the delivery facts are kept as anonymous rows, which the figures
// count; every other Event is deleted.

func (*SmsReceived) OnErasure() events.Erasure      { return events.ErasureDeleted }
func (*WhatsAppReceived) OnErasure() events.Erasure { return events.ErasureDeleted }
func (*WhatsAppRead) OnErasure() events.Erasure     { return events.ErasureKept }
func (*EmailEngagement) OnErasure() events.Erasure  { return events.ErasureKept }
func (*MessageDelivery) OnErasure() events.Erasure  { return events.ErasureKept }
