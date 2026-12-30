package warehousefeeds

import (
	"context"
	"crypto/rand"
	"errors"
	"math"
	"strconv"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/insights/stateless/feedstartover"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// A table that cannot go on from its positions starts over: its whole history goes into a new table beside the
// present one, which stays readable, and the two are swapped once the new one is full. The present one gets no
// load meanwhile, since that would drop the new one. The steps are those of warehousefeedstate.LoadState:
//
//   - LoadAgain sends every row there is, in parts, each after the removals written since the part before;
//   - LoadClosing sends the last removals and no rows: a part says it is the last before its rows are read;
//   - LoadSwapping puts the new table in the place of the present one.
//
// What was written since the load began is read once more after the swap, from history_xid on. So a row that a
// late commit put behind the place the load had reached is not missed.

// ErrNotTurnedOn: the Connection has no feed.
var ErrNotTurnedOn = validation.Conflict("warehousefeeds: the feed is not turned on", i18n.ErrorsWarehouseFeedNotTurnedOn)

// everything is above every transaction: a row restored from a dump may have a stamp that this cluster has not
// counted to yet, and a load of the whole history takes it all the same.
const everything uint64 = math.MaxInt64

// StartOver has every table of the feed of the Connection loaded anew, for a Member. One that stopped at a
// failure is tried again by it.
func (m *Module) StartOver(ctx context.Context, s *ent.Scoped, connectionID int64) (Feed, error) {
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		account, err := m.connections.Get(ctx, ts, connectionID)
		if err != nil {
			return err
		}
		feed, err := ts.WarehouseFeed().Query().Where(warehousefeed.ConnectionID(account.ID)).Only(ctx)
		if ent.IsNotFound(err) {
			return ErrNotTurnedOn
		}
		if err != nil {
			return err
		}
		rows, err := ts.WarehouseFeedTable().Query().Where(warehousefeedtable.FeedID(feed.ID)).
			Order(ent.Asc(warehousefeedtable.FieldID)).ForUpdate().All(ctx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if err := m.askToStartOver(ctx, ts, row); err != nil {
				return err
			}
		}
		return m.bus.RecordAuditIn(ctx, ts, &events.AuditEntry{
			WorkspaceID: ts.WorkspaceID(), Actor: ts.Actor(), Action: auditaction.WarehouseFeedStartOver, TargetName: account.Name,
			TargetType: warehousefeed.Label, TargetID: strconv.FormatInt(feed.ID, 10),
		})
	})
	if err != nil {
		return Feed{}, err
	}
	return m.Get(ctx, s, connectionID)
}

// askToStartOver has the next call begin the load anew. A call in flight ends first, and its answer moves
// nothing (unmoved).
func (m *Module) askToStartOver(ctx context.Context, s *ent.Scoped, row *ent.WarehouseFeedTable) error {
	err := moveLoad(ctx, s, row, triggerStartOver, func(update *ent.WarehouseFeedTableScopedUpdate) {
		update.SetStartOverReason(warehousefeedstate.ByHand).ClearReload()
	})
	if err != nil {
		return err
	}
	return m.goOn(ctx, s, row)
}

// startOverIfDue begins the load anew of the claimed table when one was asked for, was lost, or is the only way
// on (feedstartover.Reason). It is asked before every call, so that a load anew that itself stood still for too
// long begins again too.
func (m *Module) startOverIfDue(ctx context.Context, s *ent.Scoped, c *claim) error {
	cluster, err := m.removals.Cluster(ctx)
	if err != nil {
		return err
	}
	now := m.now()
	reason, due := feedstartover.Reason(
		feedstartover.Position{RemovedAt: c.row.RemovedAt, Cluster: c.row.Cluster},
		feedstartover.Log{Now: now, Kept: analyticsstore.Retention, Cluster: cluster},
	)
	if asked := c.row.StartOverReason; asked != nil && c.row.Reload == "" {
		reason, due = *asked, true
	}
	if !due {
		return nil
	}
	// The horizon comes before the first row is read: what was removed below it is in no row, and what is
	// removed later is found from it on.
	start, err := m.removals.Horizon(ctx)
	if err != nil {
		return err
	}
	err = moveLoad(ctx, s, c.row, triggerStartOver, func(update *ent.WarehouseFeedTableScopedUpdate) {
		update.Where(warehousefeedtable.Operation(c.operation)).
			SetStartOverReason(reason).SetReload(rand.Text()).SetCluster(cluster).SetHistoryXid(start).
			SetRemovedXid(start).SetRemovedLast(0).SetRemovedAt(now).SetLoadedXid(0).SetLoadedLast(0)
	})
	if err != nil {
		return err
	}
	c.row, err = claimedRow(ctx, s, c.row.ID, c.operation)
	return err
}

// loadsAnew says whether the calls of the table go to a new one beside it.
func loadsAnew(state warehousefeedstate.LoadState) bool {
	switch state {
	case warehousefeedstate.LoadAgain, warehousefeedstate.LoadClosing, warehousefeedstate.LoadSwapping:
		return true
	case warehousefeedstate.LoadFirst, warehousefeedstate.LoadFollowing:
	}
	return false
}

// takesHistory says whether the calls of the table send every row there is, and not what changed.
func takesHistory(state warehousefeedstate.LoadState) bool {
	switch state {
	case warehousefeedstate.LoadFirst, warehousefeedstate.LoadAgain:
		return true
	case warehousefeedstate.LoadFollowing, warehousefeedstate.LoadClosing, warehousefeedstate.LoadSwapping:
	}
	return false
}

// part names the part of the load anew that the call is, nil for a load of the present table.
func (l *load) part(reload string) *v1.WarehouseReload {
	if !loadsAnew(l.state) {
		return nil
	}
	return &v1.WarehouseReload{
		Name: reload,
		// Until a part with rows was answered the load can begin at the first one again.
		First: l.state == warehousefeedstate.LoadAgain && l.loadedTo == analyticsstore.Mark{},
		Last:  l.state == warehousefeedstate.LoadClosing && !l.moreRemovals,
	}
}

// swap puts the full new table in the place of the present one.
func (m *Module) swap(ctx context.Context, s *ent.Scoped, c *claim, target *v1.WarehouseTableTarget) (answer, error) {
	// A part carries no views, so those of the table come with the swap: #4284 sets target.Views here.
	target.Reload = &v1.WarehouseReload{Name: c.row.Reload}
	ctx, cancel := context.WithTimeout(ctx, callLimit)
	defer cancel()
	if err := m.hold(ctx, s, c); err != nil {
		return answer{}, err
	}
	response, err := m.executor.SwapWarehouseTable(ctx, target)
	return c.heard(response, loadOf(c.row), err)
}

// unmoved is an update of the table only while the claim stands and nobody has asked to start it over since.
func unmoved(s *ent.Scoped, c *claim) *ent.WarehouseFeedTableScopedUpdate {
	reload := warehousefeedtable.ReloadIsNil()
	if c.row.Reload != "" {
		reload = warehousefeedtable.Reload(c.row.Reload)
	}
	return claimed(s, c).Where(warehousefeedtable.LoadStateEQ(c.row.LoadState), reload)
}

// lowestVersion gives the row the version that every later change of it beats. Its stamp is not below the oldest
// transaction running, so it may be one that another cluster counted, before a dump, and a change made here
// would get a lower one. A row that was in fact just written is sent again, with its own version, by the pass
// that follows the load.
func lowestVersion(row *v1.WarehouseRow, column string) error {
	message := row.ProtoReflect()
	kind := message.WhichOneof(message.Descriptor().Oneofs().ByName("row"))
	if kind == nil {
		return errors.New("warehousefeeds: a row of no table")
	}
	fields := message.Mutable(kind).Message()
	version := fields.Descriptor().Fields().ByName(protoreflect.Name(column))
	if version == nil {
		return errors.New("warehousefeeds: a row without a version")
	}
	fields.Set(version, protoreflect.ValueOfInt64(0))
	return nil
}
