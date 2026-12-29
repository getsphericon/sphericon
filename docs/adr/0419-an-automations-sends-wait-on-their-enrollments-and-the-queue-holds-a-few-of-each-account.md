---
status: accepted
build: done
---

# An Automation's sends wait on their Enrollments, and the queue holds a few of each account

Amends [[0409-the-connections-bucket-alone-sets-the-pace-of-a-send]] (its known cost for Automation sends),
[[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]] (places, for one more queue) and
[[0178-a-frequency-cap-counts-each-destination-a-message-is-claimed-for-after-send-eligibility]] (when a wait
is recorded).

## Context

The job of a Step that sends was queued as its Enrollment reached the Step. River takes the oldest due jobs,
so when the Contacts of one account enrolled together, all the workers of the queue took sends of that account:
one had the account's slot, and the rest ran only to be put off and queued again. 8 accounts of 1 a second ran
a Step 13 times a message, and each account sent at less than half of its limit. With the accounts' sends in
turn the same load ran a Step once a message and kept the limit. What was wrong was the order of the queue,
not the rate or the number of workers.

A Broadcast has no such queue: its backlog is its Recipient rows, and an account holds a few places
([[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]]).

## Decisions

- **The backlog is the Enrollment rows.** `queue_at` on an Enrollment says that it stands on a Step that sends,
  has no job, and from when it may have one: from its arrival at the Step, or from the end of a wait. The write
  that moves the Enrollment onto the Step sets it, in the same transaction, so an Enrollment has a job or a
  place in the backlog at every moment. The Steps that send nothing are queued at once, as before.
- **An account has the places it has for a Broadcast**, counted apart: half a second of its limit, 4 with none,
  and no more than its calls were seen to carry. The account, its lock, the count of its jobs and what its calls
  carry are one package for both, `internal/domain/orchestration/sendingplaces`, over the rule of
  `stateless/places`.
- **Three moments fill the places**: an arrival, once its transaction has committed; the end of a job, whose
  place goes to the next; and a periodic job every 10 seconds, for a fill that was lost, a job that was lost and
  a wait that ended with no job ending. A fill takes the account's lock, counts, clears `queue_at` and inserts
  the jobs in one transaction, so no Enrollment gets two jobs however many fills meet.
- **The longest waiting go first**, across every Automation and every sender of the account. Automations take
  no turns, as Broadcasts do: their Contacts arrive one by one, and none has an audience that is there at once.
- **A row holds what its fill needs**: the Channel and the Integration the Step names (`queue_channel`,
  `queue_integration_id`, 0 for the Channel's default, which is read as it is then), and the chain of events it
  arrived in (`queue_chain`). The end of one Enrollment's job queues another's, which must not take over the
  Automations the first passed through: its own Events would then be skipped as a cycle
  ([[0127-an-automation-may-enroll-a-contact-again-one-enrollment-at-a-time]]).
- **A send deferred for its account keeps its place** and sleeps in it: the few jobs of a spent account ask
  again, and the rest wait behind them. It goes to the backlog where the places are full without it, which is a
  job queued by a release with no backlog, or before a slow provider lowered the window.
- **A send deferred for its recipient** (a Sending window, a Frequency cap) goes to the backlog until its wait
  ends. One with an Outbound message left pending keeps a job, so that an exit leaves something to settle it.
- **A send that failed gives up its place while it sleeps for more than a minute.** The backoff of a Step's
  attempts grows to days, and one failing Enrollment must not hold the one place of an account of 1 a second.
- **A held send keeps a job of its own and gives up its place.** A Hold may be of one Step (its template, its
  Sending domain), and in the backlog its Enrollments, asking again every 15 minutes, would stand before the
  sends of the account that are not held.
- **A wait in the backlog is a wait** (ADR 0178). From its arrival the Enrollment reads since when it waits and why:
  the Provider limit, or the provider where the account has none. Its message keeps both. One that gets its job
  within 1.5 seconds has not waited, as a send that waits so long for its slot in a worker has not.
- **An exit, a deactivation, a goal, a failure and an Erasure need nothing new.** Every write that moves an
  Enrollment off its Step or ends it clears `queue_at`, and an Erasure deletes the row.

## What a fill reads

The partial index `automation_runs_backlog` on `(workspace_id, queue_channel, queue_integration_id, queue_at,
id)`, over the active Enrollments with a `queue_at`. For each route of the account (an Integration by its id, and
the default of its Channel) a fill reads one range of it from the start, `ORDER BY queue_at, id LIMIT <free
places> FOR UPDATE SKIP LOCKED`: as many rows as there are places, however many wait. The plan is a `Limit` over
`LockRows` over an `Index Scan`, with no sort. It reads the account's jobs from River by their metadata within the
queue, which the places keep short, and nothing when no place is free. Only the periodic job reads the whole
backlog that is due, once in 10 seconds and grouped by route.

## Measured

The queue of the Automation sends of one process, 8 workers, for 45 seconds, its log of sends and its runs
of a Step counted. The accounts of 1 a second had 60 Contacts each, all enrolled before the start, and a
provider that answers in 20 ms. "In order" is one account's Contacts after another's, "in turn" is the
accounts alternating. The rows before are one or two runs of the same harness without the backlog.

| Load                                       | Runs of a Step a message | Sends a second an account |
| ------------------------------------------ | ------------------------ | ------------------------- |
| 8 accounts of 1 a second, in order, before | 13.10, 13.15             | 0.435, 0.430              |
| 8 accounts of 1 a second, in order         | 1.03, 1.03, 1.03         | 0.987, 0.969, 0.966       |
| 8 accounts of 1 a second, in turn, before  | 1.03                     | 1.009                     |
| 8 accounts of 1 a second, in turn          | 1.03                     | 0.952                     |
| 1 account of 50 a second, calls of 200 ms  | 1.12                     | 9.98                      |

The last row is what two calls of 200 ms at once carry, 10 a second; its 600 Contacts were not all sent to in
the 45 seconds. [[0409-the-connections-bucket-alone-sets-the-pace-of-a-send]] recorded 1.14 and 1.17 runs a
message for it. The 5-minute load of the machine was 8 to 12, on 10 cores.

With 200,000 Enrollments in the backlog on 4 routes, on a generic plan, a fill's read of one route took 4 rows
by the index from 11 buffers in 0.05 ms. The periodic job's read of the routes took 31 ms, by a sequential scan,
since nearly every row of that table was in the backlog.

## A return to the previous release

[[0368-a-removal-takes-two-releases]] lets the previous release run on this database.

- That release does not know `queue_at`. The Enrollments in the backlog have no job, so they **stand still until
  a release that has the backlog runs again**, and then go on in their order. None is lost and none is sent to
  twice. Those that have a job, and every Enrollment that arrives meanwhile, are sent as before.
- An exit, a deactivation and an Erasure work on them there. An Enrollment that release ends keeps its
  `queue_at`; the index leaves it out, and no fill takes it.
- During a rolling deploy both releases work the queue. A job the old one ends or puts off fills no place: the
  periodic job does within 10 seconds, once a process of the new release leads. A job the old one queued has no
  place; the new one sends it, or puts it in the backlog when it is deferred and the places are full.

## Consequences

- The queue of the sends grows with the accounts and their limits, not with the Contacts who enroll.
- The known cost of [[0409-the-connections-bucket-alone-sets-the-pace-of-a-send]], half of the limit for 8
  accounts of 1 a second with a backlog, is gone.
- **Known cost:** a return to the previous release holds the Enrollments in the backlog, as it does a Broadcast
  in flight ([[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]]).
- **Known cost:** a worker is still held for the up to 1.5 seconds a send waits for its slot, so more than 8
  accounts of 1 a second with a backlog share the 8 workers and send less than their limits.
- **Known cost:** an account with no limit has four places whatever the number of replicas, as for a Broadcast.
- **Known cost:** an account with no limit is bound by its four places where its provider answers fast, as a
  Broadcast is: the workers of the queue took more of its sends at once before. This was not measured: the one fast
  account above has a limit of 50 a second and calls of 200 ms.
- **Known cost:** a Hold leaves a job in the queue for each held Enrollment, as before, not a few of each account.
- **Known cost:** an Enrollment whose wait has ended, and whose account has no free place yet, still shows the
  moment its wait was to end.
- **Known cost:** the cause an Enrollment in the backlog shows is what its account waits for as a rule. While the
  provider does not answer or the Send cap is spent, the ones with a job say so and the ones behind them say
  the Provider limit or the provider.
- **Known cost:** each send writes its Enrollment twice more, as it enters the backlog and as it leaves it, and
  each arrival and each end of a job takes the account's lock for a short transaction.
- An Erasure of a Contact whose job is queued leaves that place empty for up to 10 seconds: the row that said
  which account it is of is gone.

## Considered options

- **A deferred send comes back at its turn**, a second later for each Enrollment before it. 3.0 runs a message and
  0.82 sends a second an account in one run: every send still runs once to learn its turn, and the turns drift.
- **Snoozing the job in place of queueing a new one**, or fetching the queue every 20 ms. 11 to 24 runs a message.
- **More workers.** Each holds connections of the main pool, and the runs that send nothing grow with them.
- **A queue of River for each account.** Queues are declared at start, and accounts come and go.
