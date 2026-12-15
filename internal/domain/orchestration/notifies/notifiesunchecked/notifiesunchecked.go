// Package notifiesunchecked holds the cancellation of the Notices of Notifies that name a Contact.
// It is a step of a Contact's Erasure (ADR 0021), which harms a live Contact when it runs alone: the
// use case internal/usecase/contacterasure runs each owner's step in its order, in the one
// transaction of the Erasure; only a use case may import this one (ADR 0110). The Notify rows go
// with the Contact row (ON DELETE CASCADE); a queued consumer of the Notify event is purged with
// every event job that names the Contact.
package notifiesunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// Module is the Notify's unchecked operations.
type Module struct {
	bus *events.Bus
}

// New builds the unchecked operations over the bus whose Erasure transaction purges the queued
// jobs.
func New(bus *events.Bus) *Module {
	return &Module{bus: bus}
}

// CancelPending deletes every Notice of a Notify about the Contact that is not sent yet: each job
// holds the Contact's values rendered. A Notice already sent is the Member's mail. It runs inside
// the Erasure's transaction, which s is bound to (events.Bus.WithinScopedPurgeTx).
func (m *Module) CancelPending(ctx context.Context, s *ent.Scoped, contactID int64) error {
	return m.bus.PurgeJobsIn(ctx, s, jobkind.SendNotifyNotice, []int64{contactID})
}
