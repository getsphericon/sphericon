---
status: accepted
build: done
---

# The Connection's bucket alone sets the pace of a send

Amends [[0023-send-rate-limit-per-integration]] (pacing at enqueue time, the size of the per-second
bucket), [[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]] (places and pacing),
[[0150-a-sending-broadcast-is-cancelled-and-a-deactivated-automation-may-end-its-enrollments]] (a
claim written before a Cancel), [[0046-lifecycles-are-stateless-tables-with-a-compare-and-swap-write]]
(the fence of an Enrollment's send), [[0406-broadcasts-leave-a-tenth-of-a-maximum-per-24-hours-free]]
(what a send stopped before the provider gives back) and
[[0351-a-failing-provider-is-paused-and-never-takes-every-worker]] (the wait in a worker).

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
- **An Automation's send waits outside its fence.** The share lock on the Enrollment's row, and its
  transaction, end for the wait and are taken again after it: an exit goes through at once, and a
  send whose Enrollment ended meanwhile drops its claim and gives its slot back.
- **SMS takes its slot before the transaction that records its hand-over** and waits with no
  transaction and no row lock. A route that changed under it takes a slot of the new one, and defers
  if it would have to wait.
- **An account queues half a second of its limit**, at least what keeps its calls busy and at most 50
  jobs (`stateless/places`). What is due now takes those places before what is due later, so that a
  Local-time moment that is near holds up no other Broadcast. The Broadcasts queue has 50 workers and polls every half second.
- **An account queues no more than its calls carry.** A job that finds no place among the calls at
  once lowers the account's window by a fifth, at most once in two seconds, and each two windows of
  sends raise it by one job. A replica keeps this for itself, as it counts its calls for itself.
- **Broadcast and Automation are equal at the bucket.** Transactional is never delayed and still
  counts. Nothing adapts to a provider's throttling. A Local-time schedule still gives each Recipient
  its due moment.
- **`paced_at` and `paced_calls` are no longer written**, so nothing but the claim writes a
  Broadcast's row while it sends, and the exception of
  [[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]] to
  [[0168-state-written-by-jobs-lives-beside-the-edited-row]] ends. The columns are dropped in the
  release after this one ([[0368-a-removal-takes-two-releases]]).

## Measured

An Automation send asked for beside the start of a Broadcast of 3,000 reached the provider in 0.4 to
0.6 s. The first probes of the harness waited up to 9 s with a Broadcast of one Recipient as well, so
that wait is of the harness's start and not of a large Broadcast.

One developer machine shared with other builds (load 10 to 130), a fake provider answering in 20 ms
unless said, one process unless said, the production job client and pools. "Main" is the code before
this change, measured the same day.

| Limit a second | What                 | Sends a second | Most in one second | Longest pause, s | Main                       |
| -------------- | -------------------- | -------------- | ------------------ | ---------------- | -------------------------- |
| 10             | email                | 10.0           | 11                 | 0.17             | 2.7 a second, pause 5.4 s  |
| 50             | email                | 47.6 to 50.1   | 54 to 71           | 0.02 to 0.8      | 33.6 a second, 80 in one s |
| 50             | email, two processes | 50.0 to 50.1   | 54 to 57           | 0.17             |                            |
| 100            | email                | 86.3 to 95.5   | 99 to 100          | 0.07 to 0.98     | 45.0 a second, pause 5.2 s |
| 10             | SMS                  | 10.0           | 11                 | 0.14             |                            |
| 50             | SMS                  | 50.2           | 55 to 57           | 0.1              |                            |

An account answering in 200 ms carries 10 sends a second. At a limit of 50 it sent 9.8 a second with
1.12 executions a message (main: 8.6 and 1.28). Without the bound of the window it took 1.8. At a
limit of 100 it takes 1.26.

Beside 8 accounts of 1 a second and calls of 200 ms, a Broadcast to one Recipient through another
account reached the provider in 0.13 to 0.21 s, its job at most 0.08 s late (main: 31 to 38 s).

A Cancel, a Hold and a stopped process during a wait sent nothing twice and left no Unconfirmed
message; after a Cancel and a Hold the maximum per 24 hours counted exactly what was sent. A process
killed during calls of 200 ms left 6 Unconfirmed messages (main: 10).

A fill beside a claim, with the Recipient back in the backlog, deadlocked on main and does not now.

Database, 30 seconds: idle, 128 transactions a second (main: 119). Sending at 50 a second, 2,800
transactions and 430 ms of query time a second (main: 2,300 and 480, at 37 sends a second). At 100 a
second, 4,600 to 5,000 transactions, and the 50 workers waited for one of the pool's 15 connections
for 20 to 25 seconds in all. The default pools are kept.

## Consequences

- An SMS whose route changed under it asks only the new route's Provider limit: its message is counted
  under the Send cap once.
- A replica's bound of a window has no expiry: it rises only as its account sends.
- A send that waits holds its worker for up to 1.5 seconds, an Automation step one of its queue's 5.
- **Known cost:** the sends of a second may pass the limit by more than a tenth on a machine that
  stalls: a send whose slot has passed while the process stood still goes at once. 54 and 55 were
  measured at a limit of 50 on a quiet machine, 71 at the most on a loaded one.
- **Known cost:** a process that is killed leaves the sends it had waiting counted under the maximum
  per 24 hours, and they are counted again when they go. The count may be too high, never too low
  ([[0406-broadcasts-leave-a-tenth-of-a-maximum-per-24-hours-free]]).
- **Known cost:** the number a Cancel answers may be short by the sends that were waiting.
- A limit of 100 a second is not always reached to 90.
