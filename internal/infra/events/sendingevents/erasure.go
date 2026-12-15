package sendingevents

import "github.com/getsphericon/sphericon/internal/infra/events"

// What a Contact's Erasure does with the Event row of each type of the context (events.ErasurePolicy):
// the opt-outs, the refusals and the delivery facts are kept as anonymous rows, which the figures
// count; every other Event is deleted.

func (*SmsReceived) OnErasure() events.Erasure     { return events.ErasureDeleted }
func (*TelegramSent) OnErasure() events.Erasure    { return events.ErasureKept }
func (*SmsSent) OnErasure() events.Erasure         { return events.ErasureKept }
func (*SmsDelivery) OnErasure() events.Erasure     { return events.ErasureKept }
func (*SmsClicked) OnErasure() events.Erasure      { return events.ErasureKept }
func (*TelegramClicked) OnErasure() events.Erasure { return events.ErasureKept }
func (*EmailEngagement) OnErasure() events.Erasure { return events.ErasureKept }
func (*EmailDelivery) OnErasure() events.Erasure   { return events.ErasureKept }
