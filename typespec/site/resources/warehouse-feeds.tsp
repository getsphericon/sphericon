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
  ad_spend,
}

/** How far a table has come: `first` until the whole history is in it, then `following`. `again` while the whole history is loaded into a new table beside it, which takes its place once it is full. One that was dropped is absent until then. */
enum SiteWarehouseFeedLoadState {
  first,
  following,
  again,
}

/** Why a table is loaded anew: it stood still for longer than deletions are remembered, the Instance's own database was moved to another server or restored from a backup, the table was dropped from the customer's database, a Member asked for it, or a new version of the app writes columns that the rows sent before lack. */
enum SiteWarehouseFeedStartOverReason {
  stood_still,
  database_moved,
  table_missing,
  by_hand,
  columns_gained,
}

/** Whether a Warehouse feed loads: `paused` when a Member paused it, and while its Connection is paused. */
enum SiteWarehouseFeedState {
  running,
  paused,
}

/** One table of a Warehouse feed. Each is loaded on its own, so one that fails does not stop the others. */
model SiteWarehouseFeedTable {
  name: SiteWarehouseFeedTableName;
  state: SiteWarehouseFeedLoadState;

  /** Why everything is loaded again; null unless the state is `again`. */
  startOverReason: SiteWarehouseFeedStartOverReason | null;

  /** How many rows went so far while the whole history is loaded; null for a table that follows. */
  rowsSent: int64 | null;

  /** The table has everything written up to this time; null until the first load ends. */
  lastLoadedAt: Timestamp | null;

  /** When the load of the interval goes on or the next one starts, or a failed one is tried again; null for a table that stopped. A load a Member asked for does not move it. */
  nextLoadAt: Timestamp | null;

  /** By when the call to the database that has gone unanswered for over a minute is given up, so that the next one starts; null while there is none. That of a process that was killed is one too. */
  awaitsAnswerUntil: Timestamp | null;

  /** Why the last load failed; null once one succeeds. It is tried again after a pause that grows with the failures in a row, up to the interval of the feed. */
  error: SyncRunErrorCode | null;

  /** When the loads stopped at a failure no other try mends, such as a refused password or a missing right; null while they go on. They go on once the Connection is authorized again. */
  stoppedAt: Timestamp | null;
}

/** A Warehouse feed that is turned on (ADR 0417). */
model SiteWarehouseFeedSettings {
  state: SiteWarehouseFeedState;

  /** Whether a load is under way, about to start or put off for a while. */
  loading: boolean;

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

model SiteUpdateWarehouseFeedInput {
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
   * holds a table of the same name the feed did not make is refused and left as it is. A feed that was
   * turned off loads everything once more into its own tables, without what was deleted here meanwhile. After
   * about a month that is no longer known, and it starts over in new ones, which needs room for a second copy.
   */
  @action("warehouse-feed/turn-on")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op turnOn(
    ...ResourceParameters<ConnectionResource>,
    @body body: SiteTurnOnWarehouseFeedInput,
  ): SiteWarehouseFeed | SiteErrorResponse;

  /**
   * Change how often the tables are loaded.
   */
  @segment("warehouse-feed")
  @put
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op update(
    ...ResourceParameters<ConnectionResource>,
    @body body: SiteUpdateWarehouseFeedInput,
  ): SiteWarehouseFeed | SiteErrorResponse;

  /**
   * Load what changed now, beside the interval, which stays as it is. A load under way is
   * followed by another. Refused while the feed or its Connection is paused.
   */
  @action("warehouse-feed/load")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op load(...ResourceParameters<ConnectionResource>):
    | SiteWarehouseFeed
    | SiteErrorResponse;

  /**
   * Load nothing until resumed. The call under way is carried out, and the position is kept. Pausing a
   * paused feed changes nothing.
   */
  @action("warehouse-feed/pause")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op pause(...ResourceParameters<ConnectionResource>):
    | SiteWarehouseFeed
    | SiteErrorResponse;

  /**
   * Go on from where the paused feed was, with nothing left out. Resuming one that runs changes nothing.
   * Refused while its Connection is paused.
   */
  @action("warehouse-feed/resume")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op resume(...ResourceParameters<ConnectionResource>):
    | SiteWarehouseFeed
    | SiteErrorResponse;

  /**
   * End the feed. Its tables stay in the customer's database as they are, and no Erasure reaches them
   * any more.
   */
  @action("warehouse-feed/turn-off")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op turnOff(...ResourceParameters<ConnectionResource>):
    | SiteWarehouseFeed
    | SiteErrorResponse;

  /**
   * Load every table of the feed again from the start. Each goes into a new table beside the present one, which
   * stays readable until the new one is full and takes its place. The database needs room for both. Refused while the feed or its
   * Connection is paused.
   */
  @action("warehouse-feed/start-over")
  @post
  @autoRoute
  @requiresPermissions(#[Permission.integrationsManage])
  op startOver(...ResourceParameters<ConnectionResource>):
    | SiteWarehouseFeed
    | SiteErrorResponse;

  /** List the Sync runs of one table of the feed, newest first: its loads of the last 30 days, for any Member */
  @segment("warehouse-feed/sync-runs")
  @list
  @get
  @autoRoute
  @requiresPermissions(#[])
  op listSyncRuns(
    ...ResourceParameters<ConnectionResource>,
    @query table: SiteWarehouseFeedTableName,
    ...PageQuery,
  ): Page<SyncRun> | SiteErrorResponse;
}
