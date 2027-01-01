// Package businesseventdeliveries owns the verified deliveries of Business events a Connection keeps
// (BusinessEventDelivery, ADR 0324): their processing states, their history, what a Member does with one (Retry, Discard,
// acknowledging a Conflict), their pruning and what an Erasure takes from one that has not settled (ADR 0337). It
// is below the Connections, which queue and count the deliveries a paused Connection keeps, and below the intake
// (businesseventintake), which verifies a delivery and records its operations and writes the row through this module.
package businesseventdeliveries

import (
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// Module holds the kept deliveries of Business events.
type Module struct {
	client *scoped.Unscoped
	bus    *events.Bus
	now    func() time.Time
	cipher *secrets.Cipher
}

// New builds the module over the access across Workspaces its pruning needs.
func New(client *scoped.Unscoped, bus *events.Bus, now func() time.Time, cipher *secrets.Cipher) *Module {
	return &Module{client: client, bus: bus, now: now, cipher: cipher}
}
