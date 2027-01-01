package warehousefeeds

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// Due lists, across Workspaces, the jobs of the tables whose load is due and no job holds. A suspended
// Workspace keeps its feed: it sends no message. What the app gained since a feed was turned on is due at once.
func (m *Module) Due(ctx context.Context) ([]LoadArgs, error) {
	if err := m.takeUp(ctx); err != nil {
		return nil, err
	}
	var out []LoadArgs
	err := m.bus.WithinUnscopedTx(ctx, func(u *scoped.Unscoped) error {
		rows, err := u.WarehouseFeedTable.Query().
			Where(m.due(), loadable()).
			Order(ent.Asc(warehousefeedtable.FieldNextLoadAt, warehousefeedtable.FieldID)).
			Select(warehousefeedtable.FieldID, warehousefeedtable.FieldWorkspaceID).
			All(ctx)
		if err != nil || len(rows) == 0 {
			return err
		}
		out, err = m.jobsAfterRunning(ctx, u, lo.Map(rows, func(row *ent.WarehouseFeedTable, _ int) LoadArgs {
			return LoadArgs{WorkspaceID: row.WorkspaceID, TableID: row.ID}
		}))
		return err
	})
	return out, err
}

// takeUp gives the feeds that were turned on before this release what it added: a table they lack, and a load anew of
// one that lacks columns. A paused feed gets them too, and loads them once it is resumed. One that is turned off gets
// them when it is turned on again. A feed that fails here stops none of the others.
func (m *Module) takeUp(ctx context.Context) error {
	behind := warehousefeed.And(
		warehousefeed.FeedStateNEQ(warehousefeedstate.FeedOff),
		warehousefeed.HasConnectionWith(connection.DiscardedAtIsNil(), connection.HasWorkspaceWith(workspaces.Live())),
		warehousefeed.Or(append(
			lo.Map(tablesOfAFeed(), func(name warehousefeedstate.Table, _ int) predicate.WarehouseFeed {
				return warehousefeed.Not(warehousefeed.HasTablesWith(warehousefeedtable.TableNameEQ(name)))
			}),
			warehousefeed.HasTablesWith(lacksColumns()),
		)...),
	)
	var feeds []*ent.WarehouseFeed
	scopes := map[int64]*scoped.Scoped{}
	err := m.bus.WithinUnscopedTx(ctx, func(u *scoped.Unscoped) error {
		var err error
		feeds, err = u.WarehouseFeed.Query().Where(behind).Order(ent.Asc(warehousefeed.FieldID)).All(ctx)
		for _, feed := range feeds {
			scopes[feed.WorkspaceID] = u.Scoped(feed.WorkspaceID)
		}
		return err
	})
	if err != nil || len(feeds) == 0 {
		return err
	}
	from, err := m.beginning(ctx)
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		// A Member may turn the feed off and on meanwhile, which gives it all of this too.
		err := m.takeUpFeed(ctx, scopes[feed.WorkspaceID], warehousefeed.And(warehousefeed.ID(feed.ID), behind), from)
		if ctx.Err() != nil {
			return err
		}
		if err != nil {
			slog.ErrorContext(ctx, "warehouse feed: take up what the release added", "workspace_id", feed.WorkspaceID, "feed_id", feed.ID, "error", err)
		}
	}
	return nil
}

func (m *Module) takeUpFeed(ctx context.Context, s *scoped.Scoped, which predicate.WarehouseFeed, from beginning) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *scoped.WorkspaceLocked) error {
		ts := lock.Scope()
		feed, err := ts.WarehouseFeed().Query().Where(which).WithTables().Only(ctx)
		if err != nil {
			return ent.MaskNotFound(err)
		}
		has := lo.Map(feed.Edges.Tables, func(table *ent.WarehouseFeedTable, _ int) warehousefeedstate.Table { return table.TableName })
		for _, name := range lo.Without(tablesOfAFeed(), has...) {
			if _, err := m.addTable(ctx, ts, feed.ID, name, from); err != nil {
				return err
			}
		}
		lacking, err := ts.WarehouseFeedTable().Query().Where(warehousefeedtable.FeedID(feed.ID), lacksColumns()).
			Order(ent.Asc(warehousefeedtable.FieldID)).ForUpdate().All(ctx)
		if err != nil {
			return err
		}
		for _, table := range lacking {
			if err := m.startTableOver(ctx, ts, feed.ConnectionID, table, warehousefeedstate.ColumnsGained); err != nil {
				return err
			}
		}
		return nil
	})
}

// lacksColumns is a table with rows that were sent without columns it has now (definition.columnsGained), until a load
// anew is asked for. One that a failure stopped waits for a new authorization.
func lacksColumns() predicate.WarehouseFeedTable {
	return warehousefeedtable.And(
		warehousefeedtable.StoppedAtIsNil(),
		warehousefeedtable.Or(lo.Map(tablesOfAFeed(), func(name warehousefeedstate.Table, _ int) predicate.WarehouseFeedTable {
			return warehousefeedtable.And(warehousefeedtable.TableNameEQ(name), warehousefeedtable.ColumnsGainedLT(definitionOf(name).columnsGained))
		})...),
	)
}

// enqueue has the loads of the tables made now, those among them that are due.
func (m *Module) enqueue(ctx context.Context, s *scoped.Scoped, tableIDs ...int64) error {
	jobs, err := m.jobsAfterRunning(ctx, s, lo.Map(tableIDs, func(id int64, _ int) LoadArgs {
		return LoadArgs{WorkspaceID: s.WorkspaceID(), TableID: id}
	}))
	if err != nil {
		return err
	}
	for _, args := range jobs {
		if err := m.bus.EnqueueNowIn(ctx, s, args, nil); err != nil {
			return err
		}
	}
	return nil
}

// maxRunning is the most jobs under way that are read, the newest: each process runs a few.
const maxRunning = 1000

// jobsAfterRunning has each job of a table that has one under way follow that one. A process that was killed
// leaves its jobs running until river gives them up, an hour later, and river lets no unique job stand beside a
// running one of the same args. So the job that follows names the one that runs, and there is one of it however
// often it is queued. It does no harm beside a job that lives: the lease of the table, and not its job, keeps
// a second call off (claim), and the job that finds the table held ends.
func (m *Module) jobsAfterRunning(ctx context.Context, in events.InTx, jobs []LoadArgs) ([]LoadArgs, error) {
	rows, err := m.bus.JobsIn(ctx, in, river.NewJobListParams().
		Queues(jobkind.QueueWarehouseFeeds).Kinds(LoadArgs{}.Kind()).States(rivertype.JobStateRunning).
		OrderBy(river.JobListOrderByID, river.SortOrderDesc).First(maxRunning))
	if err != nil {
		return nil, fmt.Errorf("warehousefeeds: the jobs under way: %w", err)
	}
	newest := map[int64]int64{}
	for _, row := range rows {
		var running LoadArgs
		if err := json.Unmarshal(row.EncodedArgs, &running); err != nil {
			return nil, fmt.Errorf("warehousefeeds: job %d: %w", row.ID, err)
		}
		newest[running.TableID] = max(newest[running.TableID], row.ID)
	}
	return lo.Map(jobs, func(job LoadArgs, _ int) LoadArgs {
		job.After = newest[job.TableID]
		return job
	}), nil
}

// due is a wanted table that no job holds.
func (m *Module) due() predicate.WarehouseFeedTable {
	now := m.now()
	return warehousefeedtable.And(
		wanted(now),
		warehousefeedtable.Or(warehousefeedtable.LeaseEndsAtIsNil(), warehousefeedtable.LeaseEndsAtLTE(now)),
	)
}

// wanted is a table with a load to make or to end, that of the interval or one a Member asked for, which no
// failure stopped.
func wanted(now time.Time) predicate.WarehouseFeedTable {
	return warehousefeedtable.And(
		warehousefeedtable.StoppedAtIsNil(),
		warehousefeedtable.Or(warehousefeedtable.NextLoadAtLTE(now), warehousefeedtable.ExtraLoadAtLTE(now)),
	)
}

// loading is a table with a load under way, about to start, or put off for a while: one that waits for its turn, or
// that a Member asked for of a server that asked to be left alone. One that failed is told of as failing.
func loading(now time.Time) predicate.WarehouseFeedTable {
	return warehousefeedtable.And(
		warehousefeedtable.StoppedAtIsNil(),
		warehousefeedtable.Or(
			wanted(now),
			warehousefeedtable.ExtraLoadAtNotNil(),
			warehousefeedtable.And(warehousefeedtable.FailingSinceIsNil(), warehousefeedtable.Or(
				warehousefeedtable.LoadStateEQ(warehousefeedstate.LoadFirst), warehousefeedtable.ReloadNEQ(""),
			)),
		),
	)
}

// tablesAtOnce is how many tables of a feed are loaded at once: the calls that a process makes at once to one
// account (maxCallsPerAccount of internal/infra/providerexecutor).
const tablesAtOnce = 2

// callNext has the tables of the feed that wait for their turn called, now that the call of row has ended, those
// that waited longest first. It is as many as are loaded at once, since two calls may end together and name the same
// ones; one that finds no place goes on waiting.
func (m *Module) callNext(ctx context.Context, s *scoped.Scoped, row *ent.WarehouseFeedTable) error {
	ids, err := s.WarehouseFeedTable().Query().
		Where(warehousefeedtable.FeedID(row.FeedID), warehousefeedtable.IDNEQ(row.ID), m.due(), loadable()).
		Order(ent.Asc(warehousefeedtable.FieldNextLoadAt, warehousefeedtable.FieldID)).Limit(tablesAtOnce).IDs(ctx)
	if err != nil || len(ids) == 0 {
		return err
	}
	return m.enqueue(ctx, s, ids...)
}

// loadable is a table of this release (ours) in a running feed, in a live Workspace, whose Connection takes calls.
func loadable() predicate.WarehouseFeedTable {
	return warehousefeedtable.And(ours(), warehousefeedtable.HasFeedWith(
		warehousefeed.FeedStateEQ(warehousefeedstate.FeedRunning), warehousefeed.HasConnectionWith(
			connections.TakesCalls(), connection.HasWorkspaceWith(workspaces.Live()),
		),
	))
}

// ours is a table that this release loads. The one after it may have added another, or have loaded this one with
// columns that it added, and runs beside this one while an Instance is upgraded, or before it when an upgrade is
// undone (ADR 0368). Such a table is left as it is: the rows of this release would lack what the other sent.
func ours() predicate.WarehouseFeedTable {
	return warehousefeedtable.Or(lo.Map(tablesOfAFeed(), func(name warehousefeedstate.Table, _ int) predicate.WarehouseFeedTable {
		return warehousefeedtable.And(warehousefeedtable.TableNameEQ(name), warehousefeedtable.ColumnsGainedLTE(definitionOf(name).columnsGained))
	})...)
}

// ofALaterRelease says of a known table that it is not one of ours.
func ofALaterRelease(table *ent.WarehouseFeedTable) bool {
	return table.ColumnsGained > definitionOf(table.TableName).columnsGained
}

// known is a table that this release has a name for, and shows, one of ours or not.
func known() predicate.WarehouseFeedTable {
	return warehousefeedtable.TableNameIn(tablesOfAFeed()...)
}
