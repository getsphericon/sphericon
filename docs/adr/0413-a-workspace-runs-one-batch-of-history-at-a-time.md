---
status: accepted
build: done
---

# A Workspace runs one batch of history at a time

Amends [[0025-rate-limiting-hybrid-store-workspace-key]] and
[[0222-the-external-api-follows-http-standards-then-stripes-practice]].

## Context

The limits of `/api` and `/mcp` count requests per Workspace. A request of `POST /events` or
`POST /contacts/batch` may carry 1000 items and counts as one, so a load of history reaches the
server's own limit long before a `429`. Two streams of batches made each other run out of time and
slowed the console, and nothing told the client to slow down.

## Decisions

- **What runs at once is limited, for batches of history only.** While a request with
  `backfill: true` runs for a Workspace, another one of the same Workspace is refused at once with
  `429`, the code `backfill_in_progress` and `Retry-After`. The two operations share the one place.
  A live batch is never refused by it and holds no place.
- **The refusal is of the whole request.** Nothing of it is recorded, the attempts of Live events
  neither, and it is not kept under an `Idempotency-Key`, so the same request is sent again.
- **`Retry-After` is 5 seconds.** Nothing tells when the running batch ends.
- **No `RateLimit` or `RateLimit-Policy` item names it.** They state a quota over a window (ADR
  0222), which this is not.
- **The number is a setting**, `SPHERICON_RATE_LIMIT_BACKFILL_BATCHES`, 1 by default; `0` turns it
  off, and so does `SPHERICON_RATE_LIMITS=false`. The count is in memory, as the flood limits are, so
  each replica has its own.

## Considered options

- **A budget of items.** It needs a number that is right for one server and one kind of item, and
  wrong after either changes. A limit on what runs at once follows the server: a faster one takes
  more batches a minute with nothing to tune. Others limit bulk work this way: Stripe allows one
  concurrent call for a customer and a meter in its Meter Events, Auth0 two import jobs for a tenant,
  HubSpot three imports, and Mautic and listmonk run one import at a time by default.
- **A queue or an import job.** The client already has the queue: it sends the next batch when the
  last one is answered.
