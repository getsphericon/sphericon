// Package analyticsstore is what the core keeps for the Analytics store (ADR 0347): the removals an
// Erasure of a Contact and a Workspace's final erasure leave for the store's copy, the pruning of
// those removals, and the safe horizon below which every row the store loads is settled. The
// Events, Orders and Order movements it loads carry written_xid (ent/schema.WrittenXIDMixin).
//
// Core code: the store itself is Enterprise and reads these tables over its own connection.
package analyticsstore

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// Retention is how long a removal is kept: the loader of a store file older than the oldest removal
// kept rebuilds the file (ADR 0347).
const Retention = 30 * 24 * time.Hour

// Module records the removals and prunes them.
type Module struct {
	bus *events.Bus
	// now is the Instance clock: the age of the removals pruned.
	now func() time.Time
}

// New builds the module over the bus whose transaction a removal is recorded in and the Instance
// clock.
func New(bus *events.Bus, now func() time.Time) *Module {
	return &Module{bus: bus, now: now}
}

// RecordContact records that the Contact contactID of the Workspace of s was erased, in the
// transaction s is bound to, so the removal commits with the Erasure or not at all.
func (m *Module) RecordContact(ctx context.Context, s *ent.Scoped, contactID int64) error {
	unscoped, err := m.bus.UnscopedIn(s)
	if err != nil {
		return err
	}
	// The Contact is gone with its row, so neither id is a key.
	return unscoped.AnalyticsRemoval.Create().SetWorkspaceID(s.WorkspaceID()).SetContactID(contactID).Exec(ctx)
}

// RecordWorkspace records that the Workspace of s was erased with everything it owned, in the
// transaction s is bound to: no Contact is named.
func (m *Module) RecordWorkspace(ctx context.Context, s *ent.Scoped) error {
	unscoped, err := m.bus.UnscopedIn(s)
	if err != nil {
		return err
	}
	return unscoped.AnalyticsRemoval.Create().SetWorkspaceID(s.WorkspaceID()).Exec(ctx)
}

// Prune deletes the removals recorded more than Retention before the Instance clock's now, in
// batches of batchSize, and returns how many it removed. It spans every Workspace, so it takes the
// access across them.
func (m *Module) Prune(ctx context.Context, client *ent.Unscoped, batchSize int) (int64, error) {
	cutoff := m.now().Add(-Retention)
	batch := db.Batch(batchSize, analyticsremoval.CreatedAtLT(cutoff))
	total, err := drain.Batches(batchSize, func() (int, error) {
		n, err := client.AnalyticsRemoval.Delete().Where(batch).Exec(ctx)
		if err != nil {
			return 0, fmt.Errorf("analyticsstore: delete old removals: %w", err)
		}
		return n, nil
	})
	return int64(total), err
}

// Horizon is the safe horizon: the oldest transaction still running in this database (ADR 0251). A
// row of Events, Orders, Order movements or removals written by a transaction below it is settled.
func (m *Module) Horizon(ctx context.Context, client *ent.Unscoped) (uint64, error) {
	return postgres.SafeHorizon(ctx, client)
}
