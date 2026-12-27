---
status: accepted
build: done
---

# Money is an exact decimal in the currency's main unit

Amends [[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]] (how an amount is stored, and
where the decimal places of a currency come from) and
[[0191-revenue-per-recipient-is-attributed-revenue-over-the-same-tracked-messages]] (the unit its figures are answered in).

## Context

An amount was stored and answered as an integer in the currency's minor unit. Such a number means nothing by itself: 1000000
is 10,000 or 1,000,000 HUF, by how many decimal places the reader believes HUF has. There is no one answer. The server took
the places from `golang.org/x/text`, the console from the browser's `Intl`, and the two differ for eight currencies. An Order
of 10,000 HUF was shown as 1,000,000 HUF and one of 10,000 RSD as 100 RSD. A Segment's revenue bound was off by the same
factor.

Neither source is meant for this. Both follow CLDR, which says how a currency is usually displayed, and ECMA-402 leaves
the number to the browser. ISO 4217 gives HUF two places and `Intl` none. Every client of the API would meet the same trap,
and so would the database: an update of the table changes what each stored row is worth.

An Order arrives with its amounts in decimals, from an order Event and from a Connection alike. Only we turned them into
something else.

## Decision

- **An amount is an exact decimal in the main unit of its currency, wherever it is.** The database holds it as `numeric`
  (`order_facts.total`, `order_movements.change`), and sums and comparisons run on that. A stored Condition holds its bound as
  the decimal string it was written with. Nothing stored needs a table of decimal places to be read.
- **In Go an amount goes with its currency**, as a `money.Amount` (`internal/kernel/money`). Amounts in two currencies do
  not add.
- **The API writes an exact amount as a decimal string**, with all the places the currency has: `"1234.00"` for USD,
  `"1234"` for JPY. Its currency is in the same response. This holds for `/ui`, `/api` and `/mcp`.
- **An amount a client sends may leave out trailing zeros.** One with more places than its currency has is refused, not
  rounded, as in an order Event. The refusal names the field.
- **An average is a number in the main unit.** Revenue per recipient, the revenue a Split compares and the revenue per
  Contact of a Control group are estimates, with an interval around them. They stay `float64` and are not rounded.
- **An order Event keeps its `total` as a JSON number**, as the RudderStack spec has it.
- **The decimal places are asked for twice: to check an amount that comes in, and to pad one that goes out.** They come from
  ISO 4217 through `github.com/bojanz/currency`, whose table is generated from the list of the standard's maintenance agency.
  `internal/kernel/money` is its only importer.
- **The console converts nothing.** `Intl.NumberFormat` takes the decimal string and words it for the reader. An input shows
  the string itself, since `Intl` rounds HUF to whole forints.

`ConnectionAccountBalance.amount`, what a Provider reports of its own account, is in the main unit already. It stays.

## Considered options

- **The minor unit in the database, decimals only in the API.** It mends what is shown. A stored row still depends on the
  table that was in force when it was written, and an update of the table silently changes it by a factor of 10 or 100.
  Integers bought nothing for it: over two million rows a `numeric` column takes the same space, and its sums took about as
  long.
- **The minor unit everywhere, with one table generated for Go and TypeScript.** It leaves every other client to find a table
  of its own. Stripe and Adyen each publish one, and each departs from ISO 4217 for some currencies.
- **The minor unit with its number of places beside it**, as commercetools does. It is enough to show an amount, not to send
  one: a client writing a Condition has no answer to read the places from.
- **A decimal as a JSON number.** Most parsers read it as a binary float.
- **`github.com/Rhymond/go-money`.** Its places are right, but it lacks currencies in use, ZWG among them, and it holds the
  minor unit.
- **A decimal library in the console.** It does no arithmetic on money that must be exact.

Shopify and Medusa answer in decimals too; Medusa moved to them from the minor unit.

## Consequences

- The change breaks clients of `/api`. It is made in the current version, before the API has clients to keep, so no second
  version is served.
- The amounts are in new columns, which start empty (ADR 0200, ADR 0368): the revenue of Orders recorded before is zero. The
  old `amount` columns are dropped a release later. A Condition with an integer bound has to be written again.
- Five codes the server refused are accepted: MRU, SLE, VES, XCG and ZWG. A revenue bound in a code ISO 4217 does not
  have is refused, where any three capitals passed.
- Codes withdrawn from ISO 4217, such as BGN and HRK, are refused, so a Backfill cannot load Orders made in them.
- The Analytics store of the Enterprise Edition copies the Movements, so its copy changes its type with this one.
