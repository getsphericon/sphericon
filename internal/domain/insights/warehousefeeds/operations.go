package warehousefeeds

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// What a Member does with a feed that is turned on. Each change holds the Workspace lock, as the recording
// of a load's answer does (load.go), so a load under way finds what was changed.

var (
	// ErrStoodStill: the feed stood still for so long that the removals its tables lack are not all known.
	// Loaded again they would keep people erased meanwhile, for good.
	ErrStoodStill = validation.Conflict("warehousefeeds: the removals the tables lack are not kept any more", i18n.ErrorsWarehouseFeedStoodStill)

	errTurnedOff        = validation.Conflict("warehousefeeds: no feed is turned on", i18n.ErrorsWarehouseFeedTurnedOff)
	errPaused           = validation.Conflict("warehousefeeds: the feed is paused", i18n.ErrorsWarehouseFeedPaused)
	errConnectionPaused = validation.Conflict("warehousefeeds: the Connection is paused", i18n.ErrorsWarehouseFeedConnectionPaused)
	errConnectionHeld   = validation.Conflict("warehousefeeds: the Connection takes no calls", i18n.ErrorsWarehouseFeedConnectionHeld)
)

// removalsKnown is how old the position among the removals of a table may be for the feed to start over in
// it. The day less than the log keeps them is for a removal whose transaction was open for long, and for the
// load that reads them.
const removalsKnown = analyticsstore.Retention - 24*time.Hour

// LoadNow makes the load of every table due at once, and leaves that of the interval when it was. One that
// is due or under way already is the load asked for. A table that a failure stopped waits for a new
// authorization (GoOn), and with no other left the call is refused.
func (m *Module) LoadNow(ctx context.Context, s *ent.Scoped, connectionID int64) (Feed, error) {
	return m.change(ctx, s, connectionID, func(ts *ent.Scoped, account *ent.Connection, row *ent.WarehouseFeed) (*change, error) {
		if row.FeedState == warehousefeedstate.FeedPaused {
			return nil, errPaused
		}
		if account.Paused {
			return nil, errConnectionPaused
		}
		loads, err := ts.WarehouseFeedTable().Query().
			Where(warehousefeedtable.FeedID(row.ID), warehousefeedtable.StoppedAtIsNil(), loadable()).Exist(ctx)
		if err != nil {
			return nil, err
		}
		if !loads {
			return nil, errConnectionHeld
		}
		now := m.now()
		err = ts.WarehouseFeedTable().Update().
			Where(
				warehousefeedtable.FeedID(row.ID), warehousefeedtable.StoppedAtIsNil(), warehousefeedtable.NextLoadAtGT(now),
				warehousefeedtable.Or(warehousefeedtable.ExtraLoadAtIsNil(), warehousefeedtable.ExtraLoadAtGT(now)),
			).
			SetExtraLoadAt(now).Exec(ctx)
		if err != nil {
			return nil, err
		}
		return nil, m.enqueueAll(ctx, ts, row)
	})
}

// Pause holds the loads until the feed is resumed. A call under way is carried out, and its table goes on
// from after it. A paused feed is left as it is.
func (m *Module) Pause(ctx context.Context, s *ent.Scoped, connectionID int64) (Feed, error) {
	return m.change(ctx, s, connectionID, func(ts *ent.Scoped, _ *ent.Connection, row *ent.WarehouseFeed) (*change, error) {
		if row.FeedState == warehousefeedstate.FeedPaused {
			return nil, nil //nolint:nilnil // nothing changed
		}
		return stateChange(auditaction.WarehouseFeedPause, row, warehousefeedstate.FeedPaused), moveFeed(ctx, ts, row, triggerPause)
	})
}

// Resume goes on with a paused feed from where each table was. A feed that runs is left as it is.
func (m *Module) Resume(ctx context.Context, s *ent.Scoped, connectionID int64) (Feed, error) {
	return m.change(ctx, s, connectionID, func(ts *ent.Scoped, account *ent.Connection, row *ent.WarehouseFeed) (*change, error) {
		if account.Paused {
			return nil, errConnectionPaused
		}
		if row.FeedState == warehousefeedstate.FeedRunning {
			return nil, nil //nolint:nilnil // nothing changed
		}
		if err := moveFeed(ctx, ts, row, triggerResume); err != nil {
			return nil, err
		}
		return stateChange(auditaction.WarehouseFeedResume, row, warehousefeedstate.FeedRunning), m.enqueueAll(ctx, ts, row)
	})
}

// SetInterval changes how often the feed is loaded. A load further off than the new interval is brought
// nearer, and a sooner one stays.
func (m *Module) SetInterval(ctx context.Context, s *ent.Scoped, connectionID int64, interval warehousefeedstate.Interval) (Feed, error) {
	return m.change(ctx, s, connectionID, func(ts *ent.Scoped, _ *ent.Connection, row *ent.WarehouseFeed) (*change, error) {
		if row.LoadInterval == interval {
			return nil, nil //nolint:nilnil // nothing changed
		}
		if err := ts.WarehouseFeed().UpdateOneID(row.ID).SetLoadInterval(interval).Exec(ctx); err != nil {
			return nil, err
		}
		next := m.now().Add(interval.Duration())
		err := ts.WarehouseFeedTable().Update().
			Where(warehousefeedtable.FeedID(row.ID), warehousefeedtable.NextLoadAtGT(next)).SetNextLoadAt(next).Exec(ctx)
		return &change{action: auditaction.WarehouseFeedUpdate, diff: map[string]any{
			diffInterval: events.Change(string(row.LoadInterval), string(interval)),
		}}, err
	})
}

// TurnOff ends the feed and leaves the customer the tables. The positions stay with it: they say which
// removals the tables lack, should the feed be turned on again.
func (m *Module) TurnOff(ctx context.Context, s *ent.Scoped, connectionID int64) (Feed, error) {
	return m.change(ctx, s, connectionID, func(ts *ent.Scoped, _ *ent.Connection, row *ent.WarehouseFeed) (*change, error) {
		for _, table := range row.Edges.Tables {
			if err := m.connections.StopFeedRun(ctx, ts, connections.FeedTable{ConnectionID: connectionID, Table: table.TableName}); err != nil {
				return nil, err
			}
		}
		return stateChange(auditaction.WarehouseFeedTurnOff, row, warehousefeedstate.FeedOff), moveFeed(ctx, ts, row, triggerTurnOff)
	})
}

// change is what the Audit log says of a Member's change.
type change struct {
	action auditaction.Action
	diff   map[string]any
}

const diffState = "state"

func stateChange(action auditaction.Action, row *ent.WarehouseFeed, to warehousefeedstate.State) *change {
	return &change{action: action, diff: map[string]any{diffState: events.Change(string(row.FeedState), string(to))}}
}

// change applies what a Member asks of the feed of the Connection under the Workspace lock, and records the
// change apply names, if it made one. A Connection without a feed, and one whose feed is off, is refused.
func (m *Module) change(ctx context.Context, s *ent.Scoped, connectionID int64,
	apply func(ts *ent.Scoped, account *ent.Connection, row *ent.WarehouseFeed) (*change, error),
) (Feed, error) {
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked) error {
		ts := l.Scope()
		account, err := m.connections.Get(ctx, ts, connectionID)
		if err != nil {
			return err
		}
		row, err := ts.WarehouseFeed().Query().Where(turnedOn(connectionID)).WithTables().Only(ctx)
		if ent.IsNotFound(err) {
			return errTurnedOff
		}
		if err != nil {
			return err
		}
		made, err := apply(ts, account, row)
		if err != nil || made == nil {
			return err
		}
		return m.record(ctx, ts, account, row, made)
	})
	if err != nil {
		return Feed{}, err
	}
	return m.Get(ctx, s, connectionID)
}

// enqueueAll queues the load of every table of the feed. The job of one with none due ends at once.
func (m *Module) enqueueAll(ctx context.Context, s *ent.Scoped, row *ent.WarehouseFeed) error {
	for _, table := range row.Edges.Tables {
		if err := m.enqueue(ctx, s, table.ID); err != nil {
			return err
		}
	}
	return nil
}

// startOver has the whole history loaded into a table that stands in the customer's database since the feed
// was turned off. The removals go on from where they were: what was deleted here meanwhile is taken out of
// the table before its rows are sent again. A call that was under way keeps its lease, so that nothing it
// still writes comes after them, and its answer moves nothing.
func (m *Module) startOver(ctx context.Context, s *ent.Scoped, table *ent.WarehouseFeedTable) error {
	now := m.now()
	if table.RemovalsReadAt.Before(now.Add(-removalsKnown)) {
		return ErrStoodStill
	}
	if err := moveLoad(ctx, s, table, triggerStartOver); err != nil {
		return err
	}
	// The database was found to take the feed again, so what stopped a table is over.
	if err := m.moveStop(ctx, s, table, triggerGoOn); err != nil {
		return err
	}
	return s.WarehouseFeedTable().UpdateOneID(table.ID).
		SetLoadedXid(0).SetLoadedLast(0).SetNextLoadAt(now).SetFailures(0).
		ClearExtraLoadAt().ClearLastLoadedAt().ClearErrorCode().ClearFailingSince().ClearOperation().
		Exec(ctx)
}

// turnedOn is the feed of the Connection that was not turned off.
func turnedOn(connectionID int64) predicate.WarehouseFeed {
	return warehousefeed.And(warehousefeed.ConnectionID(connectionID), warehousefeed.FeedStateNEQ(warehousefeedstate.FeedOff))
}
