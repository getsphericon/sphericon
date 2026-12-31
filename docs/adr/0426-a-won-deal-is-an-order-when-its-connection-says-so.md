---
build: [4394]
---

# A won deal is an Order when its Connection says so

Builds on [[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]] and
[[0355-orders-are-read-only-from-what-the-shops-server-reports]]: a CRM's won deal can report an Order too.

## Context

A company that sells through a CRM has its revenue in won deals. The app records `Deal Won` as an ordinary Event, so such a
company sees no revenue. A company with a store and a CRM may have one purchase in both.

## Decisions

- **A setting of the Connection, "Count won deals as Orders", off by default.** The console warns when the Workspace
  already has Orders of another origin: the same purchase would count twice, and the app does not try to match them.
- **The contract types a won deal**: its ID, the time it was won, its amount and its currency, alike for every CRM. A won
  deal without an amount or a currency is recorded as an Event and makes no Order, and the Connection says how many were.
- **The app makes the Order, not the adapter**, from any Provider that reports won deals, in the terms of the order Events.
  Its origin is the Connection's ([[0294-direct-business-events-and-imports-share-a-connection]]).
- **Each winning is an Order of its own**, named by the deal and the time it was won, in the CRM's account: a callback, a
  read and another Connection to the same account tell of the same one. A deal that leaves Won cancels its
  Order, which stays final ([[0386-a-stores-order-report-is-compared-with-what-is-known-of-the-order]]). Won again, it is
  a new Order.
- **The reports of a deal may be processed in any order.** The app keeps when each deal was won and when it left Won. A
  winning ends at a leaving not before it or at a later winning. Of those known when the winning is told, the earliest in
  time ends it, in whatever order they were reported. When none is known yet, the first one reported ends it, and an
  earlier one told after that does not move the end: a cancellation is final. A leaving needs no person.
- **Such an Order is like any other**: it feeds revenue, Conditions and the credit of messages. The setting says so before
  it is turned on. The Order of a deal won before the first import of deals began is history and starts no Automation
  ([[0399-what-a-stream-reads-after-its-connection-is-live-and-a-phone-names-a-person]]).
- **It counts from the moment it is turned on, by the time a deal was won**, not by when that is reported: the first
  read of a CRM brings years of deals, and only those won since that moment make Orders. Turned off, it makes no more
  Orders and removes none: a deal that leaves Won meanwhile cancels nothing. Turned on again, it counts from that
  moment, and what was won or left Won while it was off changes no Order, also when a read of the CRM's history tells it
  then. A deal that left Won while it was off and is won after it is on again does end its old Order, as any later
  winning does: the new one takes its place. Saving the setting as it is does not move the moment.
- **What a report says of a deal is taken also when its person is refused**, for an email that is none. The Event is not
  recorded, the refusal is shown, and the Order is of nobody: a CRM names a person by email alone. A name that is too long
  refuses nobody: it is left out, and the Order is of the person.
- **A report in another currency than its Order changes nothing and is shown**: among the deliveries of a callback, or as the
  skipped record of an import.
- **The Connection says when no deals arrive**, for want of a topic subscription or an Import stream that tells of them. The
  setting can be on all the same.
- **Who may manage Integrations may change it** (`integrations:manage`), as every other setting of a Connection.
- **An amount an Order cannot be of is no amount**: one with more decimals than its currency has, or a currency that is
  not one of ISO 4217. The deals without an Order are counted from the winnings kept, so no report waits for a counter.

## Considered options

- **Always count won deals.** A company with a store would see its revenue doubled with no action of its own.
- **Match a deal with a store's order** by person, amount and time. A guess about money.
- **A second kind of revenue.** Every report and Condition would have to choose between two meanings.
- **Let a cancelled Order come back** when a deal is reopened. It would undo the finality other reporters rely on.

## Consequences

- A change of the amount after the deal was won reaches the Order only from a CRM that reports it.
- A CRM that is read and not called back tells a deal's whole history at each read, so a turn is told many times.
- A deal deleted in the CRM keeps its Order: no adapter reports a deletion.
