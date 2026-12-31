package contactevents

import "github.com/getsphericon/sphericon/internal/infra/events"

// What a Contact's Erasure does with the Event row of each type of the context (events.ErasurePolicy):
// the opt-outs, the refusals and the delivery facts are kept as anonymous rows, which the figures
// count; every other Event is deleted.

func (*ContactCreated) OnErasure() events.Erasure            { return events.ErasureKept }
func (*ContactErased) OnErasure() events.Erasure             { return events.ErasureDeleted }
func (*EmailConfirmed) OnErasure() events.Erasure            { return events.ErasureDeleted }
func (*EmailVerified) OnErasure() events.Erasure             { return events.ErasureDeleted }
func (*SmsConfirmed) OnErasure() events.Erasure              { return events.ErasureDeleted }
func (*EngagementTrackingGranted) OnErasure() events.Erasure { return events.ErasureDeleted }
func (*EngagementTrackingDenied) OnErasure() events.Erasure  { return events.ErasureKept }
func (*ContactTagChange) OnErasure() events.Erasure          { return events.ErasureDeleted }
func (*ContactFieldChanged) OnErasure() events.Erasure       { return events.ErasureDeleted }
func (*BindingChange) OnErasure() events.Erasure             { return events.ErasureKept }
func (*TelegramUnbound) OnErasure() events.Erasure           { return events.ErasureKept }
func (*TelegramReceived) OnErasure() events.Erasure          { return events.ErasureDeleted }
func (*TelegramUnsubscribed) OnErasure() events.Erasure      { return events.ErasureKept }
func (*SmsUnsubscribed) OnErasure() events.Erasure           { return events.ErasureKept }
func (*EmailUnsubscribed) OnErasure() events.Erasure         { return events.ErasureKept }
func (*ConsentSuperseded) OnErasure() events.Erasure         { return events.ErasureKept }
func (*EmailResubscribed) OnErasure() events.Erasure         { return events.ErasureDeleted }
func (*TelegramResubscribed) OnErasure() events.Erasure      { return events.ErasureDeleted }
func (*OptOutsCarried) OnErasure() events.Erasure            { return events.ErasureDeleted }
