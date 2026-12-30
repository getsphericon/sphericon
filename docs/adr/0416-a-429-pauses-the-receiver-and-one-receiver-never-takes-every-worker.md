---
build: done
---

# A 429 pauses the receiver, and one receiver never takes every worker

Builds on [[0039-outbound-calls-to-third-party-hooks]] (what a 429 does, and to which calls). It follows
[[0351-a-failing-provider-is-paused-and-never-takes-every-worker]], which decided the same for Providers.

## Context

A 429 put off the one call it answered. The next delivery to the same receiver was sent at once, refused and
put off in its turn. With a receiver that takes 60 requests a minute and a burst of 20,000 deliveries,
nine requests in ten were made to be refused, each recorded as an attempt, and they held all five workers of
the queue: a delivery to any other receiver waited more than half an hour behind them. A receiver that
is only slow did the same without a 429.

## Decisions

- **A 429 pauses the receiver.** Until its `Retry-After`, read as before (a minute without one, at most six
  hours), no job calls it. A call held back is not made: it records no attempt and spends none. A `503` with a
  `Retry-After` that can be read pauses it too, though the call that got it is a failure. A new URL or an enable
  of the endpoint ends the pause ([[0418-a-webhook-delivery-that-waits-is-kept-until-its-turn]]).
- **A receiver is one Workspace's calls to one URL**, whatever makes them: a Webhook delivery, an
  Automation's HTTP step or a Rule's HTTP Action. Another Workspace that calls the same host is not paused
  with it, since services limit each customer's hook by itself.
- **One receiver takes at most half of a queue's workers**, rounded up. The queue of Webhook deliveries has 20
  workers, so that one receiver gets 10 where it had 5. A delivery holds no database connection while it
  waits for the answer. An HTTP step does, for its fence, so the queue of these calls stays at 5.
- **Held calls stand in a line.** Each comes back a step after the one before it. The calls held for the
  pause stand in one line, which starts when it ends, and those held for want of a worker in another, which
  starts at once, so that they do not wait behind a backlog that a pause left. The step follows from how fast the receiver took calls of late, the pause included: eight calls come
  back for each it took. That is enough to use up what it allows soon after a pause ends, and the rate does
  not grow with the backlog. The step is between 20 ms and 10 seconds. A line is at most an hour long: the
  calls beyond it share its second half, and only there do more calls come back at a time.
- **The retry horizon stands.** An HTTP step or a Rule's HTTP Action held while its receiver is paused is given
  up 72 hours after it was queued, for the refusal, even when that pause is short: it is not made once more. One
  held only for want of a worker was refused by nobody and waits on. The 72 hours of a Webhook delivery run from
  when it was kept, whatever it waited for. One given up during a pause keeps the refusal as an attempt, though
  none was made: it is how the owner sees that the delivery was lost and finds its id for a Redelivery
  (ADR 0418).
- **A test delivery is not held**: a person asked for it, and it is one request. It is not counted among the
  calls of the receiver either. A Redelivery is held and counted as the other calls, and goes before the
  deliveries that wait (ADR 0418).
- **The gate is in the memory of a replica**, as a Provider's breaker is. The end of a pause that a delivery
  heard is kept with its endpoint, which the replicas share (ADR 0418). One heard by an HTTP step or an HTTP
  Action is not: after a restart, or on another replica, the next 429 pauses the receiver again.

There is no setting: the receiver says what it takes.

## Measured

The gate itself in a model of the queue: a fetch every 100 ms, and a scheduler's pass every five seconds for
a wait longer than that. "Another receiver" is one delivery every 30 seconds to it, after the first five
minutes, and the longest any of them waited.

| 20,000 deliveries at once to a receiver that | Workers and rule | Requests refused | Another receiver waits | Last one delivered |
| -------------------------------------------- | ---------------- | ---------------- | ---------------------- | ------------------ |
| takes 60 a minute, answers in 500 ms         | 5, as before     | 158,931          | 36 min                 | 333 min            |
|                                              | 20, the line     | 2,030            | 2.2 s                  | 376 min            |
| takes all, answers in 200 ms                 | 5, as before     | 0                | 16 min                 | 17 min             |
|                                              | 20, the line     | 0                | 1.9 s                  | 10 min             |

The shortest time for 20,000 at 60 a minute is 333 minutes. The line is longer by the time between the end of
the receiver's own minute and the end of our pause, which a `Retry-After` that names that moment takes
away. In the first minutes each delivery of a burst is looked at once before it stands in the line, which
for 20,000 at once holds the queue for about two minutes. A burst that arrives over an hour never does.

## Considered options

- **A wait that doubles with each try of the job.** It needs no pace, but it knows nothing of the
  backlog: near its end the calls left sleep up to an hour each while the receiver would take them, and with
  2,000 deliveries the last arrived after more than twice the time. A call that waits for a worker has no such
  schedule, and with a fixed short wait the whole backlog came back again and again.
- **More workers alone.** They make more requests that are refused.
- **Keep the backlog in the delivery rows and queue a few jobs of each endpoint**, as Broadcasts do
  ([[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]]). It also bounds the first pass. It
  needs a migration, a job that fills the places, and a second design for the HTTP calls, which have no
  such rows.
- **A rate limit set on the endpoint.** Someone has to know the number and keep it right; the 429 says it.
- **Let a Redelivery pass by the gate**, since a person asked for it. We did this and dropped it: during a pause
  its one attempt was spent on a refusal, and many of them to a receiver that does not answer took every worker
  (ADR 0418).
