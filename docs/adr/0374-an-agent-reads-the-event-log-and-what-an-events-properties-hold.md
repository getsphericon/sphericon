---
status: accepted
build: done
---

# An agent reads the Event log, and what an Event's properties hold

Amends [[0132-what-an-injected-agent-could-do-is-bounded-by-origin-marks-an-egress-lock-and-review]]
(what `events:read` puts before an agent) and
[[0153-a-conditions-event-test-filters-the-events-it-counts-by-their-properties]] (a suggestion was a key alone).

## Context

Over `/api` and `/mcp` a client could record Events and list the names of their actions, and read none
back. So "did our server's orders arrive?" had no answer there, though the console has the Event log. An
agent writing a Condition over an Event's properties had to guess their keys and types, and a test of
the wrong type never holds and says nothing (ADR 0133).

## Decision

- **`GET /events` is the console's Event log**: the same read, order and filters (action, Contact,
  Broadcast, Automation), and the same default, which leaves out the opens and clicks made by software.
- **The period of the Event log is of when an Event happened** (#4247): `occurredAfter` and
  `occurredBefore`, on the console, `/api` and so `/mcp`, the time the log is ordered by and shows
  (ADR 0342). An Event loaded as history is found at the time it happened. The price: a client can no
  longer ask the API which Events were recorded since its last read. Webhook endpoints cover live
  Events, not history. A feed for that is designed from its own scenario, as
  [[0261-export-streams-are-removed]] says of the Export streams.
- **A row is a summary.** The properties, the addresses and the subject are in `GET /events/{eventId}`: an
  order's lines on each of 25 rows would fill an agent's context.
- **`GET /events/properties` says what an action's properties hold**, from its last 50 Events: each
  top-level key, the types its values had, how many of the Events have it, and up to five common values.
  The types are named as the tests of a Condition are. It stays a hint: no catalogue is kept (ADR 0153).
- **A value is an example when at least two of those Events share it.** So `paid` is shown, and an order's
  number or a person's address seldom is. This keeps the answer useful, and it is no protection of personal
  data: the scope is.
- **`events:read` opens all three**, with no scope of its own for the values. The consent screen warns of
  personal data beside it, as beside `contacts:read` and `messages:read`.
- **What the sender of an Event wrote is marked as untrusted**: its action, subject, properties, their keys
  and their values (ADR 0132).

## Considered options

- **Properties in every row.** One call fewer for one Event, and a much longer answer for a page of them.
- **A period by when an Event was recorded** (`createdAt`). "Last week" would list the history loaded in
  it, and a month before the load would be empty. It also reads many more rows where it disagrees with
  the order.
- **Keys inside lists and objects.** One Event read whole shows them.
- **The System events' properties from the contract** (ADR 0301), known before the first Event. The last
  Events answer for them as for any other action.

## Consequences

- A connection or a token that already has `events:read` reads the Events from this release on. It was
  granted when the scope opened only the names of actions.
- The console's key picker takes its keys from the same read.
