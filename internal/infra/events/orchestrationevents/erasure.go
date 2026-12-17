package orchestrationevents

import "github.com/getsphericon/sphericon/internal/infra/events"

// What a Contact's Erasure does with the Event row of each type of the context (events.ErasurePolicy):
// the opt-outs, the refusals and the delivery facts are kept as anonymous rows, which the figures
// count; every other Event is deleted.

func (*EnrollmentChange) OnErasure() events.Erasure { return events.ErasureDeleted }

// OnErasure deletes the Form submission, which may contain the person’s answers and permission disclosure.
func (*OnsiteFormSubmitted) OnErasure() events.Erasure { return events.ErasureDeleted }
