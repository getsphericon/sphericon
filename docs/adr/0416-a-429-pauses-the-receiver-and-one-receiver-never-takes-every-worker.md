---
status: accepted
build: done
---

# A 429 pauses the receiver, and one receiver never takes every worker

Amends [[0039-outbound-calls-to-third-party-hooks]] (what a 429 does, and to which calls). It follows
[[0351-a-failing-provider-is-paused-and-never-takes-every-worker]], which decided the same for Providers.

## Context

A 429 put off the one call it answered. The next delivery to the same receiver was sent at once, refused and
put off in its turn. With a receiver that takes 60 requests a minute and a burst of 20,000 deliveries,
nine requests in ten were made to be refused, each recorded as an attempt, and they held all five workers of
the queue: a delivery to any other receiver waited more than half an hour behind them. A receiver that
is only slow did the same without a 429.

## Decisions

- **A 429 pauses the receiver.** Until its `Retry-After`, read as before (a minute without one, at most six
  hours), no job calls it. A call held back is not made: it records no attempt and spends none.
- **A receiver is one Workspace's calls to one URL**, whatever makes them: a Webhook delivery, an
  Automation's HTTP step or a Rule's HTTP Action. Another Workspace that calls the same host is not paused
  with it, since services limit each customer's hook by itself.
- **One receiver takes at most half of a queue's workers**, rounded up. The queue of Webhook deliveries has 20
  workers, so that one receiver gets 10 where it had 5. A delivery holds no database connection while it
  waits for the answer. An HTTP step does, for its fence, so the queue of these calls stays at 5.
- **Held calls stand in a line.** Each comes back a step after the one before it, first after the
  pause. The step follows from how fast the receiver took calls of late, the pause included: eight calls come
  back for each it took. That is enough to use up what it allows soon after a pause ends, and the rate does
  not grow with the backlog. The step is between 20 ms and 10 seconds, and the line at most an hour.
- **The retry horizon stands.** A call held while its receiver is paused is given up 72 hours after it was
  queued, for the refusal. One held only for want of a worker was refused by nobody and waits on.
- **A test delivery and a Redelivery are not held**: a person asked for them, and each is one request.
- **The state is in the memory of a replica**, as a Provider's breaker is. After a restart the first 429
  pauses the receiver again. Replicas do not share it, so each learns of the limit by a 429 of its own.

There is no setting: the receiver says what it takes.

## Measured

A model of the queue as river works it: a fetch at most every 100 ms, and the scheduler's pass every five
seconds. "Another receiver" is one delivery every 30 seconds to it, after the first five minutes.

| 20,000 deliveries at once to a receiver that | Workers and rule      | Requests refused | Another receiver waits | Last one delivered |
| -------------------------------------------- | --------------------- | ---------------- | ---------------------- | ------------------ |
| takes 60 a minute, answers in 500 ms         | 5, as before          | 166,100          | 37 min                 | 333 min            |
|                                              | 20, wait by its tries | 1,501            | 4.9 s                  | 437 min            |
|                                              | 20, the line          | 1,834            | 1.2 s                  | 363 min            |
| takes all, answers in 200 ms                 | 5, as before          | 0                | 8.6 min                | 14 min             |
|                                              | 20, wait by its tries | 0                | 38 s                   | 7 min              |
|                                              | 20, the line          | 0                | 1.6 s                  | 13 min             |

The shortest time for 20,000 at 60 a minute is 333 minutes. The line is longer by the time between the end of
the receiver's own minute and the end of our pause; with a `Retry-After` that names that moment, it takes 333
minutes too. In the first minutes each delivery of a burst is looked at once before it stands in the line, which
for 20,000 at once holds the queue for 70 seconds. A burst that arrives over an hour never does.

## Considered options

- **A wait that doubles with each try of the job.** It needs no pace, but it knows nothing of the
  backlog: near its end the calls left sleep up to an hour each while the receiver would take them, and with
  2,000 deliveries the last arrived after 85 minutes, not 36. A call that waits for a worker has no such
  schedule, and with a fixed short wait the whole backlog came back again and again.
- **More workers alone.** They make more requests that are refused.
- **Keep the backlog in the delivery rows and queue a few jobs of each endpoint**, as Broadcasts do
  ([[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]]). It also bounds the first pass. It
  needs a migration, a job that fills the places, and a second design for the HTTP calls, which have no
  such rows.
- **A rate limit set on the endpoint.** Someone has to know the number and keep it right; the 429 says it.
