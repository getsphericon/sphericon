// Package analyticsstore is what the core keeps for the Analytics store (ADR 0347): the removals an
// Erasure of a Contact and a Workspace's final erasure leave for the store's copy, and the pruning of
// those removals. The Events, Orders and Order movements it loads carry written_xid
// (ent/schema.WrittenXIDMixin), and a hard delete of one records its removal in the delete's
// transaction (Hook). The stamp and the log of removals are a Warehouse feed's too (ADR 0417), which
// also follows the Contacts.
//
// Core code: the store itself is an Edition's and reads these tables over its own connection.
package analyticsstore

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
)

// Retention is how long a removal is kept: the loader of a store file older than the oldest removal
// kept rebuilds the file (ADR 0347).
const Retention = 30 * 24 * time.Hour

// Module records the removals.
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

type erasingKey struct{}

// ForWorkspaceErasure is ctx for the deletes of a Workspace's final erasure: they record no removal
// of the rows they delete (Hook), as the one removal of the Workspace (RecordWorkspace) drops the
// store's whole file of it.
func (m *Module) ForWorkspaceErasure(ctx context.Context) context.Context {
	return context.WithValue(ctx, erasingKey{}, true)
}

// erasingWorkspace is whether ctx is ForWorkspaceErasure's.
func erasingWorkspace(ctx context.Context) bool {
	erasing, _ := ctx.Value(erasingKey{}).(bool)
	return erasing
}

// RecordContact records that the Contact contactID of the Workspace of s was erased, in the
// transaction s is bound to, so the removal commits with the Erasure or not at all.
func (m *Module) RecordContact(ctx context.Context, s *scoped.Scoped, contactID int64) error {
	return m.recordContact(ctx, s, analyticsremovalkind.Contact, contactID)
}

// RecordMergedContact records that the Contact contactID was merged into another, as RecordContact records an
// Erasure: what it had stays, and is the other's.
func (m *Module) RecordMergedContact(ctx context.Context, s *scoped.Scoped, contactID int64) error {
	return m.recordContact(ctx, s, analyticsremovalkind.ContactMerged, contactID)
}

func (m *Module) recordContact(ctx context.Context, s *scoped.Scoped, kind analyticsremovalkind.Kind, contactID int64) error {
	unscoped, err := m.bus.UnscopedIn(s)
	if err != nil {
		return err
	}
	// The Contact is gone with its row, so neither id is a key.
	return unscoped.AnalyticsRemoval.Create().SetWorkspaceID(s.WorkspaceID()).
		SetKind(kind).SetSubjectID(contactID).Exec(ctx)
}

// RecordWorkspace records that the Workspace of s was erased with everything it owned, in the
// transaction s is bound to: no Contact is named.
func (m *Module) RecordWorkspace(ctx context.Context, s *scoped.Scoped) error {
	unscoped, err := m.bus.UnscopedIn(s)
	if err != nil {
		return err
	}
	return unscoped.AnalyticsRemoval.Create().SetWorkspaceID(s.WorkspaceID()).SetKind(analyticsremovalkind.Workspace).Exec(ctx)
}

// Pruner deletes the removals past their retention. It is instance-wide, so it holds the access
// across Workspaces.
type Pruner struct {
	unscoped *scoped.Unscoped
	// now is the Instance clock: the age of the removals pruned.
	now func() time.Time
}

// NewPruner builds the pruner over the access across Workspaces and the Instance clock.
func NewPruner(unscoped *scoped.Unscoped, now func() time.Time) *Pruner {
	return &Pruner{unscoped: unscoped, now: now}
}

// Prune deletes the removals recorded more than Retention before the Instance clock's now, in
// batches of batchSize, and returns how many it removed. It spans every Workspace.
func (m *Pruner) Prune(ctx context.Context, batchSize int) (int64, error) {
	cutoff := m.now().Add(-Retention)
	batch := db.Batch(batchSize, analyticsremoval.CreatedAtLT(cutoff))
	total, err := drain.Batches(batchSize, func() (int, error) {
		n, err := m.unscoped.AnalyticsRemoval.Delete().Where(batch).Exec(ctx)
		if err != nil {
			return 0, fmt.Errorf("analyticsstore: delete old removals: %w", err)
		}
		return n, nil
	})
	return int64(total), err
}
