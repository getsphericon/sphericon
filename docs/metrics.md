# Metrics

The Instance exports these metrics on its OpenTelemetry meter provider, over OTLP when
`OTEL_CONFIG_FILE` is set ([configuration](configuration.md)) and on the Prometheus listener. Over the
Prometheus listener a name reads with underscores and, for a counter, `_total`:
`ingest_events_received_total`.

## Job queue

| Metric                             | Unit | Labels  | Meaning                                        |
| ---------------------------------- | ---- | ------- | ---------------------------------------------- |
| `river.queue.oldest_available_age` | `s`  | `queue` | Age of the oldest job that is available to run |
| `river.queue.depth`                |      | `queue` | Jobs that are available to run now             |

They are the lag an operator alerts on (`SphericonJobQueueBacklog`). River's own metrics, the fetch
timings included, come from the otelriver plugin.

## Intake (ADR 0260)

The Instance counts what its intake does, so an operator can tell from metrics alone whether data
arrives, is refused and is stored. Each series starts at 0 for every label combination, so a quiet
Instance reports zeros, not missing series. No label names a Workspace, an Event source or a
Contact (ADR 0018).

| Counter                  | Unit        | Labels                          | Counted when                                                                    |
| ------------------------ | ----------- | ------------------------------- | ------------------------------------------------------------------------------- |
| `ingest.events.received` | `{event}`   | `channel`, `platform`           | An Event or Identify is read off a call, before any check                       |
| `ingest.events.written`  | `{event}`   | `channel`, `platform`           | It is stored (a Backfill included), once its transaction committed              |
| `ingest.refusals`        | `{event}`   | `channel`, `platform`, `reason` | It is refused, with the refusal's reason                                        |
| `contacts.writes`        | `{contact}` | `op`, `origin`                  | A Contact is created, updated, merged or erased, once its transaction committed |

- `channel` is `source` (an Event source), `api` (the external API) or `tracker`. `platform` is the
  Event source's platform (`segment`, `rudderstack`), `none` on the other channels.
- `reason` is `reserved_action`, `rejected` (the platform refuses the Event itself), `invalid` (the
  call is outside the contract: a batch over its limit, a field of the wrong shape, a body over its
  cap or one that is no JSON, refused before any module reads it too) or `failed` (the Instance could
  not store it). A rolled-back write counts as refused `failed` and never as written.
- `op` is `created`, `updated`, `merged` or `erased`. `origin` is the Contact source of the door the
  write came through: `manual` (the console), `api`, `tracker`, `import`, `event_source` or
  `instance` (the Instance's own work, a Workspace's erase and a User's Internal Contacts
  included). An edit that changes nothing is no write, and `merged` stays at 0 until the Instance can
  merge Contacts. Applying or removing a Tag is no write of the Contact: the Tag is an edge to it,
  not one of its fields; an edit that sets the Contact's tags with its fields is an update.
- A repeat of a client event id is stored once and counted once. A call type an Event source's
  door deliberately leaves unrecorded is received and neither written nor refused, so `received`
  can exceed `written` and `refusals` together.

## Analytics store (ADR 0347)

The app counts how each ask of the Analytics store ended, and the store, a process of its own, exports
how far behind it is and what it holds. The store serves its metrics on the opt-in listener of its own
`SPHERICON_METRICS_ADDR` and reads `OTEL_CONFIG_FILE` like the app. No label names a Workspace
(ADR 0018): the lag is the least recently read Workspace's, and one Workspace's state is
`GET /v1/workspaces/{id}` on the store's API.

App:

| Counter                     | Labels   | Counted when                                                                        |
| --------------------------- | -------- | ----------------------------------------------------------------------------------- |
| `analytics_store.answers`   |          | The store answered the Event tests of a read                                        |
| `analytics_store.fallbacks` | `reason` | The read went to Postgres, which answers exactly, slower, for the reason it carries |

- `reason` is `loading` (the Workspace's history is not loaded yet), `standby` (the store waits for
  the writer's lock), `unsupported` (a test the store does not answer yet), `unreachable`, `timeout`
  (past `SPHERICON_ANALYTICS_STORE_TIMEOUT`), `behind` (older than `SPHERICON_ANALYTICS_STORE_LAG`) or
  `error`. An Instance without the license or the store's address makes no ask, and counts none.

Store:

| Metric                              | Type      | Unit | Meaning                                                             |
| ----------------------------------- | --------- | ---- | ------------------------------------------------------------------- |
| `analytics_store.watermark.age`     | gauge     | `s`  | How far behind Postgres the least recently read loaded Workspace is |
| `analytics_store.workspaces.loaded` | gauge     |      | Workspaces loaded and answered                                      |
| `analytics_store.pass.duration`     | histogram | `s`  | One pass of the loader: the loaded Workspaces, or a first load      |
| `analytics_store.rows.loaded`       | counter   |      | Rows loaded from Postgres into the files                            |
| `analytics_store.rewrites`          | counter   |      | Files rewritten to take deleted rows off the disk (starts at 0)     |
| `analytics_store.rebuilds`          | counter   |      | Files deleted and loaded again from Postgres                        |
| `analytics_store.files.open`        | gauge     |      | Workspace files attached to DuckDB                                  |
| `analytics_store.memory`            | gauge     | `By` | Memory DuckDB holds                                                 |

They are what the example rules `SphericonAnalyticsStoreBehind` and `SphericonAnalyticsStoreFallingBack`
alert on. Over the Prometheus listener the duration reads `analytics_store_pass_duration_seconds` and
the age `analytics_store_watermark_age_seconds`.
