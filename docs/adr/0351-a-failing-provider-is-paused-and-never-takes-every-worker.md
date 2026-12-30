---
status: accepted
build: [3577, 3589, 3590, 3591, 3928, 4092]
---

# A failing Provider is paused and never takes every worker

> **Amended by [[0409-the-connections-bucket-alone-sets-the-pace-of-a-send]]:** a send also waits in its worker for a slot under the Provider limit,
> the Broadcasts queue has 50 workers and polls every half second, Automation Steps that send have a queue of 8 workers,
> and a send that found no place is retried after 350 ms, not about a second.

> **Amended by [[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]]:** the queue holds a few recipient jobs of each account, so one
> account's backlog no longer holds up the queue.

> **Amended by [[0408-a-provider-says-why-it-did-not-answer-and-how-long-to-wait]]:** a throttled call
> waits as long as the service asks, from 30 seconds to 6 hours.

> **Amended by [[0417-a-warehouse-feed-writes-a-workspaces-data-into-the-customers-own-database]]:** an account of a Provider that takes a Warehouse
> feed is a server of the customer's own, so one that does not answer pauses its account and never the Provider. An executor that cannot be reached
> still pauses it. The feeds have a queue of their own, and the share does not hold there.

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
  never failed. The Deferral has a cause of its own, the provider does not answer: it is not a provider that asks
  to slow down. It lasts what is left of the pause, whatever the backlog, since the pause ends for every send at
  once, and gives back the slot the send took
  ([[0409-the-connections-bucket-alone-sets-the-pace-of-a-send]]). A pause that lasts is told to the Owners
  ([[0327-a-connection-owns-its-accounts-standing-and-its-provider-limit]]). A pause says whether the
  provider was silent or the executor could not be reached: both open the breaker, and only the first is
  told.
- **An Unconfirmed send is still never repeated**, by the breaker or by the transport (ADR 0245).
- **A send no copy of a remote executor took waits.** A call of which gRPC wrote no header to any
  connection reached no server, so its send is held back like one the router did not hand over. Once a
  header was written the outcome is unknown, whatever the status code says.
- **A Provider's calls take at most half of the workers that call Providers**, by default. The
  operator can change the share. The limit per account stays.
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

Waiting is for an account that answers sends, and not one that has only answered its check: a Broadcast
follows the check of its connection by seconds, its sends are taken in the order of the recipients, and
those of one hanging account then held all ten workers a second at a time. Five Broadcasts through five
such accounts did not all have their calls under way within 10 seconds.

### What it costs

- **One answering account holds up its whole queue for as long as its backlog lasts.** Jobs are taken
  in the order they fall due, every recipient of an unpaced Broadcast is due at once, and each try now
  holds a worker for up to a second where it was refused in milliseconds. A job that falls due later
  waits behind the backlog. Measured on one replica, 1031 recipients of an account answering in 200 ms:
  a job due in the Broadcasts queue 20 seconds after the start ran 65 seconds late, one due after 40
  seconds 49 seconds late, where without the wait they were 1 and 2 seconds late. It grows with the
  audience: a model puts it at about 4 minutes for 3000 recipients and 16 for 10,000, and at about
  2 minutes for 1000 when a call takes 5 seconds. A cap on the workers one account holds, together with
  a retry time by the send's place in the backlog, did not bound it: every job ahead is still tried once
  before a later one runs. The backlog itself is dealt with in #3940.
- **A full share turns away the healthy accounts of the Provider too.** It does so whether the calls
  that fill it are of a service that hangs or of other healthy accounts: such a send is put off at once.
- **A Hold or a cancel that lands while a send waits does not stop that send**: the checks were made
  before the wait.
- **A process that dies while a send waits leaves it Unconfirmed** though it never left, because the
  hand-over is recorded before the wait ([[0245-a-send-goes-out-at-most-once-and-an-unanswered-one-is-unconfirmed]],
  which still holds: a marked claim is never resent). At most as many messages as the queue has workers
  beyond the two calls: 8 of the Broadcasts queue and 3 of the default one on a replica. A cancelled
  attempt, as of a shutdown, is not among them: it clears the mark and drops its claim.
- **A waiting Automation step keeps its transaction open**, a database connection, for that second.
- A service that starts to hang has its sends wait, beyond its share too, for 10 seconds after its
  last answer to one. And every send that found no place comes back about every poll, so a long backlog
  of a hanging Provider is tried again and again, ahead of or among the jobs of others, until its
  breaker pauses it. In the test of five hanging accounts beside a healthy one that cost about a second
  and a half, against a retry that sleeps by the backlog, which sends a healthy account's own backlog
  at half the rate.
