---
status: accepted
build: [3577, 3582, 3583, 3584, 3585, 3586, 3587, 3588]
terms: [Sync run]
---

# Each subscription and Import stream keeps its own state and runs in the background

Amends [[0294-direct-business-events-and-imports-share-a-connection]] and
[[0336-data-sources-receive-events-independently-of-imports]] (where the state is kept and what
drives an import).

## Context

ADR 0336 has the app own subscriptions, checkpoints and schedules, and leaves the adapter without
state. Today that state is shared fields of the Connection: the streams are one JSON value, their
reconciliation another, and all subscriptions one encrypted value. Independent work rewrites the same
row as an edit of the account does. An import moves one page per request, so it runs only while a
console page stays open or an API client keeps calling. A reconciliation reads one page a minute per
stream, whatever is left of its window. Nothing records when a run started or why it failed.

## Decisions

- **One row for each subscription and each Import stream of a Connection.** It holds its settings, its
  state and its position, and a subscription its own sealed key. The Connection keeps its name,
  authorization, settings version and limits.
- **One change of a subscription runs at a time.** The app asks the service with no transaction open, so a
  slow service holds no connection to the database and no lock. A second change of the same
  subscription is refused until the first is answered, or for a minute when its process stopped.
- **An import is background work of the app.** The adapter still returns one page per call. The app
  commits each page with its position, continues after a restart, and queues the rest when a job
  reaches its time limit. The console and the APIs start, pause and resume an import and show its
  progress. The operations that run one page leave both APIs.
- **The app reads changes again on a schedule.** Webhooks can be lost, so every stream whose adapter
  can read the changes of a period is reconciled, whatever its records are. A reconciliation reads its
  window to the end, within the limits of ADR 0351. The manifest gives the default interval. A stream
  without such a read is imported again by a Member. A change of a stream's settings begins its window
  anew, so a page read under the old settings never moves the position of the new ones.
- **Each run is recorded.** A Sync run keeps its start, end, result, counts and a safe error code for 30
  days after it ends, as a receipt does ([[0215-facts-are-never-deleted-by-age]]). It holds no
  imported data and no credentials.
  - An import's run lasts from a start to the import's end: its jobs, pauses and retries are that run,
    and a resume of a failed import goes on in it. A new start or changed settings stop it.
  - A reconciliation's run lasts until its window is read whole or a read fails. The failed run then
    covers every retry until a read succeeds and begins the next. Of the reconciliations in a row that
    found nothing only the newest is kept, so that a quiet stream does not pile up a run every few
    minutes.
  - The error code is a closed set of the app's own, each saying whether to retry, authorize again or
    wait.

What a record writes is unchanged: a value the source gives replaces the stored one
([[0072-identify-writes-a-contacts-core-attributes]]), and history arrives as Backfill. The store's own
record of an email subscription is an `imported` Confirmation when a Member started the import
([[0339-a-business-event-is-about-one-person-and-creates-a-contact-as-a-claim]]). A reconciliation runs
on its own and records no consent. Neither changes a Suppression.

## Consequences

The tables change before 1.0, while a migration need not carry the old state over (ADR 0200). An
import in progress then starts again.
