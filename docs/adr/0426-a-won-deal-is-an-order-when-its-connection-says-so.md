---
status: accepted
build: [4394]
---

# A won deal is an Order when its Connection says so

Amends [[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]] and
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
- **Each winning is an Order of its own**, named by the deal and the time it was won. A deal that leaves Won cancels its
  Order, which stays final ([[0386-a-stores-order-report-is-compared-with-what-is-known-of-the-order]]). Won again, it is
  a new Order.
- **Such an Order is like any other**: it feeds revenue, Conditions and the credit of messages. The setting says so before
  it is turned on.
- **It counts from the moment it is turned on.** Turned off, it makes no more Orders and removes none.

## Considered options

- **Always count won deals.** A company with a store would see its revenue doubled with no action of its own.
- **Match a deal with a store's order** by person, amount and time. A guess about money.
- **A second kind of revenue.** Every report and Condition would have to choose between two meanings.
- **Let a cancelled Order come back** when a deal is reopened. It would undo the finality other reporters rely on.

## Consequences

- A change of the amount after the deal was won reaches the Order only from a CRM that reports it.
- HubSpot and Salesforce report no deals yet; their adapters gain them.
