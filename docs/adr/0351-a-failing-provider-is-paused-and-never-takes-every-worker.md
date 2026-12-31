---
build: [3577, 3589, 3590, 3591, 3928, 4092]
---

# A failing Provider is paused and never takes every worker

## Context

A send through an adapter ([[0293-one-provider-implementation-runs-embedded-or-over-grpc]]) has 15 seconds. A replica
allows 2 calls at once to an account, and ten workers of a replica sent its Broadcasts. A Provider that hung
could therefore hold every one of them once five accounts sent through it. Nothing stopped calls to a Provider
that kept failing. The gRPC client had no load balancing set up, so a replica of the app stayed with one address
of a remote executor however many copies ran.

## Decisions

- **Repeated failures pause the calls.** A circuit breaker for each Provider and one for each account opens
  after a series of timeouts or unavailable answers, then lets single calls through to test the recovery. A
  refusal of one message or a throttle does not count, and an answered check does not clear a series of failures
  of other calls. Work is deferred while it is open, never failed. The Deferral has a cause of its own, the
  provider does not answer: it is not a provider that asks to slow down. It lasts what is left of the pause,
  whatever the backlog, since the pause ends for every send at once, and gives back the slot the send took
  ([[0409-the-connections-bucket-alone-sets-the-pace-of-a-send]]). A pause that lasts is told to the Owners
  ([[0327-a-connection-owns-its-accounts-standing-and-its-provider-limit]]). A pause says whether the provider
  was silent or the executor could not be reached: both open the breaker, and only the first is told.
- **An account that is a server of the customer's own pauses alone**, as one that takes a Warehouse feed
  ([[0417-a-warehouse-feed-writes-a-workspaces-data-into-the-customers-own-database]]). Its silence says nothing
  of the Provider's other accounts and never pauses the Provider. An executor that cannot be reached still does.
- **An Unconfirmed send is still never repeated**, by the breaker or by the transport (ADR 0245).
- **A send no copy of a remote executor took waits.** A call of which gRPC wrote no header to any
  connection reached no server, so its send is held back like one the router did not hand over. So is the send
  an executor of another contract refused, which it does before it runs anything
  ([[0293-one-provider-implementation-runs-embedded-or-over-grpc]]). Once a header was written, any other
  error leaves the outcome unknown, whatever the status code says.
- **A Provider's calls take at most half of the workers that call Providers**, by default. The operator can
  change the share. The limit per account stays. The share does not hold in the queue of the Warehouse feeds,
  which is theirs alone. Requests, which no worker makes, have a bound of their own: 16 calls at once to a
  Provider on a replica.
- **A send that finds no call free at its account waits for one in its worker, only while the account
  answers**: one with a send the service answered in the last 10 seconds. It waits a second at most,
  also beyond the share, passes the breakers again when a call ends, so it never goes to an account
  paused while it waited, and the wait ends with the job's context. A timeout, an unavailable service
  and a send with an unknown outcome are no answer, and neither is what a check or another operation
  hears. Every other account's send is put off at once, so a service that hangs holds no more workers
  than its share once it has answered no send for that long. The window is twice the poll of a job
  client that listens, so that the gap between two polls does not read as silence. A request of a
  person or of the API does not wait, and neither does another operation: a check, a read, a quota
  lookup or the answer to a Telegram button is put off as before.
- **A send that found no place is retried after 350 ms** and some jitter
  ([[0409-the-connections-bucket-alone-sets-the-pace-of-a-send]]), **whatever the backlog.** A place frees
  whenever a call ends, so the sends ahead are not waited for as they are for a spent rate limit. A provider's
  own throttle waits as long as the service asks, from 30 seconds to 6 hours
  ([[0408-a-provider-says-why-it-did-not-answer-and-how-long-to-wait]]).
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

The sends of an account are due together. Refused at once, they go to sleep, and a place that frees then stands
empty until the job client looks again: a snooze shorter than the scheduler's interval is told to no one and is
found by the next poll, 5 seconds apart when this was measured. Measured on one replica, an account answering in
200 ms, where two calls at once allow 10 sends a second: 331 recipients went at 1.2 a second with 5.8 tries
each, and at 7.8 with 0.2 tries each once sends waited; 1031 recipients went at 9.1. Waiting inside the share
alone reached 4.8, and a retry time worked out from how fast places free, 2.0.

Waiting is for an account that answers sends, and not one that has only answered its check: a Broadcast follows
the check of its connection by seconds, its sends are taken in the order of the recipients, and those of one
hanging account then held all ten workers of the time a second at a time. Five Broadcasts through five such
accounts did not all have their calls under way within 10 seconds.

### What it costs

- **An account's workers are held while it answers.** Its backlog does not hold up the queue: only a few jobs of
  an account are queued at a time ([[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]]).
- **A full share turns away the healthy accounts of the Provider too.** It does so whether the calls
  that fill it are of a service that hangs or of other healthy accounts: such a send is put off at once.
- **A Hold or a cancel that lands while a send waits for a place does not stop that send**: the checks were made
  and the hand-over recorded before the wait. One that lands while a send waits for its slot under the Provider
  limit does stop it (ADR 0409).
- **A process that dies while a send waits for a place leaves it Unconfirmed** though it never left, because the
  hand-over is recorded before the wait
  ([[0245-a-send-goes-out-at-most-once-and-an-unanswered-one-is-unconfirmed]], which still holds: a marked claim
  is never resent). At most as many messages as the queue has workers beyond the two calls. A cancelled attempt,
  as of a shutdown, is not among them: it clears the mark and drops its claim.
- **An Automation step that waits for a place keeps its transaction open**, a database connection, for that
  second.
- A service that starts to hang has its sends wait, beyond its share too, for 10 seconds after its last answer
  to one. And every send that found no place comes back about every poll, so the queued sends of a hanging
  Provider are tried again and again, ahead of or among the jobs of others, until its breaker pauses it. In the
  test of five hanging accounts beside a healthy one that cost about a second and a half, against a retry that
  sleeps by the backlog, which sends a healthy account's own backlog at half the rate.
