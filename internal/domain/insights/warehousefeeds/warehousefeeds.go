// Package warehousefeeds is the Warehouse feeds (ADR 0417, GLOSSARY "Warehouse feed"): a Workspace's data
// written, and kept up to date, in a database of the customer's own that a Connection names. It owns what a
// Member turns on, how far each table was loaded and the loads. What is particular to a database is its
// adapter's.
package warehousefeeds

import (
	"context"
	"strconv"
	"time"

	providerexec "github.com/getsphericon/integrations"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// Domain errors returned by Module. Callers match with errors.Is.
var (
	// ErrTurnedOn: the Connection has a feed.
	ErrTurnedOn = validation.Conflict("warehousefeeds: the feed is turned on", i18n.ErrorsWarehouseFeedTurnedOn)
	// ErrForeignTables: tables the feed did not make have the names of its own.
	ErrForeignTables = validation.Conflict("warehousefeeds: the database holds tables of somebody else's", i18n.ErrorsWarehouseFeedForeignTables)
	errNotOffered    = validation.Conflict("warehousefeeds: the provider takes no feed", i18n.ErrorsWarehouseFeedNotOffered)
)

var _ = db.Declare(
	db.Fault("warehouse_feeds_connection_id_key", "a feed is looked for and made under the Workspace lock"),
	db.Fault("warehousefeedtable_workspace_id_feed_id_table_name", "the tables are made with their feed, one of each name"),
)

// Module is the Warehouse feeds of the Workspaces.
type Module struct {
	bus         *events.Bus
	now         func() time.Time
	connections *connections.Module
	catalog     *providercatalog.Module
	removals    *analyticsstore.Removals
	executor    providerexec.WarehouseFeedExecutor
}

// Deps are the services the Module is built over.
type Deps struct {
	Bus         *events.Bus
	Now         func() time.Time
	Connections *connections.Module
	Catalog     *providercatalog.Module
	Removals    *analyticsstore.Removals
	Executor    providerexec.WarehouseFeedExecutor
}

// New builds the module.
func New(deps Deps) *Module {
	return &Module{
		bus: deps.Bus, now: deps.Now, connections: deps.Connections, catalog: deps.Catalog,
		removals: deps.Removals, executor: deps.Executor,
	}
}

// Feed is the Warehouse feed of a Connection as it reads. The rest is empty while none is turned on.
type Feed struct {
	TurnedOn bool
	Interval warehousefeedstate.Interval
	Tables   []*ent.WarehouseFeedTable
	// RowsSent is how many rows went so far of each table whose whole history is being loaded.
	RowsSent map[warehousefeedstate.Table]int64
	// Paused says that nothing is loaded: a Member paused the feed, or its Connection.
	Paused bool
	// Loading says that a load is under way, about to start or put off for a while.
	Loading bool
	// AwaitsAnswerUntil is by when the call of each table that has gone unanswered for a while is given up.
	AwaitsAnswerUntil map[warehousefeedstate.Table]time.Time
}

// Get is the feed of the Connection, or connections.ErrNotFound.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped, connectionID int64) (Feed, error) {
	account, err := m.connections.Get(ctx, s, connectionID)
	if err != nil {
		return Feed{}, err
	}
	row, err := s.WarehouseFeed().Query().Where(turnedOn(connectionID)).
		WithTables(func(q *ent.WarehouseFeedTableQuery) { q.Where(known()).Order(ent.Asc(warehousefeedtable.FieldID)) }).
		Only(ctx)
	if ent.IsNotFound(err) {
		return Feed{}, nil
	}
	if err != nil {
		return Feed{}, err
	}
	underWay, err := s.WarehouseFeedTable().Query().
		Where(warehousefeedtable.FeedID(row.ID), loading(m.now()), loadable()).Exist(ctx)
	if err != nil {
		return Feed{}, err
	}
	sent := map[warehousefeedstate.Table]int64{}
	for _, table := range row.Edges.Tables {
		if table.LoadState == warehousefeedstate.LoadFollowing {
			continue
		}
		sent[table.TableName], err = m.connections.FeedRowsSent(ctx, s, connections.FeedTable{ConnectionID: connectionID, Table: table.TableName})
		if err != nil {
			return Feed{}, err
		}
	}
	return Feed{
		TurnedOn: true, Interval: row.LoadInterval, Tables: row.Edges.Tables, RowsSent: sent,
		Paused: account.Paused || row.FeedState == warehousefeedstate.FeedPaused, Loading: underWay,
		AwaitsAnswerUntil: m.unanswered(row.Edges.Tables),
	}, nil
}

// unanswered is when the lease ends of each table whose call has run for longer than unansweredAfter. The call of a
// process that was killed is told from one that takes its time by nobody: either keeps the next one waiting.
func (m *Module) unanswered(tables []*ent.WarehouseFeedTable) map[warehousefeedstate.Table]time.Time {
	now := m.now()
	until := map[warehousefeedstate.Table]time.Time{}
	for _, table := range tables {
		if ends := table.LeaseEndsAt; ends != nil && ends.After(now) && ends.Sub(now) <= callLease-unansweredAfter {
			until[table.TableName] = *ends
		}
	}
	return until
}

// TurnedOn says whether the Connection has a feed, one that is paused too.
func (m *Module) TurnedOn(ctx context.Context, s *scoped.Scoped, connectionID int64) (bool, error) {
	return s.WarehouseFeed().Query().Where(turnedOn(connectionID)).Exist(ctx)
}

// Connections are the Connections that have a feed, a paused one too.
func (m *Module) Connections(ctx context.Context, s *scoped.Scoped) (map[int64]bool, error) {
	rows, err := s.WarehouseFeed().Query().Where(warehousefeed.FeedStateNEQ(warehousefeedstate.FeedOff)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(rows, func(row *ent.WarehouseFeed) (int64, bool) { return row.ConnectionID, true }), nil
}

// LastLoads is when a table of each Connection's feed was last loaded whole, for those that were.
func (m *Module) LastLoads(ctx context.Context, s *scoped.Scoped) (map[int64]*time.Time, error) {
	rows, err := s.WarehouseFeedTable().Query().Where(warehousefeedtable.LastLoadedAtNotNil()).WithFeed().
		Order(ent.Asc(warehousefeedtable.FieldLastLoadedAt)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(rows, func(row *ent.WarehouseFeedTable) (int64, *time.Time) {
		return row.Edges.Feed.ConnectionID, row.LastLoadedAt
	}), nil
}

// TurnOnInput is a new feed of a Connection.
type TurnOnInput struct {
	ConnectionID int64
	Interval     warehousefeedstate.Interval
}

// TurnOn starts the feed of the Connection with the whole history. The database is checked first: one that
// holds a table of the same name the feed did not make is refused, and so is one that does not answer. A feed
// that was turned off loads everything once more into its own tables (turnOnAgain), but for those of a later
// release (ours).
func (m *Module) TurnOn(ctx context.Context, s *scoped.Scoped, in TurnOnInput) (Feed, error) {
	if err := m.requireOwnPlace(ctx, s, in.ConnectionID); err != nil {
		return Feed{}, err
	}
	from, err := m.beginning(ctx)
	if err != nil {
		return Feed{}, err
	}
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		account, err := m.connections.Get(ctx, ts, in.ConnectionID)
		if err != nil {
			return err
		}
		feed, err := m.start(ctx, ts, in)
		if err != nil {
			return err
		}
		stand := lo.KeyBy(feed.Edges.Tables, func(table *ent.WarehouseFeedTable) warehousefeedstate.Table { return table.TableName })
		for _, name := range tablesOfAFeed() {
			table := stand[name]
			if table != nil && ofALaterRelease(table) {
				continue
			}
			if table != nil {
				err = m.turnOnAgain(ctx, ts, table, from.xid)
			} else {
				table, err = m.addTable(ctx, ts, feed.ID, name, from)
			}
			if err != nil {
				return err
			}
			if err := m.enqueue(ctx, ts, table.ID); err != nil {
				return err
			}
		}
		return m.record(ctx, ts, account, feed, &change{
			action: auditaction.WarehouseFeedEnable, diff: map[string]any{diffInterval: events.Became(string(in.Interval))},
		})
	})
	if err != nil {
		return Feed{}, err
	}
	return m.Get(ctx, s, in.ConnectionID)
}

// addTable gives the feed the table, whose whole history is due at once.
func (m *Module) addTable(ctx context.Context, s *scoped.Scoped, feedID int64, name warehousefeedstate.Table, from beginning) (*ent.WarehouseFeedTable, error) {
	return atStart(s.WarehouseFeedTable().Create(), name, from).SetFeedID(feedID).SetTableName(name).
		SetLoadState(warehousefeedstate.LoadFirst).SetNextLoadAt(m.now()).Save(ctx)
}

// start makes the feed run, with the tables it had when it was turned off.
func (m *Module) start(ctx context.Context, s *scoped.Scoped, in TurnOnInput) (*ent.WarehouseFeed, error) {
	row, err := s.WarehouseFeed().Query().Where(warehousefeed.ConnectionID(in.ConnectionID)).WithTables().Only(ctx)
	if ent.IsNotFound(err) {
		return s.WarehouseFeed().Create().SetConnectionID(in.ConnectionID).
			SetFeedState(warehousefeedstate.FeedRunning).SetLoadInterval(in.Interval).Save(ctx)
	}
	if err != nil {
		return nil, err
	}
	if _, err := moveFeed(ctx, s, row, triggerTurnOn, hindrance{}); err != nil {
		return nil, err
	}
	return row, s.WarehouseFeed().UpdateOneID(row.ID).SetLoadInterval(in.Interval).Exec(ctx)
}

// requireOwnPlace refuses a Connection whose database cannot take the feed now.
func (m *Module) requireOwnPlace(ctx context.Context, s *scoped.Scoped, connectionID int64) error {
	account, err := m.connections.Get(ctx, s, connectionID)
	if err != nil {
		return err
	}
	entries, err := m.catalog.Entries(ctx)
	if err != nil {
		return err
	}
	if !lo.ContainsBy(entries, func(e providercatalog.Entry) bool {
		return e.ProviderID == account.ProviderID && e.TakesWarehouseFeed()
	}) {
		return errNotOffered
	}
	report, err := m.connections.Check(ctx, s, connectionID, true)
	if err != nil {
		return err
	}
	feature, _ := lo.Find(report.Features, func(f connections.FeatureCheck) bool { return f.Capability == providercatalog.CapabilityWarehouseFeed })
	if len(feature.ForeignTables) != 0 {
		names := lo.Map(feature.ForeignTables, func(table warehousefeedstate.Table, _ int) i18n.Text { return i18n.Raw(string(table)) })
		return ErrForeignTables.Args(map[string]any{"Tables": i18n.List(names...)})
	}
	return report.RequireVerifiedCapability(providercatalog.CapabilityWarehouseFeed, fieldname.ConnectionID)
}

const diffInterval = "interval"

func (m *Module) record(ctx context.Context, s *scoped.Scoped, account *ent.Connection, feed *ent.WarehouseFeed, made *change) error {
	return m.bus.RecordAuditIn(ctx, s, &events.AuditEntry{
		WorkspaceID: s.WorkspaceID(), Actor: s.Actor(), Action: made.action, TargetName: account.Name,
		TargetType: warehousefeed.Label, TargetID: strconv.FormatInt(feed.ID, 10), Diff: made.diff,
	})
}
