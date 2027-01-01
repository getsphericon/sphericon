package warehousefeeds

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	"github.com/getsphericon/sphericon/internal/domain/insights/stateless/feedretry"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// fail records why the load failed, and when it is tried again from where the last answered call left off: after
// a pause that grows (feedretry), or not before someone acts. A call nobody answered keeps its lease, and no
// try comes before that ends. A failure under an authorization that was replaced meanwhile, or of a Connection
// that takes no calls any more, says nothing of the next try, so it is forgotten. again says that the next try
// is due at once.
func (m *Module) fail(ctx context.Context, s *scoped.Scoped, c *claim, code syncrun.ErrorCode) (again bool, err error) {
	err = m.settle(ctx, s, c, func(ts *scoped.Scoped, row *ent.WarehouseFeedTable) error {
		stands, err := m.connections.StillCalled(ctx, ts, row.Edges.Feed.ConnectionID, c.authorization)
		if err != nil {
			return err
		}
		if !stands {
			if c.handed {
				return nil
			}
			return m.release(ctx, ts, c, 0)
		}
		call := connections.FeedCall{StartedAt: c.startedAt, Failure: code}
		if err := m.connections.RecordFeedCall(ctx, ts, c.table(), call); err != nil {
			return err
		}
		// A load asked for while the call ran is still to be made. One of a table that stops is not.
		asked := c.askedSince(row) && !feedretry.Stops(code)
		again = asked && !c.handed
		return m.keepFailure(ctx, ts, c, row, code, asked)
	})
	return again && err == nil, err
}

// keepFailure ends the load, one a Member asked for before the call too: the next try is the one after the pause,
// or the load of the interval when that comes sooner. asked says that the Member's is yet to come.
func (m *Module) keepFailure(ctx context.Context, s *scoped.Scoped, c *claim, row *ent.WarehouseFeedTable, code syncrun.ErrorCode, asked bool) error {
	failure := feedretry.Failure{
		At: m.now(), InARow: row.Failures + 1,
		Interval: row.Edges.Feed.LoadInterval.Duration(), Scheduled: row.NextLoadAt,
	}
	update := claimed(s, c).SetErrorCode(code).SetFailures(failure.InARow)
	if !asked {
		update.ClearExtraLoadAt()
	}
	if row.FailingSince == nil {
		update.SetFailingSince(failure.At)
	}
	if c.handed {
		failure.RunsUntil = c.leaseEndsAt
	} else {
		update.ClearLeaseEndsAt().ClearOperation()
	}
	if err := update.SetNextLoadAt(feedretry.Next(failure)).Exec(ctx); err != nil {
		return err
	}
	if !feedretry.Stops(code) {
		return nil
	}
	return m.moveStop(ctx, s, row, triggerStop)
}

// GoOn makes every failing table of the feed of the Connection due now, one that stopped included, and forgets
// how often it failed: someone acted on what failed. A table whose last call may still write waits for its end.
func (m *Module) GoOn(ctx context.Context, s *scoped.Scoped, connectionID int64) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		rows, err := ts.WarehouseFeedTable().Query().
			Where(warehousefeedtable.FailingSinceNotNil(), warehousefeedtable.HasFeedWith(warehousefeed.ConnectionID(connectionID))).
			Order(ent.Asc(warehousefeedtable.FieldID)).ForUpdate().All(ctx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if err := m.goOn(ctx, ts, row); err != nil {
				return err
			}
		}
		return nil
	})
}

func (m *Module) goOn(ctx context.Context, s *scoped.Scoped, row *ent.WarehouseFeedTable) error {
	next := m.now()
	if row.LeaseEndsAt != nil && row.LeaseEndsAt.After(next) {
		next = *row.LeaseEndsAt
	}
	err := s.WarehouseFeedTable().UpdateOneID(row.ID).
		SetNextLoadAt(next).SetFailures(0).ClearFailingSince().ClearErrorCode().Exec(ctx)
	if err != nil {
		return err
	}
	if err := m.moveStop(ctx, s, row, triggerGoOn); err != nil {
		return err
	}
	return m.enqueue(ctx, s, row.ID)
}

// Whether a table is loaded at all is kept as stopped_at: a machine that is a moment (ADR 0109).

type standing string

const (
	standingLoaded  standing = "loaded"
	standingStopped standing = "stopped"
)

const (
	// triggerStop is a failure that no other try mends.
	triggerStop trigger = "stop"
	// triggerGoOn is someone having acted on it.
	triggerGoOn trigger = "goOn"
)

func standingOf(stoppedAt *time.Time) standing {
	if stoppedAt != nil {
		return standingStopped
	}
	return standingLoaded
}

// moveStop moves whether a table is loaded: going on changes nothing of one that did not stop.
func (m *Module) moveStop(ctx context.Context, s *scoped.Scoped, row *ent.WarehouseFeedTable, on trigger) error {
	storage := lifecycle.Storage[standing]{
		Write: func(ctx context.Context, _, to standing) (bool, error) {
			update := s.WarehouseFeedTable().Update().Where(warehousefeedtable.ID(row.ID))
			if to == standingStopped {
				update.Where(warehousefeedtable.StoppedAtIsNil()).SetStoppedAt(m.now())
			} else {
				update.Where(warehousefeedtable.StoppedAtNotNil()).ClearStoppedAt()
			}
			n, err := update.Save(ctx)
			return n == 1, err
		},
	}
	machine, _ := lifecycle.Loaded(standingOf(row.StoppedAt), storage.Write)
	machine.Configure(standingLoaded).Permit(triggerStop, standingStopped).Ignore(triggerGoOn)
	machine.Configure(standingStopped).Permit(triggerGoOn, standingLoaded)
	return machine.FireCtx(ctx, on)
}

// ListRuns reads a page of the loads of a table of the Connection's feed, newest first.
func (m *Module) ListRuns(ctx context.Context, s *scoped.Scoped, of connections.FeedTable, p pagination.Params) (pagination.Page[connections.SyncRun], error) {
	runs, err := m.connections.ListFeedRuns(ctx, s, of, p)
	if err != nil {
		return pagination.Page[connections.SyncRun]{}, err
	}
	paused, err := s.WarehouseFeed().Query().
		Where(warehousefeed.ConnectionID(of.ConnectionID), warehousefeed.FeedStateEQ(warehousefeedstate.FeedPaused)).Exist(ctx)
	if err != nil {
		return pagination.Page[connections.SyncRun]{}, err
	}
	return runs.Map(func(run connections.SyncRun) connections.SyncRun {
		if paused && run.RunState == syncrun.Running {
			run.RunState = syncrun.Paused
		}
		if run.Error != nil {
			run.Error.Action = feedretry.Action(run.Error.Code)
		}
		return run
	}), nil
}

// Failing is a feed that stopped, or that failed for longer than its tries take to outlast a short outage.
type Failing struct {
	ConnectionID int64
	// Name is the Connection's.
	Name string
	// Since is when the first of its tables that fail now failed.
	Since time.Time
}

// ListFailing lists the feeds the Workspace has to be told of, one item for each. One whose Connection takes no
// calls is not among them: a pause is somebody's wish, and unusable settings are told of on their own.
func (m *Module) ListFailing(ctx context.Context, s *scoped.Scoped) ([]Failing, error) {
	rows, err := s.WarehouseFeedTable().Query().
		Where(loadable(), warehousefeedtable.Or(
			warehousefeedtable.StoppedAtNotNil(),
			warehousefeedtable.FailingSinceLTE(m.now().Add(-feedretry.NoticeAfter)),
		)).
		WithFeed(func(q *ent.WarehouseFeedQuery) { q.WithConnection() }).
		Order(ent.Asc(warehousefeedtable.FieldFailingSince, warehousefeedtable.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	byConnection := func(row *ent.WarehouseFeedTable) int64 { return row.Edges.Feed.ConnectionID }
	return lo.Map(lo.UniqBy(rows, byConnection), func(row *ent.WarehouseFeedTable, _ int) Failing {
		return Failing{
			ConnectionID: row.Edges.Feed.ConnectionID, Name: row.Edges.Feed.Edges.Connection.Name,
			Since: lo.FromPtr(row.FailingSince),
		}
	}), nil
}
