---
status: accepted
build: done
---

# The Connection's bucket alone sets the pace of a send

> **Amended by [[0419-an-automations-sends-wait-on-their-enrollments-and-the-queue-holds-a-few-of-each-account]]:** an Automation's sends have places
> too, and the rest wait on their Enrollments. The known cost of 8 accounts of 1 a second is gone.

Amends [[0023-send-rate-limit-per-integration]] (pacing at enqueue time, the size of the per-second
bucket), [[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]] (places and pacing),
[[0150-a-sending-broadcast-is-cancelled-and-a-deactivated-automation-may-end-its-enrollments]] (a
claim written before a Cancel), [[0046-lifecycles-are-stateless-tables-with-a-compare-and-swap-write]]
(the fence of an Enrollment's send), [[0406-broadcasts-leave-a-tenth-of-a-maximum-per-24-hours-free]]
(what a send stopped before the provider gives back) and
[[0351-a-failing-provider-is-paused-and-never-takes-every-worker]] (the wait in a worker, and how soon a
send that found no place comes back).

## Context

A Broadcast's jobs were given a moment each, one step of the limit apart, when they were queued, and
the Connection's bucket guarded the same limit again where they sent. A high limit was not reached: the
queued moments fell behind, and the account then waited for River's next pass of scheduled jobs.
33 sends a second were measured at a limit of 50 and 45 at a limit of 100 (calls of 20 ms). The last
moment was kept on the Broadcast's row (`paced_at`, `paced_calls`), written by the fill while a job's
claim locks that row, which deadlocks.

## Decisions

- **One limiter.** The bucket of the Connection, and of a number with a limit of its own
  ([[0403-a-whatsapp-number-has-a-limit-and-a-standing-of-its-own-under-its-connections]]), alone
  sets the pace. A job gets no moment of its own for it: a fill queues jobs due at once, or from the
  moment their Recipient may have one.
- **A send takes a slot and waits for it.** One short of a token by no more than 1.5 seconds takes it
  and waits in its worker, before the hand-over is recorded. A longer wait is a Deferral. The bucket
  holds a tenth of a second of the rate, at least one message, so a maximum per second is a ceiling.
  Both are in `stateless/ratebucket` ([[0312-a-domain-rule-lives-in-a-stateless-package-and-the-operation-around-it-is-the-shell]]).
- **A slot taken for a send that does not happen is given back**, with the message's count under the
  maximum per 24 hours and the Send cap: after a Cancel, a Hold, a refusal by the app itself or a
  process that stops. A call the provider refused stays spent under the rate.
- **A Cancel during the wait stops the send.** The message is claimed and not yet handed over, so the
  claim is withdrawn.
- **Send-eligibility is asked again after the wait.** An opt-out or a Suppression recorded meanwhile
  drops the target and frees its place under the Frequency cap; with none left the message is Skipped
  and gives back what it spent. A check that cannot be made sends nothing, and the send is retried. A
  send that does not wait is asked once.
- **An Automation's send waits outside its fence.** The share lock on the Enrollment's row, and its
  transaction, end for the wait and are taken again after it: an exit goes through at once, and a
  send whose Enrollment ended meanwhile drops its claim and gives its slot back.
- **Automation Steps that send have a queue of their own**, with 8 workers, so that sends waiting for a
  slot take no worker of the default queue, where Steps that send nothing stay. The job of an
  Enrollment's next Step is queued as the Enrollment moves on to it, so the Steps run in order across
  the two. The number of workers is held under the size of the main pool, for the reason written at
  `Queues` in `internal/jobs/worker.go`.
- **SMS takes its slot before the transaction that records its hand-over** and waits with no
  transaction and no row lock. A route that changed under it takes a slot of the new one, and defers
  if it would have to wait.
- **An account queues half a second of its limit**, at least what keeps its calls busy and at most 50
  jobs (`stateless/places`). What is due now takes those places before what is due later, so that a
  Local-time moment that is near holds up no other Broadcast. The Broadcasts queue has 50 workers and polls every half second.
- **An account queues no more than its calls carry.** A job that finds no place among the calls at
  once lowers the account's window by a fifth, at most once in two seconds, and each two windows of
  sends raise it by one job. A replica keeps this for itself, as it counts its calls for itself.
- **A send that found no place among the calls at once comes back after 350 ms**, and up to a fifth more
  at random. With the 0.55 s the Broadcasts queue may take to look for a due job, that is 0.97 s at
  most; with 400 ms it would be 1.03. Every other Deferral that waits for its source, not for its
  recipient, waits a second at least, as before.
- **Broadcast and Automation are equal at the bucket.** Transactional is never delayed and still
  counts. Nothing adapts to a provider's throttling. A Local-time schedule still gives each Recipient
  its due moment.
- **`paced_at` and `paced_calls` are no longer written**, so nothing but the claim writes a
  Broadcast's row while it sends, and the exception of
  [[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]] to
  [[0168-state-written-by-jobs-lives-beside-the-edited-row]] ends.

## Measured

One developer machine of 10 cores, at a load of 1.5 to 10 unless said, a fake provider answering in
20 ms unless said, one process unless said, the production job client and pools. "Main" is the code
before this change, measured in turn with it.

| Limit a second | What                 | Sends a second | Most in one second | Longest pause, s | Main                              |
| -------------- | -------------------- | -------------- | ------------------ | ---------------- | --------------------------------- |
| 10             | email                | 9.9 to 10.0    | 11                 | 0.13             | 2.7 a second, pause 5.3 s         |
| 50             | email, 6 runs        | 50.1           | 54, 57 once        | 0.09             | 31 to 35 a second, 80 to 90 in s  |
| 50             | email, two processes | 50.1           | 54 to 55           | 0.04             |                                   |
| 100            | email, 20 runs       | 94 to 99       | 100                | 0.02 to 0.49     | 52 to 72 a second, pause 3 to 4 s |
| 10             | SMS                  | 10.0           | 11 to 12           | 0.3              |                                   |
| 50             | SMS                  | 50.2           | 55                 | 0.08             | 37 a second, pause 4.8 s          |

At a limit of 100 the longest pause is before the last sends: a job that found no place among the
account's two calls at once ([[0351-a-failing-provider-is-paused-and-never-takes-every-worker]])
comes back after its Deferral. The row of 100 was measured again when that Deferral got its floor of
350 ms (#4084), with the whole app in one process, at a load of 1 to 4. Each run is a Broadcast to 1,001
Recipients through an account that had answered no send for 10 seconds, and a pause is the time between
the starts of two calls. The floor was 1 second before:

| Floor  | Longest pause of each run, s                                                                               | Over 1 s | Sends a second |
| ------ | ---------------------------------------------------------------------------------------------------------- | -------- | -------------- |
| 1 s    | 0.02, 0.03 (5 runs), 0.07, 0.24, 0.38, 0.53, 0.82, 0.85, 0.88, 0.92, 1.00, 1.01, 1.03, 1.08 (2 runs), 1.27 | 5 of 20  | 88 to 99       |
| 350 ms | 0.02 (3 runs), 0.03 (12 runs), 0.05, 0.32, 0.42 (2 runs), 0.49                                             | 0 of 20  | 94 to 99       |

An account answering in 200 ms carries 10 sends a second. A shorter floor has more of its jobs come back
to find no place again. Executions a message are the runs of the Recipients' jobs over the messages sent.
This ADR first measured 1.12 at a limit of 50 and 1.25 to 1.27 at a limit of 100, and the new floor was to
take no more. How many Recipients those runs had is not recorded, and the same code took less in the runs
below (1,001 Recipients, load 1 to 3), so compare the rows with each other:

| Floor  | Limit of 50 a second                | Limit of 100 a second               |
| ------ | ----------------------------------- | ----------------------------------- |
| 1 s    | 1.085, 1.097                        | 1.176, 1.183                        |
| 500 ms | 1.109, 1.111                        | 1.208, 1.210                        |
| 400 ms | 1.115, 1.119                        | 1.233, 1.240                        |
| 350 ms | 1.112 to 1.121, mean 1.116 (7 runs) | 1.226 to 1.249, mean 1.238 (5 runs) |
| 300 ms | 1.125, 1.133                        | 1.250, 1.251                        |

It sent 9.9 to 10.0 a second at every floor (before this ADR: 8.8, with 1.28 executions a message at a
limit of 50).

Automation Steps that send were measured with both floors too, in the harness of the table of #4083 below: 8
accounts of 1 a second with a backlog ran a Step 9.2 to 9.5 times a message before and 9.1 to 9.5 after (3
runs each), and one account of 50 a second with calls of 200 ms 1.14 and 1.20 times before and 1.14 and 1.17
after.

Beside 8 accounts of 1 a second and calls of 200 ms, a Broadcast to one Recipient through another
account reached the provider in 0.16 to 0.38 s (main: 31 to 38 s).

A Cancel, a Hold and a stopped process during a wait sent nothing twice and left no Unconfirmed
message; after a Cancel and a Hold the maximum per 24 hours counted exactly what was sent. A process
killed during calls of 200 ms left 6 Unconfirmed messages (main: 9).

A fill beside a claim, with the Recipient back in the backlog, deadlocked on main and does not now.

An Automation's send asked for while a Broadcast of 50 a second keeps the limit full reached the
provider in 0.4 to 0.6 s on email and on SMS, and no transaction stood open for 200 ms. The first
probes of each run waited until the harness had run 12 s, on main and with a Broadcast of one
Recipient too.

How late a job of the default queue that sends nothing starts while Automations send through accounts of
1 a second (#4083), with and without the queue of their own. The job does nothing; one is inserted every
0.2 to 0.3 s for 45 s, and the delay runs from its insert, due at once, to the start of its worker. The
whole app in one process, load 1 to 7, each account with an Automation of one email Step, 3 runs and 533
to 538 jobs a row. "At the limit": each account enrolls a Contact a second on average, at random moments.
"Backlog": each enrolls 60 Contacts at once, 5 s before the first job.

| Load                 | Default queue: median, 95th percentile, maximum, s | Queue of their own, s | Sends a second an account, before and after |
| -------------------- | -------------------------------------------------- | --------------------- | ------------------------------------------- |
| No sends             | 0.003, 0.004, 0.11                                 |                       |                                             |
| 5 accounts, at limit | 0.77, 3.3, 4.2                                     | 0.002, 0.004, 0.09    | 0.88 to 0.92, 0.84 to 0.93                  |
| 5 accounts, backlog  | 9.6, 10.6, 11.6                                    | 0.002, 0.005, 0.70    | 0.48 to 0.49, 0.81 to 0.86                  |
| 8 accounts, backlog  | 19.6, 20.7, 21.2                                   | 0.002, 0.005, 0.10    | 0.32 to 0.33, 0.53 to 0.54                  |

The queue was added for the 95th percentile of 5 accounts with a backlog, chosen before the measurement
and held against 1 second. At the limit without a backlog the median alone is under 1 second (0.35, 0.63
and 1.7 in the 3 runs). With the queue every job started in less than 1 second. The pool's 15 connections
were all in use at moments, and its callers waited for one for 0.02 to 2.5 s in all in a run of about
50 s with a backlog. No HTTP Step ran beside the sends.

Database, 30 seconds: idle, 114 transactions a second (main: 111). Sending at 50 a second, 2,900
transactions and 140 ms of query time a second (main: 2,400 and 370, at 36 sends a second). At 100 a
second, 4,600 to 4,700 transactions and 460 to 480 ms (main: 2,900 and 420, at 64 sends a second).
With the pool's 15 connections the 50 workers waited for one for under 0.05 s in all; 30 connections
send no faster (95 to 97 a second against 95 to 97), so the default pools are kept.

## Consequences

- An SMS whose route changed under it asks only the new route's Provider limit: its message is counted
  under the Send cap once.
- A replica's bound of a window has no expiry: it rises only as its account sends.
- A send that waits holds its worker for up to 1.5 seconds, an Automation's one of the 8 of their queue.
- 8 accounts of 1 a second with a backlog of Automation sends each sent about half of their limit, and most
  of their runs of a Step sent nothing. They now keep the limit
  ([[0419-an-automations-sends-wait-on-their-enrollments-and-the-queue-holds-a-few-of-each-account]]).
- **Known cost:** a release from before the queue does not work it. After a return to one, the sends
  queued there wait until a release that has it runs again.
- **Known cost:** the sends of a second may pass the limit by more than a tenth on a machine that
  stalls: a send whose slot has passed while the process stood still goes at once. 54 and 55 were
  measured at a limit of 50 and 57 once, and more on a heavily loaded machine.
- **Known cost:** a process that is killed leaves the sends it had waiting counted under the maximum
  per 24 hours, and they are counted again when they go. The count may be too high, never too low
  ([[0406-broadcasts-leave-a-tenth-of-a-maximum-per-24-hours-free]]).
- **Known cost:** 100 a second is all two calls of 20 ms carry, so a heavily loaded machine sends
  less, and a send that found no place may end a Broadcast up to about a second after the one before it
  (0.49 s was measured).
- **Known cost:** a send that finds no place comes back sooner, so a slow account's Broadcast runs its
  jobs 3 to 6 more times a hundred messages than with a floor of 1 second, and with a service that hangs
  its 48 queued jobs asked for a place 62 times a second, not 30 (2 runs of 45 s each), until the breaker
  pauses the account.
- **Known cost:** the number a Cancel answers may be short by the sends that were waiting.
