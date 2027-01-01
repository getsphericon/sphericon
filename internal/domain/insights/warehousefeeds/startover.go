package warehousefeeds

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"math"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/insights/stateless/feedstartover"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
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

// everything is above every transaction: a row restored from a dump may have a stamp that this cluster has not
// counted to yet, and a load of the whole history takes it all the same.
const everything uint64 = math.MaxInt64

// StartOver has every table of the feed of the Connection loaded anew, for a Member. One that stopped at a
// failure is tried again by it, so it is refused where a load asked for now is (LoadNow), but not because every
// table stopped.
func (m *Module) StartOver(ctx context.Context, s *scoped.Scoped, connectionID int64) (Feed, error) {
	return m.changeFeed(ctx, s, connectionID, func(ts *scoped.Scoped, account *ent.Connection, row *ent.WarehouseFeed) (*change, error) {
		if err := requireLoads(ctx, ts, account, row); err != nil {
			return nil, err
		}
		tables, err := ts.WarehouseFeedTable().Query().Where(warehousefeedtable.FeedID(row.ID), ours()).
			Order(ent.Asc(warehousefeedtable.FieldID)).ForUpdate().All(ctx)
		if err != nil {
			return nil, err
		}
		for _, table := range tables {
			if err := m.startTableOver(ctx, ts, connectionID, table, warehousefeedstate.ByHand); err != nil {
				return nil, err
			}
		}
		return &change{action: auditaction.WarehouseFeedStartOver}, m.enqueueAll(ctx, ts, row)
	})
}

// startTableOver ends the load under way, so that the rows of the new one are counted from none, and asks for the new
// one.
func (m *Module) startTableOver(
	ctx context.Context, s *scoped.Scoped, connectionID int64, table *ent.WarehouseFeedTable, reason warehousefeedstate.StartOverReason,
) error {
	if err := m.connections.StopFeedRun(ctx, s, connections.FeedTable{ConnectionID: connectionID, Table: table.TableName}); err != nil {
		return err
	}
	return m.askToStartOver(ctx, s, table, reason)
}

// askToStartOver has the next call begin the load anew. A call that was under way keeps its lease, so that
// nothing it still writes comes after that, and its answer moves nothing. From here on an earlier release leaves the
// table alone (ours).
func (m *Module) askToStartOver(ctx context.Context, s *scoped.Scoped, table *ent.WarehouseFeedTable, reason warehousefeedstate.StartOverReason) error {
	err := moveLoad(ctx, s, table, triggerStartOver, func(update *scoped.WarehouseFeedTableScopedUpdate) {
		update.SetStartOverReason(feedstartover.Told(table.StartOverReason, reason)).ClearReload().
			SetColumnsGained(definitionOf(table.TableName).columnsGained)
	})
	if err != nil {
		return err
	}
	return m.beginAfresh(ctx, s, table, func(*scoped.WarehouseFeedTableScopedUpdateOne) {})
}

// turnOnAgain has the whole history loaded into a table that stands in the customer's database since the feed
// was turned off. The removals go on from where they were: what was deleted here meanwhile is taken out of
// the table before its rows are sent again. Where they are not known any more, the first call finds that and
// loads the table anew (startOverIfDue). A load anew that was under way begins again: the table that stands
// took no removal since it began. One that lacks columns is loaded anew too. start is the horizon from before.
func (m *Module) turnOnAgain(ctx context.Context, s *scoped.Scoped, table *ent.WarehouseFeedTable, start uint64) error {
	if loadsAnew(table.LoadState) {
		return m.askToStartOver(ctx, s, table, lo.FromPtrOr(table.StartOverReason, warehousefeedstate.ByHand))
	}
	if table.ColumnsGained < definitionOf(table.TableName).columnsGained {
		return m.askToStartOver(ctx, s, table, warehousefeedstate.ColumnsGained)
	}
	if err := moveLoad(ctx, s, table, triggerTurnOn, func(*scoped.WarehouseFeedTableScopedUpdate) {}); err != nil {
		return err
	}
	return m.beginAfresh(ctx, s, table, func(update *scoped.WarehouseFeedTableScopedUpdateOne) {
		update.SetLoadedXid(0).SetLoadedLast(0).SetHistoryXid(start).ClearLastLoadedAt()
	})
}

// startOverMissing has a table that the customer dropped loaded anew, since going on would fill a new one with the
// changes alone. It is no failure, and the load anew begins at once or with the interval (feedstartover.AtOnce).
func (m *Module) startOverMissing(ctx context.Context, s *scoped.Scoped, c *claim) (atOnce bool, err error) {
	err = m.settle(ctx, s, c, func(ts *scoped.Scoped, row *ent.WarehouseFeedTable) error {
		if err := m.connections.StopFeedRun(ctx, ts, c.table()); err != nil {
			return err
		}
		if err := m.askToStartOver(ctx, ts, row, warehousefeedstate.TableMissing); err != nil {
			return err
		}
		atOnce = feedstartover.AtOnce(feedstartover.Dropped{
			Following: row.LoadState == warehousefeedstate.LoadFollowing, Asked: c.askedSince(row),
			LastLoadedAt: row.LastLoadedAt, RemovalsReadAt: row.RemovalsReadAt,
		})
		update := ts.WarehouseFeedTable().UpdateOneID(row.ID).ClearLeaseEndsAt()
		if !atOnce {
			update.SetNextLoadAt(m.now().Add(row.Edges.Feed.LoadInterval.Duration()))
		}
		return update.Exec(ctx)
	})
	return atOnce && err == nil, err
}

// beginAfresh makes the table due now, forgets its failures and takes it from the job that has it.
func (m *Module) beginAfresh(
	ctx context.Context, s *scoped.Scoped, table *ent.WarehouseFeedTable, change func(update *scoped.WarehouseFeedTableScopedUpdateOne),
) error {
	if err := m.moveStop(ctx, s, table, triggerGoOn); err != nil {
		return err
	}
	update := s.WarehouseFeedTable().UpdateOneID(table.ID).SetNextLoadAt(m.now()).SetFailures(0).
		ClearExtraLoadAt().ClearErrorCode().ClearFailingSince().ClearOperation()
	change(update)
	return update.Exec(ctx)
}

// beginning is where a table that has nothing yet starts from: the horizon, when it was read, and the cluster it was
// read in.
type beginning struct {
	xid     uint64
	readAt  time.Time
	cluster int64
}

// beginning is where a table that is made now starts from.
func (m *Module) beginning(ctx context.Context) (beginning, error) {
	from := beginning{cluster: m.cluster(ctx), readAt: m.now()}
	var err error
	from.xid, err = m.removals.Horizon(ctx)
	return from, err
}

// positions is a write of a table's positions, one that makes the table or one that changes it.
type positions[T any] interface {
	SetCluster(cluster int64) T
	SetHistoryXid(xid uint64) T
	SetRemovedXid(xid uint64) T
	SetRemovedLast(id int64) T
	SetRemovalsReadAt(at time.Time) T
	SetLoadedXid(xid uint64) T
	SetLoadedLast(id int64) T
	SetColumnsGained(times int) T
}

// atStart sets the positions of a table before its first call: no earlier removal concerns it, and every row is to
// be sent.
func atStart[T positions[T]](write T, table warehousefeedstate.Table, from beginning) T {
	return write.SetCluster(from.cluster).SetHistoryXid(from.xid).
		SetRemovedXid(from.xid).SetRemovedLast(0).SetRemovalsReadAt(from.readAt).
		SetLoadedXid(0).SetLoadedLast(0).
		SetColumnsGained(definitionOf(table).columnsGained)
}

// startOverIfDue begins the load anew of the claimed table when one was asked for, was lost, or is the only way
// on (feedstartover.Reason). It is asked before every call, so that a load anew that itself stood still for too
// long begins again too.
func (m *Module) startOverIfDue(ctx context.Context, s *scoped.Scoped, c *claim) error {
	cluster, now := m.cluster(ctx), m.now()
	counted, err := m.removals.Stamp(ctx)
	if err != nil {
		return err
	}
	// The position among the rows is not asked: a load of the whole history passes stamps of another cluster,
	// which may lie ahead of this one's count.
	reason, due := feedstartover.Reason(
		feedstartover.Position{RemovalsReadAt: c.row.RemovalsReadAt, XID: c.row.RemovedXid, Cluster: c.row.Cluster},
		feedstartover.Log{Now: now, Kept: analyticsstore.Retention, XID: counted, Cluster: cluster},
	)
	if asked := c.row.StartOverReason; asked != nil && c.row.Reload == "" {
		reason, due = *asked, true
	}
	if !due {
		if c.row.Cluster == 0 && cluster != 0 {
			return claimed(s, c).SetCluster(cluster).Exec(ctx)
		}
		return nil
	}
	// The horizon comes before the first row is read: what was removed below it is in no row, and what is
	// removed later is found from it on.
	start, err := m.removals.Horizon(ctx)
	if err != nil {
		return err
	}
	err = moveLoad(ctx, s, c.row, triggerStartOver, func(update *scoped.WarehouseFeedTableScopedUpdate) {
		update.Where(warehousefeedtable.Operation(c.operation)).
			SetStartOverReason(feedstartover.Told(c.row.StartOverReason, reason)).SetReload(rand.Text())
		if c.row.NextLoadAt.After(c.startedAt) {
			// A Member asked for a load before the one it waits for. The load anew is the next one, whose time is told.
			update.SetNextLoadAt(c.startedAt)
		}
		atStart(update, c.row.TableName, beginning{xid: start, readAt: now, cluster: cluster})
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return errHeld // A Member started the table over, or turned its feed off and on, since it was claimed.
	}
	if err != nil {
		return err
	}
	c.row, err = claimedRow(ctx, s, c.row.ID, c.operation)
	if ent.IsNotFound(err) {
		return errHeld
	}
	return err
}

// cluster is the cluster the log of removals is read from, or 0 when the server does not name it: the feed goes
// on without that one sign of a move.
func (m *Module) cluster(ctx context.Context) int64 {
	cluster, err := m.removals.Cluster(ctx)
	if err != nil {
		slog.WarnContext(ctx, "warehouse feed: read the identity of the PostgreSQL cluster", "error", err)
		return 0
	}
	return cluster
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

// continues says whether an earlier load of the table was answered, so that it has to stand. A feed that was just
// turned on, for the first time or again, has taken no row yet, and neither has one whose first answer was lost: the
// table may stand or not, and either way every row is still to come.
func (l *load) continues() bool {
	return l.state == warehousefeedstate.LoadFollowing || l.loadedTo != analyticsstore.Mark{}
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

// swap puts the full new table in the place of the present one, and makes the views of target over it.
func (m *Module) swap(ctx context.Context, s *scoped.Scoped, c *claim, target *v1.WarehouseTableTarget) (answer, error) {
	target.Reload = &v1.WarehouseReload{Name: c.row.Reload}
	ctx, cancel := context.WithTimeout(ctx, callLimit)
	defer cancel()
	if err := m.hold(ctx, s, c); err != nil {
		return answer{}, err
	}
	response, err := m.executor.SwapWarehouseTable(ctx, target)
	return c.heard(response, loadOf(c.row), err)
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
