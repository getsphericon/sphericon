package connections

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// A read of a period of ad spend is a Sync run of the kind syncrun.AdSpend (ADR 0427). It lasts from the first
// page of the period to its last, or until a page fails, and the failed run covers every retry, as a load of a
// Warehouse feed does. Its processed count is the rows the platform gave.

// spendTarget is the one stream of a Connection's ad spend.
func spendTarget(connectionID int64) ImportTarget {
	return ImportTarget{ConnectionID: connectionID, StreamID: string(syncrun.AdSpend)}
}

// RecordSpendCall records a page in the run of the Connection's read of ad spend, as RecordFeedCall does.
func (m *Module) RecordSpendCall(ctx context.Context, s *scoped.Scoped, connectionID int64, call FeedCall) error {
	return m.recordCall(ctx, s, spendTarget(connectionID), syncrun.AdSpend, call)
}

// StopSpendRun ends the read under way short of its end, in the transaction of s that turns the reading off.
func (m *Module) StopSpendRun(ctx context.Context, s *scoped.Scoped, connectionID int64) error {
	return stopRun(ctx, s, spendTarget(connectionID), syncrun.AdSpend, m.now())
}

// ListSpendRunsInput is what ListSpendRuns reads.
type ListSpendRunsInput struct {
	// Waits says that the read under way waits for a Member.
	Waits bool
	Page  pagination.Params
}

// ListSpendRuns reads a page of the reads of the Connection's ad spend, newest first, for whoever the surface
// admitted.
func (m *Module) ListSpendRuns(ctx context.Context, s *scoped.Scoped, connectionID int64, in ListSpendRunsInput) (pagination.Page[SyncRun], error) {
	return m.listRuns(ctx, s, spendTarget(connectionID), syncrun.AdSpend, in.Waits, in.Page)
}
