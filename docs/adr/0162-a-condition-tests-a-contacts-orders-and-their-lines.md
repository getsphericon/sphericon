---
status: accepted
build: [2469, 2470, 2471]
---

# A Condition tests a Contact's Orders and their lines

> **Amended by [[0215-facts-are-never-deleted-by-age]]:** order Events no longer expire; the conditions keep reading Orders.

> **Amended by [[0180-a-property-test-runs-in-postgres-as-one-sql-json-path]]:** a line filter is the Event filter's grammar over the line's keys, with every
> operator under `and`, `or` and `not`, run as one SQL/JSON path.

> **Extended by [[0235-a-rule-or-trigger-of-an-order-event-runs-after-the-order-is-recorded]]:** a
> Rule's or a Branch's `order` test reads the Order whose Event started it.

> Amends [[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]] (an Order
> keeps its lines) and completes what
> [[0153-a-conditions-event-test-filters-the-events-it-counts-by-their-properties]] left to Orders.

## Context

A Workspace's shop reports purchases through order Events (ADR 0064), and an Order is the read model of
them: its purchase amount, currency, refunds and cancellation, kept as long as the reports need it,
independently of Event retention. No Condition reads it. "Bought in the last 90 days", "spent more than
500", "has not ordered since spring" and "bought product Y" can only be approximated by counting order
Events: a count of `Order Completed` neither nets refunds nor drops a cancelled Order, and an Order
keeps no lines at all: the `products` of the spec live only in the Event's properties, a list that a
property filter does not enter. Email platforms that take shop data segment
by purchase activity (total spent, number of orders, product purchased) as conditions of their own.

## Decisions

- **A Condition has an `order` test that reads the Contact's Orders**, not their Events: the number of
  Orders, their net revenue, or the time of the last one, each optionally within the last N days, against
  a bound (`atLeast`, `atMost`, or a moment for the last one). "No order in 90 days" is a count of at
  most zero within 90 days. It is valid in every Condition, as a test of the Contact.
- **The window selects Orders by when they were placed**: the source time of their `Order Completed`.
  The revenue of an Order in the window is its net revenue now, so a refund made after the window
  still lowers it. "Spent 500 in the last 90 days" is about the Orders of those 90 days.
- **Only a cancellation takes an Order out.** A cancelled Order counts in none of the measures. A
  refunded Order, even one refunded in full, is still an Order: it counts in the number and the time of
  the last one with its net revenue, which may be zero, as a free Order's is. A test that wants paying
  Orders adds a revenue bound.
- **A revenue test names its currency.** The bound is an amount in one currency (`500 EUR`), and the
  test sums the net revenue of the Orders in that currency only; nothing is converted. The editor offers
  the reporting currency first. A change of the reporting currency changes no Condition, and a shop
  that sells in two currencies tests each. An Order in any currency counts in the number of Orders and
  the time of the last one.
- **An Order keeps its lines**: copies of the `products` of its latest `Order Completed` or
  `Order Updated` in source order, each with `product_id`, `sku`, `name`, `category`, `brand`,
  `variant`, `quantity` and `price`, the product keys of the spec that hold no personal data; nothing
  else of a product is copied. An `order` test may narrow the Orders it reads to those with a line
  matching a filter on these keys. "Bought Y" is an Order not cancelled with a line for Y; a refund
  does not take a line away, since a refund is not split by line. There is no product catalogue.
- **A line filter narrows the Orders, not the amount.** The revenue of the Orders with a line for Y is
  their whole net revenue: a refund is not split by line, and a line's `price` times its `quantity` is
  a gross amount that is not revenue. The editor says "revenue of Orders with…", not "spent on…".
- **An Order recorded before it kept lines has none.** Lines are copied when an order Event is recorded,
  and nothing fills the Orders already stored: until 1.0 no job carries an earlier release's rows
  forward ([[0200-until-1-0-a-migration-keeps-no-data-of-earlier-releases]]). An Order without lines
  matches no line filter; its number, revenue and time still count. There is no unknown: a test of an
  Order's lines is true or false.
- **RFM is composed, not built in.** Recency, frequency and value are three `order` tests in one Segment;
  a scoring of them is not part of this decision.
- **Erasure is unchanged.** An erased Contact's Orders stay anonymous for the revenue reports, and their
  lines, which hold no personal data, stay with them.

## Consequences

- The Order read model gains its lines, copied from the order Events recorded from then on; the Condition
  grammar gains the `order` leaf in the contract, its revenue bound an amount with its currency.
- An Order of a Visitor not yet identified has no Contact, so no Contact's `order` test reads it until
  the Visitor's Orders follow the Contact it is identified as.
- Glossary: the Order and Revenue entries.

## Rejected

- **Counting order Events in an `event` test**: an Update or a cancellation would have to be replayed
  in every query, a refund could not be netted, and `products` is a list a property filter does not
  enter.
- **A sum in the reporting currency, with a bare number**: a change of the reporting currency would
  change every revenue test's meaning without a word.
- **The revenue of the matching lines**: a gross amount, since refunds are not split by line.
- **Copying the whole product**: a shop may put anything into it, and the lines would no longer be
  free of personal data.
- **A product catalogue**: an entity of its own to sync from the shop, for tests a copy of the line
  already answers.
