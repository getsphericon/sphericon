---
status: accepted
build: [2610, 2631]
---

# A repeated Order fact repeats its lines

> **Amended by [[0386-a-stores-order-report-is-compared-with-what-is-known-of-the-order]]:** a Connection's later report with other lines is a
> correction of the purchase, not a repeat. The rule below still holds for a repeated Event.

> **Amended by [[0294-direct-business-events-and-imports-share-a-connection]]:** an Order's
> external ID is scoped to its originating system and stable store or account when supplied. A
> Workspace can select the authoritative feed for new facts about that origin.

> Amends [[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]]: what an
> identical repeat of a financial identity compares, now that an Order keeps its lines
> ([[0162-a-condition-tests-a-contacts-orders-and-their-lines]]).

## Context

ADR 0064 refuses a repeat of a financial identity that changes the amount, currency, kind or
occurrence time, and corrects a purchase only by a new `Order Updated`. Its comparison leaves out the
products, which then fed no figure. Since ADR 0162 a Condition tests an Order's lines, and a repeat of
an `Order Completed` that names other products is taken as identical: the first lines stay and the
new ones are dropped without a word. GA4 and Amplitude keep the first of two events with one
identifier silently; ADR 0064 already chose to refuse a conflicting money fact instead, and the lines
now carry the same weight in a Condition.

## Decisions

- **The lines are part of the fact a repeat must repeat.** A repeat of an `Order Completed` or an
  `Order Updated` under an accepted identity whose normalized lines differ from the lines of that same
  accepted fact (not the Order's current lines, which a later Update may have replaced) is a conflict,
  refused like a different amount. A correction of lines is a new `Order Updated`.
- **A side that says nothing of lines agrees with any.** A fact or a repeat without `products`
  claims nothing about lines, so it matches either way, and the accepted lines stay. An explicit list,
  the empty one included, is a claim.
- **Lines are compared normalized.** The comparison reads the lines as `LinesOf` keeps them, with
  numbers compared as numbers (`1` equals `1.0`) and the order of the list kept. The accepted
  identity stores the lines' digest beside the financial fingerprint, so the comparison needs no
  reading of the fact.
