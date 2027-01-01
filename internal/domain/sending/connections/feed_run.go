package connections

import (
	"context"
	"errors"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionsyncrun"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// A load of a table of a Warehouse feed is a Sync run of the kind syncrun.WarehouseFeed (ADR 0417), whose
// stream is the table. It lasts from the first call of the load until the table has everything there is, or
// until a call fails. The failed run then covers every retry, until a call succeeds and begins the next, as a
// reconciliation's does. Its processed count is the rows the customer's database took.

// FeedTable names a table of the Warehouse feed of a Connection.
type FeedTable struct {
	ConnectionID int64
	Table        warehousefeedstate.Table
}

func (t FeedTable) target() ImportTarget {
	return ImportTarget{ConnectionID: t.ConnectionID, StreamID: string(t.Table)}
}

// FeedCall is one call of a load, or of a read of ad spend, that was answered or given up.
type FeedCall struct {
	// StartedAt is when the call began, and so the run when the call is its first.
	StartedAt time.Time
	// Rows is how many rows the database took, or the platform gave.
	Rows int64
	// More says the load goes on with another call.
	More bool
	// Failure is why the call failed, empty for one that did not.
	Failure syncrun.ErrorCode
}

// RecordFeedCall records the call in the run of the table's load, in the transaction of s that moves the
// table, and holds the Connection to its end. A deleted Connection keeps no runs.
func (m *Module) RecordFeedCall(ctx context.Context, s *scoped.Scoped, of FeedTable, call FeedCall) error {
	return m.recordCall(ctx, s, of.target(), syncrun.WarehouseFeed, call)
}

func (m *Module) recordCall(ctx context.Context, s *scoped.Scoped, target ImportTarget, kind syncrun.Kind, call FeedCall) error {
	if _, err := lockConnection(ctx, s, target.ConnectionID); err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	}
	run, err := latestRun(ctx, s, target, kind)
	if err != nil {
		return err
	}
	goesOn := run != nil && (run.RunState == syncrun.Running || run.RunState == syncrun.Failed && call.Failure != "")
	if !goesOn {
		if run, err = createRun(ctx, s, target, kind, call.StartedAt); err != nil {
			return err
		}
	}
	to := syncrun.Succeeded
	switch {
	case call.Failure != "":
		to = syncrun.Failed
	case call.More:
		to = syncrun.Running
	}
	return moveRun(ctx, s, run, to, func(u *scoped.ConnectionSyncRunScopedUpdate) {
		u.AddProcessed(call.Rows)
		if to != syncrun.Running {
			u.SetFinishedAt(m.now())
		}
		if call.Failure != "" {
			u.SetErrorCode(call.Failure)
		}
	})
}

// FeedRowsSent is how many rows of the table the customer's database took since the last load of it that came to an
// end: a failed one goes on with the next try.
func (m *Module) FeedRowsSent(ctx context.Context, s *scoped.Scoped, of FeedTable) (int64, error) {
	ended, err := runsOf(s, of.target(), syncrun.WarehouseFeed).
		Where(connectionsyncrun.RunStateIn(syncrun.Succeeded, syncrun.Stopped)).
		Order(ent.Desc(connectionsyncrun.FieldID)).First(ctx)
	since := runsOf(s, of.target(), syncrun.WarehouseFeed)
	switch {
	case err == nil:
		since.Where(connectionsyncrun.IDGT(ended.ID))
	case !ent.IsNotFound(err):
		return 0, err
	}
	runs, err := since.All(ctx)
	return lo.SumBy(runs, func(run *ent.ConnectionSyncRun) int64 { return run.Processed }), err
}

// StopFeedRun ends the table's load that is under way short of its end, in the transaction of s that ends its feed
// or starts the table over.
func (m *Module) StopFeedRun(ctx context.Context, s *scoped.Scoped, of FeedTable) error {
	return stopRun(ctx, s, of.target(), syncrun.WarehouseFeed, m.now())
}

// ListFeedRuns reads a page of the loads of the table, newest first, for whoever the surface admitted.
func (m *Module) ListFeedRuns(ctx context.Context, s *scoped.Scoped, of FeedTable, p pagination.Params) (pagination.Page[SyncRun], error) {
	return m.listRuns(ctx, s, of.target(), syncrun.WarehouseFeed, false, p)
}

// listRuns reads a page of the runs of kind. A running one of a Connection that takes no calls reads as paused, and
// so does one that waits.
func (m *Module) listRuns(ctx context.Context, s *scoped.Scoped, of ImportTarget, kind syncrun.Kind, waits bool, p pagination.Params) (pagination.Page[SyncRun], error) {
	var none pagination.Page[SyncRun]
	row, err := readConnection(ctx, s, of.ConnectionID, bindingFields)
	if err != nil {
		return none, err
	}
	called, err := takesCalls(ctx, s, row.ID)
	if err != nil {
		return none, err
	}
	rows, err := pagination.List(ctx, p, runsOf(s, of, kind).Order(ent.Desc(connectionsyncrun.FieldID)))
	if err != nil {
		return none, err
	}
	return rows.Map(func(run *ent.ConnectionSyncRun) SyncRun { return readRun(run, waits || !called) }), nil
}
