---
status: accepted
build: [3577, 3589, 3590, 3591]
---

# A failing Provider is paused and never takes every worker

Amends [[0293-one-provider-implementation-runs-embedded-or-over-grpc]] (bounded concurrency and
isolated queues).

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
- **A Provider takes at most half of the workers that call Providers**, by default. The operator can
  change the share. The limit per account stays.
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
