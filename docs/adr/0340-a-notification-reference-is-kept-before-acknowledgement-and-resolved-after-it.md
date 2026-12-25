---
status: accepted
build: [3463]
---

# A Notification reference is kept before acknowledgement and resolved after it

Amends [[0294-direct-business-events-and-imports-share-a-connection]] and
[[0336-data-sources-receive-events-independently-of-imports]], which deferred notifications that
need a second read.

## Context

Data sources accept events from any service that produces them. Several of them, billing services
and CRMs among them, send only a pointer: the id and type of an occurrence or of the object it
changed, with no usable facts. They answer within a few seconds or retry, deliver at least once
and in no guaranteed order. The adapter call that verifies a callback has a budget of a few
seconds and no access token to read with.

## Decision

- **Keep, acknowledge, then read.** A verified Notification reference is durably kept and
  acknowledged, as verified facts are under ADR 0294. A job of the app later asks the adapter to
  resolve it with the Connection's access, and the adapter returns the same ordered results a
  delivery with full facts would. Reading before acknowledging was rejected: an outage or a rate
  limit of the service would become a failed delivery of ours, and its retries would spend the
  read quota.
- **The service's time, liveness by arrival.** The Event takes the time the service gives the
  occurrence, never the time of the read. Whether it is live or history is judged by when the
  reference arrived, so a slow read or a service outage does not turn a live occurrence into a
  Backfill.
- **The stored occurrence first.** Where the service keeps the occurrence as it happened, the
  adapter reads that. Otherwise it reads the object as it stands, and the result says its
  properties are as of the read.
- **Failures.** A reference to an object that no longer exists, or that the account may no
  longer read, ends ignored with its reason and creates no Contact. A temporary failure is
  retried with backoff and is then kept, shown and settled as ADR 0324 keeps a failed delivery; a
  paused Connection keeps what arrives. Where the service offers a log of its occurrences, a
  reconciliation stream recovers what was missed.
- **What the callback alone said is kept sealed.** A reference may carry facts that a later read cannot tell,
  and the person they are about. The app does not read the facts. It seals both with its encryption key, bound
  to the delivery, apart from the rest of the reference, and opens them only to give the adapter the reference
  as it sent it. They go once the reference is resolved, or with the delivery when it settles. Of the person it
  keeps the digests an Erasure finds the delivery by
  ([[0337-an-erasure-removes-the-customer-from-an-unsettled-store-order-delivery]]), never the address or the
  number. Keeping them in clear beside the other unsettled facts was rejected: they are whatever a service's
  callback says, which the app cannot search or redact.
