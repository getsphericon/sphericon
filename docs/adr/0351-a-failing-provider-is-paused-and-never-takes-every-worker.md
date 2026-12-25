---
status: accepted
build: [3577, 3589, 3590, 3591, 3928]
---

# A failing Provider is paused and never takes every worker

Amends [[0293-one-provider-implementation-runs-embedded-or-over-grpc]] (bounded concurrency and
isolated queues) and [[0023-send-rate-limit-per-integration]] (the wait of a send that found no place).

## Context

A call to an adapter has 15 seconds. A replica allows 16 calls at once to a Provider and 2 to an
account, while ten workers of a replica send its Broadcasts. A Provider that hangs can therefore hold
every one of them once five accounts send through it. Nothing stops calls to a Provider that keeps
failing. The gRPC client has no load balancing set up, so a replica of the app stays with one address
of a remote executor however many copies run.

## Decisions

- **Repeated failures pause the calls.** A circuit breaker for each Provider and one for each account
  opens after a series of timeouts or unavailable answers, then lets single calls through to test the
  recovery. A refusal of one message or a throttle does not count, and an answered check does not clear a series
  of failures of other calls. Work is deferred while it is open,
  never failed.
- **An Unconfirmed send is still never repeated**, by the breaker or by the transport (ADR 0245).
- **A send no copy of a remote executor took waits.** A call of which gRPC wrote no header to any
  connection reached no server, so its send is held back like one the router did not hand over. Once a
  header was written the outcome is unknown, whatever the status code says.
- **A Provider's calls take at most half of the workers that call Providers**, by default. The
  operator can change the share. The limit per account stays.
- **A send that finds no call free at its account waits for one in its worker**, a second at most,
  also beyond the share. It passes the breakers again when a call ends, so it never goes to an account
  paused while it waited, and the wait ends with the job's context. A request of a person or of the
  API does not wait, and neither does another operation: a check, a read or a quota lookup is put off
  as before.
- **Only an account that answers has sends waiting beyond the share**: one with a call the service
  answered in the last 10 seconds. A timeout, an unavailable service and a send with an unknown outcome
  are no answer. Every other account's waiting sends count in the share, so a service that hangs holds
  no more than its share once it has answered nothing for that long. The window is twice the poll of a job
  client that listens, so that the gap between two polls does not read as silence.
- **A send that found no place is retried after about a second, whatever the backlog.** A place frees
  whenever a call ends, so the sends ahead are not waited for as they are for a spent rate limit. A
  spent Provider limit, a Send cap and a provider's own throttle wait as before.
- **Calls are spread over the copies of a remote executor.** The client uses gRPC's `round_robin` and
  its standard health check, which the executor already serves. Automatic retries stay off.
- **The client pings every copy** every 10 seconds, so that one whose machine is lost without closing
  its connections gets no more calls after 15. The executor allows such pings.
- **The Instance's own mail has the breaker too**, in a state of its own: the operator
  names its executor outside the routes. It has one account, which may take every worker while its
  service answers.
- **The reads of Import streams have a queue of their own.** Several slow Providers can still take all of
  its workers between them, and then hold up each other's imports but no Automation.
- **One executor serves a Provider for the whole Instance**, as in ADR 0293. A new adapter version is
  not rolled out to some Workspaces first: ADR 0349 already limits a fault to one Connection and keeps
  the way back open.

Except for the spreading of calls, all of this applies equally to an embedded adapter. A breaker's state is in
the memory of each replica. What the provider says about the account stays with the Connection
([[0327-a-connection-owns-its-accounts-standing-and-its-provider-limit]]).

## Why a send waits in its worker

Every recipient of an unpaced Broadcast is due at once. Refused at once, the workers beyond the share
put the whole backlog to sleep, and a place that freed then stood empty until the job client looked
again: a snooze shorter than the scheduler's interval is told to no one and is found by the 5-second
poll. Measured on one replica, an account answering in 200 ms, where two calls at once allow 10 sends a
second: 331 recipients went at 1.2 a second with 5.8 tries each, and at 7.8 with 0.2 tries each once
sends waited; 1031 recipients went at 9.1. Waiting inside the share alone reached 4.8, and a
retry time worked out from how fast places free, 2.0.

Waiting beyond the share costs a bounded hold on the other Providers: the workers of a queue can all be
on one answering account for up to a second at a time. A service that starts to hang keeps those beyond
its share for 10 seconds after its last answer. And the
sends a full share refuses now come back about every poll, so a long backlog of a hanging Provider is
tried again and again, ahead of or among the jobs of others, until its breaker pauses it.
