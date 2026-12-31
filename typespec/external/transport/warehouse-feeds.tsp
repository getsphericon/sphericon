namespace Sphericon;

/** How often a Warehouse feed loads its tables. */
enum WarehouseFeedInterval {
  every30Minutes: "30m",
  every1Hour: "1h",
  every3Hours: "3h",
  every6Hours: "6h",
  every12Hours: "12h",
  every24Hours: "24h",
}

/** A table of a Warehouse feed, by the name it has in the customer's database. */
enum WarehouseFeedTableName {
  events,
  contacts,
  tags,
  orders,
  order_movements,
  broadcasts,
  automations,
  ad_spend,
}

/** How far a table has come: `first` until the whole history is in it, then `following`. `again` while everything is loaded into a new table that then takes the place of this one: until then this one stays as it was, or is absent if it was dropped. */
enum WarehouseFeedLoadState {
  first,
  following,
  again,
}

/** Why a table is loaded anew: it stood still for longer than deletions are remembered, the Instance's own database was moved to another server or restored from a backup, the table was dropped from the customer's database, somebody asked for it, or a new version of the app writes columns that the rows sent before lack. */
enum WarehouseFeedStartOverReason {
  stood_still,
  database_moved,
  table_missing,
  by_hand,
  columns_gained,
}

/** Whether a Warehouse feed loads: `paused` when a Member paused it, and while its Connection is paused. */
enum WarehouseFeedState {
  running,
  paused,
}

/** One table of a Warehouse feed. Each is loaded on its own, so one that fails does not stop the others. */
@example(exampleWarehouseFeedTable)
model WarehouseFeedTable {
  name: WarehouseFeedTableName;
  state: WarehouseFeedLoadState;

  /** Why everything is loaded again; null unless the state is `again`. */
  startOverReason: WarehouseFeedStartOverReason | null;

  /** The table has everything written up to this time; null until the first load ends. */
  lastLoadedAt: Timestamp | null;

  /** When the load of the interval goes on or the next one starts, or a failed one is tried again; null for a table that stopped. A load asked for does not move it. */
  nextLoadAt: Timestamp | null;

  /** Why the last load failed; null once one succeeds. It is tried again after a pause that grows with the failures in a row, up to the interval of the feed. */
  error: SyncRunErrorCode | null;

  /** When the loads stopped at a failure no other try mends, such as a refused password or a missing right; null while they go on. They go on once the Connection is authorized again. */
  stoppedAt: Timestamp | null;
}

const exampleWarehouseFeedTable = #{
  name: WarehouseFeedTableName.events,
  state: WarehouseFeedLoadState.following,
  startOverReason: null,
  lastLoadedAt: "2026-01-02T09:00:00Z",
  nextLoadAt: "2026-01-02T12:00:00Z",
  error: null,
  stoppedAt: null,
};

const exampleWarehouseFeedSettings = #{
  state: WarehouseFeedState.running,
  loading: false,
  interval: WarehouseFeedInterval.every3Hours,
  tables: #[exampleWarehouseFeedTable],
};

/** A Warehouse feed that is turned on (ADR 0417). */
@example(exampleWarehouseFeedSettings)
model WarehouseFeedSettings {
  state: WarehouseFeedState;

  /** Whether a load is under way, about to start or put off for a while. */
  loading: boolean;

  interval: WarehouseFeedInterval;
  tables: WarehouseFeedTable[];
}

/** The Warehouse feed of a Connection: the Workspace's data kept up to date in the customer's own database. */
@example(#{ feed: exampleWarehouseFeedSettings })
model WarehouseFeed {
  /** Null while the feed is not turned on. */
  feed: WarehouseFeedSettings | null;
}

@example(#{ interval: WarehouseFeedInterval.every3Hours })
model TurnOnWarehouseFeedInput {
  interval: WarehouseFeedInterval;
}

@example(#{ interval: WarehouseFeedInterval.every30Minutes })
model UpdateWarehouseFeedInput {
  interval: WarehouseFeedInterval;
}
