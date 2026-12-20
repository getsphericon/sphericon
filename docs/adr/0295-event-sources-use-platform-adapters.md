---
status: accepted
build: [2964]
terms: [Event source]
---

# Event sources use platform adapters

> **Amended by [[0326-form-figures-identify-receipts-and-an-archived-segment-at-publish]]:** a
> Confirmation counts on its form's day, a time zone change is not re-counted, an Identify receipt
> is kept 30 days, and an Automation's Publish refuses an archived Segment it would pin anew.

Amends ADRs 0236, 0293 and 0294. Adding a customer data platform should require no app release
when an operator can install its adapter independently. Keep the Event source as the Workspace's
entry point for CDP messages. Direct business callbacks and imports still use a Connection.

## Platform boundary

Move Segment and RudderStack parsing into the integrations module. Give Event sources a distinct
Capability with the same embedded Go and remote gRPC execution options as other adapters, including
operator-supplied implementations. Discover the permanent platform ID, name, icon, setup instructions
and Capability from the manifest. Use them for the catalog, setup, diagnostics and activity monitoring.
Route POST /sources/{provider} by that ID. Preserve the segment and rudderstack paths and namespaces.

Keep one Event source per platform per Workspace. Its Key, Visitor namespace, server-only declaration
and history survive executor changes. A missing executor leaves the source unavailable. Return 503
and resume automatically when the same compatible executor returns. Switching executors still
requires explicit operator action under ADR 0293.

The app verifies the bearer Key before forwarding only the request body to the adapter. The adapter
returns ordered Track, Identify or Ignore results and reports permanent errors per item. For example,
it maps a page to Track with action `page.view`. The app controls identity, trust, consent, Visitor
binding, deduplication, Backfill, storage and HTTP responses. ADR 0236 and ADR 0258 still govern
the interpretation of accepted data.

## Delivery and replay

Require a stable platform message ID on every Track and Identify, including single requests.
A missing ID is a permanent item error. Within the Event source, a retry of a successful operation
skips its effects. Keep existing Event deduplication and remember successful Identify IDs for seven
days. After that window an Identify may apply again. A distinct Identify applies in arrival order,
even with an older timestamp. There is no ordering guarantee between requests.

Bound request size and operation count. Process synchronously in input order so a Track can see
the preceding Identify. Acknowledge only after processing. Rely on platform retries instead of
adding an intake queue.

- Record permanent refusals in Live Events and continue. Return 400 for an invalid single message
  or a wholly invalid batch. Return 2xx for accepted, deliberately ignored or mixed results once
  every item has a final outcome. The sender must consult diagnostics for individual refusals.
- Stop at the first temporary processing failure and return 5xx for the whole request. A retry
  can repeat the successful prefix, so each success must be durable together with its deduplication
  record. Preserve 401 for invalid credentials and 429 for rate limiting.
