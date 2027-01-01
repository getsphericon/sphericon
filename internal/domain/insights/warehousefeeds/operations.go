package warehousefeeds

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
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
	errTurnedOff        = validation.Conflict("warehousefeeds: no feed is turned on", i18n.ErrorsWarehouseFeedTurnedOff)
	errPaused           = validation.Conflict("warehousefeeds: the feed is paused", i18n.ErrorsWarehouseFeedPaused)
	errConnectionPaused = validation.Conflict("warehousefeeds: the Connection is paused", i18n.ErrorsWarehouseFeedConnectionPaused)
	errConnectionHeld   = validation.Conflict("warehousefeeds: the Connection takes no calls", i18n.ErrorsWarehouseFeedConnectionHeld)
	errStopped          = validation.Conflict("warehousefeeds: every table is stopped", i18n.ErrorsWarehouseFeedStopped)
)

// LoadNow makes the load of every table due at once, and leaves that of the interval when it was. One that
// is due already is the load asked for. One that is under way may lack what was written since it began, so
// another follows it (claim.askedSince). A table that a failure stopped waits for a new
// authorization (GoOn), and with no other left the call is refused.
func (m *Module) LoadNow(ctx context.Context, s *scoped.Scoped, connectionID int64) (Feed, error) {
	return m.changeFeed(ctx, s, connectionID, func(ts *scoped.Scoped, account *ent.Connection, row *ent.WarehouseFeed) (*change, error) {
		if err := requireLoads(ctx, ts, account, row, warehousefeedtable.StoppedAtIsNil()); err != nil {
			return nil, err
		}
		now := m.now()
		err := ts.WarehouseFeedTable().Update().
			Where(
				warehousefeedtable.FeedID(row.ID), ours(), warehousefeedtable.StoppedAtIsNil(),
				warehousefeedtable.Or(warehousefeedtable.LeaseEndsAtGT(now), warehousefeedtable.And(
					warehousefeedtable.NextLoadAtGT(now),
					warehousefeedtable.Or(warehousefeedtable.ExtraLoadAtIsNil(), warehousefeedtable.ExtraLoadAtGT(now)),
				)),
			).
			SetExtraLoadAt(now).Exec(ctx)
		if err != nil {
			return nil, err
		}
		return nil, m.enqueueAll(ctx, ts, row)
	})
}

// requireLoads refuses what makes a load due now of a feed that is paused, or whose Connection is paused or takes
// no calls. With which, only the tables it names count as loaded.
func requireLoads(ctx context.Context, s *scoped.Scoped, account *ent.Connection, row *ent.WarehouseFeed, which ...predicate.WarehouseFeedTable) error {
	tables := s.WarehouseFeedTable().Query().Where(warehousefeedtable.FeedID(row.ID), loadable())
	called, err := tables.Clone().Exist(ctx)
	if err != nil {
		return err
	}
	loads, err := tables.Where(which...).Exist(ctx)
	if err != nil {
		return err
	}
	_, err = moveFeed(ctx, s, row, triggerLoad, hindrance{paused: account.Paused, held: !called, stopped: called && !loads})
	return err
}

// Pause holds the loads until the feed is resumed. A call under way is carried out, and its table goes on
// from after it. A paused feed is left as it is.
func (m *Module) Pause(ctx context.Context, s *scoped.Scoped, connectionID int64) (Feed, error) {
	return m.changeFeed(ctx, s, connectionID, func(ts *scoped.Scoped, _ *ent.Connection, row *ent.WarehouseFeed) (*change, error) {
		moved, err := moveFeed(ctx, ts, row, triggerPause, hindrance{})
		if err != nil || !moved {
			return nil, err
		}
		return stateChange(auditaction.WarehouseFeedPause, row, warehousefeedstate.FeedPaused), nil
	})
}

// Resume goes on with a paused feed from where each table was. A feed that runs is left as it is.
func (m *Module) Resume(ctx context.Context, s *scoped.Scoped, connectionID int64) (Feed, error) {
	return m.changeFeed(ctx, s, connectionID, func(ts *scoped.Scoped, account *ent.Connection, row *ent.WarehouseFeed) (*change, error) {
		moved, err := moveFeed(ctx, ts, row, triggerResume, hindrance{paused: account.Paused})
		if err != nil || !moved {
			return nil, err
		}
		return stateChange(auditaction.WarehouseFeedResume, row, warehousefeedstate.FeedRunning), m.enqueueAll(ctx, ts, row)
	})
}

// SetInterval changes how often the feed is loaded. A load further off than the new interval is brought
// nearer, and a sooner one stays. A paused feed takes the interval too, and a table that only a later release loads is left as it is.
func (m *Module) SetInterval(ctx context.Context, s *scoped.Scoped, connectionID int64, interval warehousefeedstate.Interval) (Feed, error) {
	return m.changeFeed(ctx, s, connectionID, func(ts *scoped.Scoped, _ *ent.Connection, row *ent.WarehouseFeed) (*change, error) {
		if row.LoadInterval == interval {
			return nil, nil //nolint:nilnil // nothing changed
		}
		if err := ts.WarehouseFeed().UpdateOneID(row.ID).SetLoadInterval(interval).Exec(ctx); err != nil {
			return nil, err
		}
		next := m.now().Add(interval.Duration())
		err := ts.WarehouseFeedTable().Update().
			Where(warehousefeedtable.FeedID(row.ID), ours(), warehousefeedtable.NextLoadAtGT(next)).SetNextLoadAt(next).Exec(ctx)
		return &change{action: auditaction.WarehouseFeedUpdate, diff: map[string]any{
			diffInterval: events.Change(string(row.LoadInterval), string(interval)),
		}}, err
	})
}

// TurnOff ends the feed and leaves the customer the tables. The positions stay with it: they say which
// removals the tables lack, should the feed be turned on again.
func (m *Module) TurnOff(ctx context.Context, s *scoped.Scoped, connectionID int64) (Feed, error) {
	return m.changeFeed(ctx, s, connectionID, func(ts *scoped.Scoped, _ *ent.Connection, row *ent.WarehouseFeed) (*change, error) {
		for _, table := range row.Edges.Tables {
			if err := m.connections.StopFeedRun(ctx, ts, connections.FeedTable{ConnectionID: connectionID, Table: table.TableName}); err != nil {
				return nil, err
			}
		}
		_, err := moveFeed(ctx, ts, row, triggerTurnOff, hindrance{})
		return stateChange(auditaction.WarehouseFeedTurnOff, row, warehousefeedstate.FeedOff), err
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

// changeFeed applies what a Member asks of the feed of the Connection under the Workspace lock, and records the
// change apply names, if it made one. A Connection without a feed, and one whose feed is off, is refused.
func (m *Module) changeFeed(ctx context.Context, s *scoped.Scoped, connectionID int64,
	apply func(ts *scoped.Scoped, account *ent.Connection, row *ent.WarehouseFeed) (*change, error),
) (Feed, error) {
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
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
func (m *Module) enqueueAll(ctx context.Context, s *scoped.Scoped, row *ent.WarehouseFeed) error {
	return m.enqueue(ctx, s, lo.Map(row.Edges.Tables, func(table *ent.WarehouseFeedTable, _ int) int64 { return table.ID })...)
}

// turnedOn is the feed of the Connection that was not turned off.
func turnedOn(connectionID int64) predicate.WarehouseFeed {
	return warehousefeed.And(warehousefeed.ConnectionID(connectionID), warehousefeed.FeedStateNEQ(warehousefeedstate.FeedOff))
}
