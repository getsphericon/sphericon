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
| `river.queue.oldest_running_age`   | `s`  | `queue` | Age of the oldest running attempt              |
| `river.queue.discarded`            |      | `queue` | Jobs discarded in the last five minutes        |
| `river.periodic.last_success`      | `s`  | `kind`  | Unix time of the last successful periodic job  |

Queue depth and available age measure lag (`SphericonJobQueueBacklog`). Idle queues report zero.
A periodic job first reports a timestamp when it succeeds in this process. A retry or snooze
leaves that timestamp alone. River's own metrics, including fetch timings and attempt outcomes,
come from the otelriver plugin.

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
- `op` is `created`, `updated`, `merged` or `erased`. `origin` is who wrote: the door the write came
  through, named as the Created via of a Contact made there (`manual`, a User in the app, `api`,
  `tracker`, `import`, `event_source`, `onsite_form` or `data_source`), or `instance` (the
  Instance's own work, a Workspace's erase and a User's Contacts included), which is no Created via. An edit that changes nothing is no write, and `merged` stays at 0 until the Instance can
  merge Contacts. Applying or removing a Tag is no write of the Contact: the Tag is an edge to it,
  not one of its fields; an edit that sets the Contact's tags with its fields is an update.
- A repeat of a client event id is stored once and counted once. A call type an Event source's
  door deliberately leaves unrecorded is received and neither written nor refused, so `received`
  can exceed `written` and `refusals` together.
