---
status: accepted
build: [4288, 4289, 4290, 4291, 4292]
---

# A Webhook delivery that waits is kept until its turn

Amends [[0416-a-429-pauses-the-receiver-and-one-receiver-never-takes-every-worker]] (where the end of a pause is kept,
what pauses, what ends a pause, and what holds a Redelivery),
[[0345-a-webhook-endpoint-keeps-its-deliveries-and-redelivers]] (what a disabled endpoint does with a kept delivery, and
when a Redelivery is sent) and [[0039-outbound-calls-to-third-party-hooks]] (the retry horizon, and a `503`).

## Context

A Webhook delivery waits when its receiver answered `429`, when its endpoint is disabled, or when others are ahead of it.
The delivery is kept for 30 days (ADR 0345), but its wait lived only in the queue:

- A job that found its endpoint disabled ended, and the delivery was lost with no trace. An owner who disabled an endpoint
  for ten minutes to fix the receiver lost what was queued, and so did one whose endpoint disabled itself.
- Nothing told the owner that a paused receiver gets its deliveries hours late, nor that those older than 72 hours are
  given up.
- A Redelivery passed by the gate: during a pause its one attempt was spent on a refusal, and many of them to a receiver
  that does not answer took every worker.
- A `503` with `Retry-After` was called again before the time it named.
- Nothing ended a pause of up to six hours for an owner who had raised the receiver's limit.

## Decisions

### What waits is a state of the kept delivery

- **A delivery is `waiting`, `parked` or neither.** `waiting`: it has a job and has not had its turn. `parked`: it has no
  job, since its endpoint is disabled. Neither: it had its turn, or was given up. It is `waiting` from the moment it is
  kept, and its job is queued in the same transaction.
- **An attempt of the retry schedule clears the state** in the transaction that records it, except a `429`, which makes the
  delivery `waiting`. A retry after a failure is therefore not counted as waiting: the endpoint's failure shows it. A
  Redelivery is not the delivery's turn and leaves the state as it is.
- **What waits is counted from the deliveries**, through an index over those that have a state, never from the queue.

### A disabled endpoint keeps what waits for it

- **A job that finds its endpoint disabled parks the delivery and ends**, with no request and no attempt. It parks only if
  the endpoint is still disabled in that transaction, which holds the endpoint's row. Otherwise the job goes on, so an
  enable at the same moment leaves nothing parked.
- **An enable queues again what waits for the endpoint, the oldest first.** One job, queued with the enable and called a
  Requeue, works in two passes, in batches. The first takes back the delivery jobs that sleep: it deletes each from the
  queue and parks its delivery, in one transaction. The second, once the first has found all of them, moves the parked
  deliveries to `waiting` and queues their jobs, in one transaction too. So the order is that of the deliveries, whatever
  each of them waited for. If the endpoint is disabled again, what is left stays parked.
- **A Requeue sends nothing twice**, also when it runs again or beside another. It deletes a job only while it still sleeps,
  under the lock of its row, and leaves one that came due, runs or ended. A job queued by a Requeue of the same generation
  is not taken back.
- **A second Requeue looks again at the jobs that were under way.** One of them may have read the endpoint before it started
  anew, and be put off for the pause that was just ended. When the first Requeue finds such jobs it queues another, which
  comes back every ten seconds until all of them have ended, and takes back what was put off.
- **The job of a delivery is unique by the endpoint's health generation too**, which each enable raises: river counts the
  completed jobs, so the second job of a delivery needs an argument that differs. A delivery whose job of the generation
  has ended had its turn since, and waits for nothing. The job queued with the delivery
  carries none, so that a dispatch that is retried meets it whatever happened to the endpoint since.
- **An enable starts a new retry schedule**, as it starts a new failure run: a delivery that waits for its next try after a
  failure is taken back as well, and goes out at once.
- **An event is sent to the endpoints that are enabled when it is fanned out.** Disabling still means "send me nothing":
  what happens meanwhile has no delivery, and is not sent later (ADR 0345).

### The 72 hours run from when the delivery was kept

- **No request is made for a delivery 72 hours after it was kept**, whichever job it has and whatever it waited for. The
  schedule of ADR 0039 made its last attempt after that time, and a delivery that was held only for want of a worker
  waited on (ADR 0416). An HTTP step and a Rule's HTTP Action keep both.
- **What is given up stays in the attempts.** A delivery that is given up during a pause keeps the refusal as its attempt,
  as before. Any other keeps a failed attempt of the kind `expired`, for which no request was made. Its owner finds it
  there and can redeliver it. Neither is a failure of the endpoint.
- A delivery parked for longer is given up by the enable, not before: until then the owner may delete the endpoint, or
  leave it.

### The end of a pause is kept beside the failure run

- **The transaction that records the refusal of a delivery writes until when the receiver is paused** in the endpoint's
  health ([[0168-state-written-by-jobs-lives-beside-the-edited-row]]), so a pause moves no revision and writes no Audit
  entry. The status of the answer is kept with it, since a replica that did not hear it gives a held delivery up with
  that refusal. The gate stays in the memory of a replica. A delivery reads its endpoint before each call, so a replica
  that did not hear the refusal learns of the pause there.
- **A `503` with a `Retry-After` that can be read pauses as a `429` does**, with the same limits. The call that got it is a
  failure all the same: it is recorded, spends its attempt and extends the failure run, so that an endpoint that never
  recovers is still disabled. A call held by that pause does none of that, and one given up while it is held is no failure
  of the endpoint. A `503` without the header pauses nothing.
- **Changing the URL or enabling the endpoint ends the pause**, and raises the health generation. A replica that sees a
  newer generation of an endpoint than it has seen before forgets the pause of its receiver, and learns nothing from a
  refusal of a call made before, whoever made it.
- **An enable ends the pause for every endpoint of the Workspace with the URL.** The pause is the receiver's (ADR 0416): one
  that stayed with another endpoint would hold the enabled one again. The enable clears their stored pauses and raises
  their generations too, under the Workspace lock. That moves their revisions, and writes no Audit entry of theirs. Each
  delivery brings the generations of all the endpoints with its URL, read together, so that a replica never takes one
  endpoint's old pause for a new one. A new URL ends nothing for the endpoints that keep the old one.
- **What the pause put off goes out at once.** Ending the pause would otherwise leave it asleep for up to six hours. A new
  URL queues a Requeue too, and so does an enable for the other endpoints of the URL. It leaves a retry after a failure
  its time: only the endpoint's own enable starts the schedule anew.
- **Only the refusal of a delivery is shown on the endpoint.** A pause heard by an HTTP step or a Rule's HTTP Action of the
  same URL holds the deliveries too, as before.

### A Redelivery waits for the pause, and then goes first

- **It goes through the gate**: held during a pause, counted among the receiver's calls and held for want of a worker. Its
  job is put off, and its one attempt is not spent.
- **It goes before the deliveries that wait** when the pause ends: a person asked for it. In the gate it does not stand
  in the line of the pause, and comes back when the pause ends. Held for want of a worker, Redeliveries have a line of
  their own there, beside that of the deliveries. In the queue its job has river's first priority and the delivery job the
  second.
- One that has waited for 72 hours since it was asked for is given up, with the refusal as its attempt: that is, one a
  pause still holds then. One held only for want of a worker was refused by nobody and waits on.
- **A refusal of its attempt stores the pause**, and leaves the failure run as it was. A Requeue takes a held one back and
  queues it again at once, with the time it was asked for.
- **A disabled endpoint refuses it, as before. One accepted before the endpoint was disabled is not lost**: its job parks
  the delivery, which is sent after the enable with the others. A delivery that waits already is left as it is. One kept
  more than 72 hours ago would not be sent then, so it is given up at once, with a failed attempt of the kind `expired`.
- A test delivery stays outside the gate, and changes nothing.

### What the owner sees

- The endpoint has `pausedUntil` wherever it is shown, `null` with no pause and once the time has passed, and
  `waitingDeliveries` on the single resource: the deliveries `waiting` and `parked`.
- Needs attention has the kind `webhookDeliveriesLate`, a notice, while the endpoint is enabled and a `waiting` delivery
  was kept more than 24 hours ago. That leaves two days to raise the limit. A disabled or a failing endpoint has an item
  or a state of its own. As every notice it is not published as `needs_attention.opened`
  ([[0187-what-needs-attention-reaches-a-webhook-endpoint-that-asks-for-it]]).
- A pause sends no email: a receiver with an ordinary limit pauses often.

## Considered options

- **Count what waits from the queue.** The queue holds no parked delivery, river's rows are not ours to index, and a job
  that waits for a retry looks the same as one that waits for a pause.
- **Keep the job of a disabled endpoint and put it off again and again.** Each delivery of a long backlog would come back
  only to find the endpoint disabled, for as long as it is.
- **Queue the parked deliveries inside the enable.** A backlog of many thousands would hold the Workspace lock and the
  owner's request.
- **Share the gate between replicas in the database.** Each call would write a shared row. Only the end of the pause has to
  be shared.
- **Wake the jobs that sleep instead of taking them back.** river's retry of a job also revives one that completed meanwhile,
  which sends the delivery twice, and a woken job keeps its spent attempts and its place in the queue.
- **Read the generation again before a delivery is put off.** The enable may still commit between that read and the end of the
  job.
- **A button that ends a pause.** Disabling and enabling the endpoint does it, and already means "start anew".

## Consequences

- The migrations only add columns and an index. The previous release runs on the new schema: it keeps deliveries with no
  state, and leaves the parked ones parked until the new release returns.
  It does not know the kind `expired`, so it fails to list the attempts of an endpoint that has one of them: what a
  release wrote is not promised to the one before it ([[0368-a-removal-takes-two-releases]]).
- An attempt is recorded before its job ends. A process that dies between the two sends or gives up the delivery again,
  as before, and the receiver drops the second request by its `webhook-id`.
- A parked delivery is deleted with the others, 30 days after it was kept, with its Contact at an Erasure, and with its
  endpoint.
