---
build: done
---

# Orders are read only from what the shop's server reports

## Context

An order Event ([[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]]) may come from
the tracker as well as from the external API. The collect key is public: it sits in the page of the customer's site.
ADR 0171 already treats what comes through it as a claim about a person, because whoever loads the page can send it.
An Order is a money fact: it feeds revenue, the credit of a Broadcast or an Automation, the Reporting currency and
the Conditions that test a Contact's Orders, and it is held to the first report of its `order_id`.

## Decisions

- **An order Event of the tracker is an ordinary Event.** It is recorded, starts Rules and Automations
  and is counted by an `event` test as any other Event of the browser. No Order, revenue, credit or
  Reporting currency comes from it, its properties are kept as sent, unchecked, and its reactions wait for no Order
  ([[0235-a-rule-or-trigger-of-an-order-event-runs-after-the-order-is-recorded]]).
- **Orders come from the shop's server**: the external API, an Event source and a Connection. A CRM's won
  deal is an Order too, when its Connection says so ([[0426-a-won-deal-is-an-order-when-its-connection-says-so]]).
- **A Visitor of the tracker is given no Order.** An Identify gives a guest's Orders to the Contact only
  through the Order Completed an Event source forwarded, since a tracker's Event reports none.

## Consequences

A shop that sends its orders only from the browser sees no revenue until its server, a customer data
platform or a Connection sends them. A shop that sends both keeps the browser's Event for its Automations
and the server's for its revenue; an Automation started by `Order Completed` then sees two Events, so such
a shop names the browser's differently.

## Considered options

- **Reading the tracker's order Events as the external API's are.** We did this and dropped it: whoever loads the
  page can send one, and an Order is a money fact.
- **An Order from the tracker as a claim the server's report replaces**: rejected. Every reader of an
  Order would need to tell the two apart, and a report would change under the reader's eyes when the
  server's fact arrives.
- **Refuse order Events on `/collect`**: rejected. The Event is a true signal of the browser, useful to
  start an Automation, and a refusal would drop it.
- **A Workspace setting that trusts the browser**: rejected. It would bring the whole of the problem back
  for whoever turns it on, with a second behaviour for every reader.
