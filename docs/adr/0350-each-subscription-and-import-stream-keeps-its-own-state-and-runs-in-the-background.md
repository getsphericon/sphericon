---
build: [3577, 3582, 3583, 3584, 3585, 3586, 3587, 3588]
terms: [Sync run]
---

# Each subscription and Import stream keeps its own state and runs in the background

Builds on [[0294-direct-business-events-and-imports-share-a-connection]] and
[[0336-data-sources-receive-events-independently-of-imports]] (where the state is kept and what drives an
import).

## Context

ADR 0336 has the app own subscriptions, checkpoints and schedules, and leaves the adapter without
state. Kept as shared fields of the Connection, that state would have independent work rewrite the same
row as an edit of the account does. An import that moves one page per request runs only while a
console page stays open or an API client keeps calling. And a Member has to see when a run started and why it failed.

## Decisions

- **One row for each subscription and each Import stream of a Connection.** It holds its settings, its state and its
  position, and a subscription its own key (`callback_key`, kept like an Integration's `ingest_key`: it names the
  Connection, and the adapter's signature is what authenticates), the settings its service made and the parameters
  it was asked for ([[0388-a-topic-subscription-keeps-what-its-service-made-and-is-applied-again]]). The Connection
  keeps its name, authorization, settings version and limits.
- **One change of a subscription runs at a time.** The app asks the service with no transaction open, so a
  slow service holds no connection to the database and no lock. A second change of the same
  subscription is refused until the first is answered, or for a minute when its process stopped.
- **An import is background work of the app.** The adapter still returns one page per call. The app
  commits each page with its position, continues after a restart, and queues the rest when a job
  reaches its time limit. The console and the APIs start, pause and resume an import and show its
  progress.
- **The app reads changes again on a schedule.** Webhooks can be lost, so every stream whose adapter
  can read the changes of a period is reconciled, whatever its records are. A reconciliation reads its
  window to the end, within the limits of ADR 0351. The manifest gives the default interval. A stream
  without such a read is imported again by a Member. A change of a stream's settings begins its window
  anew, so a page read under the old settings never moves the position of the new ones.
- **Each run is recorded.** A Sync run keeps its start, end, result, counts and a safe error code for 30
  days after it ends, as a receipt does ([[0215-facts-are-kept-and-a-visitor-nobody-identified-is-forgotten]]). It holds no
  credentials, and of the imported data only the id of a record it skipped.
  - An import's run lasts from a start to the import's end: its jobs, pauses and retries are that run,
    and a resume of a failed import goes on in it. A new start or changed settings stop it.
  - A reconciliation's run lasts until its window is read whole or a read fails. The failed run then
    covers every retry until a read succeeds and begins the next. Of the reconciliations in a row that
    found nothing only the newest is kept, so that a quiet stream does not pile up a run every few
    minutes.
  - The error code is a closed set of the app's own, each saying whether to retry, authorize again or
    wait.

### What a record writes

- **A value the source gives replaces the stored one** ([[0072-identify-writes-a-contacts-core-attributes]]). An order
  is compared with what is known of it instead
  ([[0386-a-stores-order-report-is-compared-with-what-is-known-of-the-order]]).
- **What happened before the stream's first import began arrives as Backfill**, and what happened after it is live in a
  stream that is reconciled. An import started again does not move that moment
  ([[0399-what-a-stream-reads-after-its-connection-is-live-and-a-phone-names-a-person]]).
- **The store's own record of an email subscription is an `imported` Confirmation**
  ([[0339-a-business-event-is-about-one-person-and-creates-a-contact-as-a-claim]]), in an import and in a
  reconciliation alike. Neither changes a Suppression. There is no setting for it: the consent is the customer's and
  not the Member's who starts an import.
- **A customer who unsubscribed in the store is opted out of all marketing email**, in both. The adapter
  says so only where the store tells it from a customer who never answered. It is an Unsubscribe of
  `everything` with `via: imported`, ordered by the time the store gives, or by the time of the read
  when it gives none ([[0154-consent-observations-apply-in-the-order-they-occurred]]). It stands when the
  rest of the customer's record is refused, as in the CSV import
  ([[0138-contacts-come-in-by-a-mapped-csv-import-and-leave-by-a-streamed-csv-export]]).
- **A store never lifts an Unsubscribe.** A subscription ticked again in the store changes nothing: only
  the person returns, by the ways the app gives them. The app writes nothing back to the store.
- **A record the app refuses is skipped and counted.** Otherwise one order without a currency would stop the
  import of the whole store, and each retry would meet it again. The run keeps the id the service gives the
  last skipped record, and which part of it was refused, from a closed set: the text of a refusal can
  carry the customer's data. A fault that another try can pass still fails the page.
- **A record the adapter cannot return is skipped too.** An adapter names it: one that lacks a value the record
  needs, or one the contract has no place for, such as an amount in points. Failing the page for it
  would stop the whole stream at that record. The last skipped record keeps one shape for both, its
  id at the service (empty when the service gives none) and a reason from the app's closed set.
  A page of skipped records only is committed with its position.
- **No number of skipped records stops a run.** The counts show it, and a threshold is one more rule to
  explain.

## Considered options

- **A reconciliation that records no subscription**, because no Member started it. We did this and dropped it: a
  customer who subscribed after the import stayed out of reach until someone imported again.
