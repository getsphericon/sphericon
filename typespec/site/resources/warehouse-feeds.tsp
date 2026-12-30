using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** How often a Warehouse feed loads its tables. */
enum SiteWarehouseFeedInterval {
  every30Minutes: "30m",
  every1Hour: "1h",
  every3Hours: "3h",
  every6Hours: "6h",
  every12Hours: "12h",
  every24Hours: "24h",
}

/** A table of a Warehouse feed, by the name it has in the customer's database. */
enum SiteWarehouseFeedTableName {
  events,
  contacts,
  tags,
  orders,
  order_movements,
  broadcasts,
  automations,
}

/** How far a table has come: `first` until the whole history is in it, then `following`. */
enum SiteWarehouseFeedLoadState {
  first,
  following,
}

/** One table of a Warehouse feed. Each is loaded on its own, so one that fails does not stop the others. */
model SiteWarehouseFeedTable {
  name: SiteWarehouseFeedTableName;
  state: SiteWarehouseFeedLoadState;

  /** The table has everything written up to this time; null until the first load ends. */
  lastLoadedAt: Timestamp | null;

  /** When the load goes on, the next one starts or a failed one is tried again; null for a table that stopped. */
  nextLoadAt: Timestamp | null;

  /** Why the last load failed; null once one succeeds. It is tried again after a pause that grows with the failures in a row, up to the interval of the feed. */
  error: SyncRunErrorCode | null;

  /** When the loads stopped at a failure no other try mends, such as a refused password or a missing right; null while they go on. They go on once the Connection is authorized again. */
  stoppedAt: Timestamp | null;
}

/** A Warehouse feed that is turned on (ADR 0417). */
model SiteWarehouseFeedSettings {
  interval: SiteWarehouseFeedInterval;
  tables: SiteWarehouseFeedTable[];
}

/** The Warehouse feed of a Connection: the Workspace's data kept up to date in the customer's own database. */
model SiteWarehouseFeed {
  /** Null while the feed is not turned on. */
  feed: SiteWarehouseFeedSettings | null;
}

model SiteTurnOnWarehouseFeedInput {
  interval: SiteWarehouseFeedInterval;
}

@tag("Site Warehouse feeds")
namespace SiteWarehouseFeeds {
  /** The state of the Connection's Warehouse feed, for any Member */
  @segment("warehouse-feed")
  @get
  @autoRoute
  @requiresPermissions(#[])
  op get(...ResourceParameters<ConnectionResource>):
    | SiteWarehouseFeed
    | SiteErrorResponse;

  /**
   * Turn the Warehouse feed on. The whole history goes first. The database is checked before: one that
   * holds a table of the same name the feed did not make is refused and left as it is.
   */
  @action("turn-on-warehouse-feed")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op turnOn(
    ...ResourceParameters<ConnectionResource>,
    @body body: SiteTurnOnWarehouseFeedInput,
  ): SiteWarehouseFeed | SiteErrorResponse;

  /** List the Sync runs of one table of the feed, newest first: its loads of the last 30 days, for any Member */
  @segment("warehouse-feed/sync-runs")
  @get
  @autoRoute
  @requiresPermissions(#[])
  op listSyncRuns(
    ...ResourceParameters<ConnectionResource>,
    @query table: SiteWarehouseFeedTableName,
    ...PageQuery,
  ): Page<SyncRun> | SiteErrorResponse;
}
