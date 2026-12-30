---
build: [2610, 2631]
---

# A repeated Order fact repeats its lines

## Context

[[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]] refuses a repeat of a financial
identity that changes the amount, currency, kind or occurrence time, and corrects a purchase only by a new
`Order Updated`. A Condition tests an Order's lines ([[0162-a-condition-tests-a-contacts-orders-and-their-lines]]). If the
comparison left the products out, a repeat of an `Order Completed` that names other products would be taken as
identical: the first lines would stay and the new ones be dropped without a word. GA4 and Amplitude keep the first
of two events with one identifier silently; ADR 0064 chose to refuse a conflicting money fact instead, and the lines
carry the same weight in a Condition.

## Decisions

- **The lines are part of the fact a repeat must repeat.** A repeat of an `Order Completed` or an
  `Order Updated` under an accepted identity whose normalized lines differ from the lines of that same
  accepted fact (not the Order's current lines, which a later Update may have replaced) is a conflict,
  refused like a different amount. A correction of lines is a new `Order Updated`.
- **This is of a repeated Event.** A Connection's later report of an order with other lines is a correction of the
  purchase, not a repeat ([[0386-a-stores-order-report-is-compared-with-what-is-known-of-the-order]]).
- **The identity is scoped to the order's origin**, its system and its store or account when supplied
  ([[0294-direct-business-events-and-imports-share-a-connection]]), so order 42 of another store repeats nothing.
- **A side that says nothing of lines agrees with any.** A fact or a repeat without `products`
  claims nothing about lines, so it matches either way, and the accepted lines stay. An explicit list,
  the empty one included, is a claim.
- **Lines are compared normalized.** The comparison reads the lines as `LinesOf` keeps them, with
  numbers compared as numbers (`1` equals `1.0`) and the order of the list kept. The accepted
  identity stores the lines' digest beside the financial fingerprint, so the comparison needs no
  reading of the fact.
