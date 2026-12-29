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

  /** When the table last had everything there was; null until the first load ends. */
  lastLoadedAt: Timestamp | null;

  /** When the load goes on or the next one starts. */
  nextLoadAt: Timestamp;

  /** Why the last load failed; null once one succeeds. It is tried again at `nextLoadAt`. */
  error: SyncRunErrorCode | null;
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
}
