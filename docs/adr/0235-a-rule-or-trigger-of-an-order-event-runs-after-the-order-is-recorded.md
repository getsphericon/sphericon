---
status: accepted
build: [2467, 4104]
---

# A Rule or Trigger of an order Event runs after the Order is recorded

> Amends [[0101-a-domain-event-is-a-river-job-for-each-consumer-that-wants-it]] (the producer fans out
> to every consumer, which run in any order) for the order Events, and serves
> [[0162-a-condition-tests-a-contacts-orders-and-their-lines]] (the `order` test).

> **Amended by [[0355-orders-are-read-only-from-what-the-shops-server-reports]]:** an order Event of
> the tracker has no orders job, so its Rules and Triggers are queued at publish.

## Context

An order Event (`Order Completed`, `Order Updated`, `Order Refunded`, `Order Cancelled`) is published
with one River job for each consumer that wants it (ADR 0101): the orders consumer, which records it
into the Workspace's Orders, the Rules and the Automation Triggers among them. The jobs run
concurrently and in any order.

The `order` test of ADR 0162 reads the Contact's Orders. A Rule on `Order Completed` whose Condition
is "at least 2 Orders" tags a repeat buyer only when the orders consumer happens to run first;
otherwise it reads the Contact before the Order exists and misses the Order that fired it. A Branch of
an Automation that an `Order Completed` started has the same race. Its `event` test does not, since
`Publish` writes the Event row before the jobs.

Klaviyo's flow filters, checked when a `Placed Order` starts a flow, count the order that started it.
Customer.io updates segments asynchronously and advises a delay before a campaign checks one: the
race, left to the user.

## Decisions

- **For an order Event, the orders consumer queues the Rules and the Automation Triggers.** The
  producer queues only the orders consumer's job for them; that job, in the transaction that records
  its outcome, inserts the Rule and Trigger jobs the producer would have inserted, with the same
  filters (a loaded history still starts no Rule and no Automation). A Rule's and a Branch's `order`
  test then reads the Order of the Event that started it. Which Events wait is one rule of the job
  runner, those the orders consumer wants: the Rules, the Triggers and the Result credit of an Order
  Completed (ADR 0404) leave them to it, and one function queues what waited.
- **Whatever the outcome.** The Rule and Trigger jobs are queued when the Event is recorded, held
  until its `Order Completed` comes, an identical repeat, or refused as a conflicting one, and when
  the recording fails and no attempt follows (its last one, or a refusal by the Orders module). The
  use case that records an Order is given the job's attempt and then queues them itself, in a
  transaction of its own that outlives the job's context, with no Result credit. A Rule reacts to the
  Event, which is stored; it is
  not a reaction to a change of the Order, and a failure to record the Order must not swallow it.
- **Only the order Events.** Every other Event keeps ADR 0101's fan-out. Webhooks, audit and export
  of an order Event stay queued by the producer: none of them reads Orders.

## Consequences

- An order Event's Rules and Triggers start one job later than they did.
- **A job River's rescuer discards is the one outcome that queues nothing.** The rescuer finds a job
  stuck running (its worker died) and discards it past its attempts without running the worker, so
  nothing of ours runs and River emits no event for it; there is no River mechanism to hang the
  reactions on, and a sweeper of our own is not built for it. The Event's Rules and Triggers are then missed,
  as they were when the producer's own insert was lost.
- The event bus knows nothing of this: the filters of the consumers that wait are the job runner's,
  and leave out the Events the orders consumer wants.

## Rejected

- **Leaving the race, documented**: a Rule that reads Orders would be right only by luck of the job
  order, and nothing would show when it was not.
- **The orders consumer as a synchronous subscriber in the publishing transaction** (as ADR 0114 does
  for the SMS stop): every order Event's intake would take the Workspace's Orders lock, and a failure
  to record an Order would refuse the Event itself.
- **No `order` test in a Rule or a Branch**: it would take away the reaction to a second Order, the
  case the test is most wanted for.
