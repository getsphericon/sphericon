---
status: accepted
build: done
---

# A Provider says why it did not answer and how long to wait

Amends [[0293-one-provider-implementation-runs-embedded-or-over-grpc]] (the outcomes an adapter
classifies), [[0351-a-failing-provider-is-paused-and-never-takes-every-worker]] (the wait after a
provider's own throttle) and
[[0406-broadcasts-leave-a-tenth-of-a-maximum-per-24-hours-free]] (the ceiling of an hour on a Deferral
the provider caused).

## Context

An answer of an adapter named a reason alone. The wait a service asked for in `Retry-After` was read
by few adapters and reached the app from none of the reads, so the app asked again after a time of its
own: too soon for a service that names an hour, which some of them answer with a longer block. A
request a service refused for good had no name either. It came as a temporary failure, so it was
repeated in vain and counted towards the pause of a healthy account.

## Decisions

- **One message, `Issue`, says why an operation has no result**: the kind, the wait the service asked
  for, and the service's own error code. Every operation but a send answers with it.
- **A refused request is a kind of its own.** `REQUEST_REFUSED` is a request the service understood and
  will not take as it is. It is an answer: it does not count towards the breaker. A Member reads that
  the service refused the request, and not that it is unavailable.
- **The app waits as long as the service asks, from 30 seconds to 6 hours.** The floor keeps a wait of
  a second from becoming a loop. The ceiling keeps a wrong header from stopping a Connection for days.
  With no wait named, each kind of work keeps the wait it had.
- **Of the operations other than a send, only a throttle is put off without spending an attempt.** An
  outage keeps the normal retries, which end, and the breaker, which already spaces the calls.
- **A send keeps `FailureKind` and `Diagnostic`** and carries the wait beside them. They say whose fault
  a refusal is, which decides what happens to the message and the Contact; an `Issue` says what to do
  about the account.
- **The wait of a throttled send is not cut to the hour** that bounds the wait worked out from the
  backlog. The service named it; the hour bounds only our own estimate. The random spread of a Deferral
  comes on top.

## Considered

- **Leave the wait to the adapter**: it would sleep inside a call that has 15 seconds and hold a worker
  meanwhile.
- **One list of reasons for sends and everything else**: a refused recipient has no meaning for a
  check, and a missing permission scope none for a message.
