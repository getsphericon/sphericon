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

// Feed is the Warehouse feed of a Connection as it reads. Row is nil while none is turned on, and has its
// tables loaded otherwise.
type Feed struct{ Row *ent.WarehouseFeed }

// Get is the feed of the Connection, or connections.ErrNotFound.
func (m *Module) Get(ctx context.Context, s *ent.Scoped, connectionID int64) (Feed, error) {
	if _, err := m.connections.Get(ctx, s, connectionID); err != nil {
		return Feed{}, err
	}
	row, err := s.WarehouseFeed().Query().Where(warehousefeed.ConnectionID(connectionID)).
		WithTables(func(q *ent.WarehouseFeedTableQuery) { q.Order(ent.Asc(warehousefeedtable.FieldID)) }).
		Only(ctx)
	if ent.IsNotFound(err) {
		return Feed{}, nil
	}
	return Feed{Row: row}, err
}

// LastLoads is when a table of each Connection's feed was last loaded whole, for those that were.
func (m *Module) LastLoads(ctx context.Context, s *ent.Scoped) (map[int64]*time.Time, error) {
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
// holds a table of the same name the feed did not make is refused, and so is one that does not answer.
func (m *Module) TurnOn(ctx context.Context, s *ent.Scoped, in TurnOnInput) (Feed, error) {
	if err := m.requireOwnPlace(ctx, s, in.ConnectionID); err != nil {
		return Feed{}, err
	}
	cluster, err := m.removals.Cluster(ctx)
	if err != nil {
		return Feed{}, err
	}
	// Nothing is in the tables yet, so that no earlier removal concerns them.
	now := m.now()
	start, err := m.removals.Horizon(ctx)
	if err != nil {
		return Feed{}, err
	}
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked) error {
		ts := l.Scope()
		account, err := m.connections.Get(ctx, ts, in.ConnectionID)
		if err != nil {
			return err
		}
		turnedOn, err := ts.WarehouseFeed().Query().Where(warehousefeed.ConnectionID(account.ID)).Exist(ctx)
		if err != nil {
			return err
		}
		if turnedOn {
			return ErrTurnedOn
		}
		feed, err := ts.WarehouseFeed().Create().SetConnectionID(account.ID).SetLoadInterval(in.Interval).Save(ctx)
		if err != nil {
			return err
		}
		for _, name := range in.tables() {
			table, err := ts.WarehouseFeedTable().Create().SetFeedID(feed.ID).SetTableName(name).
				SetLoadState(warehousefeedstate.LoadFirst).SetNextLoadAt(m.now()).
				SetCluster(cluster).SetHistoryXid(start).
				SetRemovedXid(start).SetRemovedLast(0).SetRemovedAt(now).SetLoadedXid(0).SetLoadedLast(0).
				Save(ctx)
			if err != nil {
				return err
			}
			if err := m.enqueue(ctx, ts, table.ID); err != nil {
				return err
			}
		}
		return m.record(ctx, ts, auditaction.WarehouseFeedEnable, account, feed)
	})
	if err != nil {
		return Feed{}, err
	}
	return m.Get(ctx, s, in.ConnectionID)
}

// tables are those of a feed: every one the app has.
func (TurnOnInput) tables() []warehousefeedstate.Table {
	return lo.Map(warehousefeedstate.Table("").Values(), func(name string, _ int) warehousefeedstate.Table {
		return warehousefeedstate.Table(name)
	})
}

// requireOwnPlace refuses a Connection whose database cannot take the feed now.
func (m *Module) requireOwnPlace(ctx context.Context, s *ent.Scoped, connectionID int64) error {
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
	report, err := m.connections.Check(ctx, s, connectionID)
	if err != nil {
		return err
	}
	feature, _ := lo.Find(report.Features, func(f connections.FeatureCheck) bool { return f.Capability == providercatalog.CapabilityWarehouseFeed })
	if len(feature.ForeignTables) != 0 {
		return ErrForeignTables
	}
	return report.RequireVerifiedCapability(providercatalog.CapabilityWarehouseFeed, fieldname.ConnectionID)
}

const diffInterval = "interval"

func (m *Module) record(ctx context.Context, s *ent.Scoped, action auditaction.Action, account *ent.Connection, feed *ent.WarehouseFeed) error {
	return m.bus.RecordAuditIn(ctx, s, &events.AuditEntry{
		WorkspaceID: s.WorkspaceID(), Actor: s.Actor(), Action: action, TargetName: account.Name,
		TargetType: warehousefeed.Label, TargetID: strconv.FormatInt(feed.ID, 10),
		Diff: map[string]any{diffInterval: events.Became(string(feed.LoadInterval))},
	})
}
