---
status: accepted
build: done
---

# The queue holds a few recipient jobs of each sending account

> **Amended by [[0419-an-automations-sends-wait-on-their-enrollments-and-the-queue-holds-a-few-of-each-account]]:** an Automation's sends have places of
> their own by the same rule, and the account and its places are the package `sendingplaces`.

> **Amended by [[0409-the-connections-bucket-alone-sets-the-pace-of-a-send]]:** an account queues half a second of its rate, at most 50 jobs, all
> due at once, and `paced_at` and `paced_calls` are no longer written.

> **Amended by [[0406-broadcasts-leave-a-tenth-of-a-maximum-per-24-hours-free]]:** an account is paced by the rate per second alone; its maximum per 24 hours is a ceiling, no part of
> the pace.

Amends [[0023-send-rate-limit-per-integration]] (pacing), [[0157-a-broadcast-may-be-scheduled-for-a-local-time-in-each-recipients-zone]]
(when a Recipient's job is queued), [[0269-a-broadcast-that-bounces-too-much-is-held-until-a-person-continues-it]]
(the wake) and [[0351-a-failing-provider-is-paused-and-never-takes-every-worker]] (the backlog).

## Context

A Broadcast queued a job for every Recipient at once. An unpaced one of one account then held the
whole Broadcasts queue for as long as its backlog lasted, and a job due later waited behind it
([[0351-a-failing-provider-is-paused-and-never-takes-every-worker]]).

## Decisions

- **The backlog stays in the Recipient rows.** `queue_at` on a Recipient says it has no job and from
  when it may have one: from the plan, its due moment under a local time or a later scheduled time, or
  the end of a wait of its own. It is cleared in the transaction that inserts the job, under an
  advisory lock of the account, so a Recipient has one job that will send however many fills meet.
  River's unique jobs are no longer used: a completed job would keep a released Recipient from being
  queued again.
- **A plan writes its Recipients in one transaction.** A row in the backlog is queued as soon as it is
  seen, and a Broadcast whose queued Recipients are all decided ends as sent, so a plan that died with
  part of the audience written would leave the rest out. A retried plan writes them all.
- **An account has four places.** The account is the Connection, else the Integration. A job that
  ends fills the free places of its account; the Broadcasts of the account take turns, one Recipient
  each. The rule is in `internal/domain/orchestration/stateless/places`.
- **Four places whatever the number of replicas.** Calls at once are counted per replica and the app
  does not know how many there are. Four is twice the calls of one. It costs the throughput of more
  replicas against one account: two send about 14 a second where their calls allow 20 (below).
- **A periodic job fills the places every 10 seconds**, for a fill that was lost and for what became
  due with no job ending. It takes only the accounts that have a Recipient due, in a random order:
  where one run does not reach them all in the minute a job may take, no account is always the one
  left out.
- **A job holds a place while it can run soon.** It holds none once its Recipient is decided or back
  in the backlog, while its Broadcast is held, while it sleeps longer than a minute for no limit of
  the account (a Sending window, a Hold), or once it has run longer than a job may
  (a minute). The last is the job of a process that died: river rescues it only after an hour, and the
  places are filled within a minute and 10 seconds.
- **A Recipient that waits for a limit of its own gives its job up**, until the wait is over, unless it
  already has a message: that one keeps its job, so that the claim is settled after a Cancel.
- **A held Broadcast queues nothing**, except one job, when it has none, if the Hold lifts by itself:
  that job asks again. A Continue puts its Recipients back in the backlog and fills the places, and
  the snoozed jobs find their Recipients decided.
- **A route with a Provider limit is paced as it is queued**, one step per call, up to 10 seconds
  ahead. Beside its places an account may hold what those 10 seconds take, up to 1,000 jobs, but
  nothing is queued ahead while four of its jobs are due. So a high limit is not reached: an account
  that falls behind drains its due jobs and waits for River's next pass of scheduled jobs, every 5
  seconds. About 33 sends a second were measured at a limit of 50 (1,001 Recipients, calls of 20 ms,
  one run). The rule is to be changed. The plan holds no slot for a Recipient; it still records when
  the last send is expected, for the estimate ([[0023-send-rate-limit-per-integration]]).
- **The Broadcast keeps when its last queued send goes** (`paced_at`) and how many calls it makes
  (`paced_calls`), so the next is timed from it after that job has ended, after a restart and by
  another Broadcast of the account: a step longer than the 10 seconds is kept too.
- **These two columns are an exception to [[0168-state-written-by-jobs-lives-beside-the-edited-row]]**:
  jobs write them on the Broadcast's own row, not in a table beside it. The cost is that each paced
  fill moves the Broadcast's `revision`, so an action that names a revision read before the fill is
  refused as made on an old one.
- **A send counts as ahead of another only when it is queued**, in the wait of a spent limit.
- **The wait in the worker of [[0351-a-failing-provider-is-paused-and-never-takes-every-worker]] stays.**
- **No window per Workspace.** An account holds about four queued jobs, and jobs run in the order they
  fall due, so accounts share the workers. A Workspace with more accounts gets more of them.

## Measured

An account answering in 200 ms, where one replica's two calls at once allow 10 sends a second and two
replicas' four allow 20. Two replicas are two wirings of the app over one database in one process.

| Recipients | Replicas | Sends a second | Runs |
| ---------- | -------- | -------------- | ---- |
| 331        | 1        | 9.5 to 9.7     | 3    |
| 331        | 2        | 13.0 to 14.0   | 3    |
| 1031       | 1        | 9.8 to 9.9     | 6    |
| 1031       | 2        | 13.1 to 13.7   | 2    |

A Broadcast to one Recipient, sent 20 seconds into one of 1031, was sent in 0.5 to 0.6 seconds,
through the same account and through another (2 runs each).

## Consequences

- A queue of an account grows with its places and its Provider limit, not with the audience.
- A Cancel leaves the backlog rows as they are: nothing queues them, and they are counted unsent.
- A Broadcast through an account whose jobs are all lost stands still until the next periodic fill.
- The transaction of a plan lasts as long as writing its audience does.
- **Known cost:** a return to the previous release pauses the Broadcasts in flight. That release,
  started on the same database, does not queue the backlog, and a Broadcast sending at that moment
  stops short until the newer release runs again. It is accepted: nothing is built for that return.
