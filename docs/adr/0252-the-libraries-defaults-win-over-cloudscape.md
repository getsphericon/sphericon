---
status: accepted
build: done
---

# The libraries' defaults win over Cloudscape

> Amends [[0091-ui-patterns-follow-cloudscape-rendered-in-mantine]]: adds an order between its two
> sources and says when `ui.md` may depart from Cloudscape.

ADR 0091 takes Cloudscape's rules and renders them with Mantine, but does not say which one wins when
they disagree. Bringing `ui.md` in line with Cloudscape raised that case: a rule such as Cloudscape's
underlined link in a table's first column can be met only by restyling or reconfiguring a Mantine
component, and a screen that restyles Mantine is what `CODING_STANDARDS.md` already forbids (no
custom CSS, theming through the theme). Cloudscape's focus on the top-most error after a failed
submit needed code of our own over TanStack Form, and that code brought back the press that misses
a moving button which ADR 0228 removed. `ui.md` also held rules of our own that departed from
Cloudscape with no reason given (red destructive actions, a failed submit that
focuses nothing).

## Decisions

- **The order is the library's default, then Cloudscape, then a rule of our own.** The libraries
  are those the frontend is built on: Mantine (`@mantine/data-grid` and every other Mantine package),
  TanStack Form, TanStack Router and TanStack Query.
- **No code of ours is layered over a library to meet Cloudscape.** A screen never changes a
  component's default behavior or look, and the app adds no behavior a library does not have by
  default. Where Cloudscape asks for what the library does not do, `ui.md` keeps the library's
  default and says so beside the rule. A prop the component offers for the purpose (a `variant`, a `color`
  the theme defines, a slot) is the component's own API, not a change of its default; restyling it,
  overriding its handlers or turning on an opt-in behavior the rule does not need is.
- **A rule of our own that contradicts Cloudscape stands only with its reason written beside it** in
  `ui.md` ("A departure from Cloudscape, …"). One without a reason is removed and the code follows
  Cloudscape, within the first rule.

## Considered options

- **Cloudscape first, restyling Mantine or adding code over the libraries where needed.** Rejected:
  it brings back custom CSS and per-screen overrides, every upgrade would have to be checked against
  them, and an addition can break what the library already does (the focus on the top-most error
  above).
- **Keep rules of our own without a reason.** Rejected: nothing tells a reviewer whether such a rule
  is a decision or an accident, which is the problem ADR 0091 set out to solve.

## Consequences

- Reviews against `ui.md` (rule 17 of `docs/standards/review-rules.md`) also check that a change
  does not override a library's default or add behavior over it.
- Where a library's default and Cloudscape disagree, the app looks and behaves as the library does,
  and `ui.md` names the difference. A failed submit focuses nothing, as TanStack Form does.
- A list's whole-row click stays, with its reason beside the rule in `ui.md`: it is the data grid's
  own `onRowClick` and `highlightOnHover`, not code over the grid, and the row is a larger target
  than its name, as in Gmail, Linear or Stripe. A selection of rows comes by the grid's checkbox,
  only with an action on it, and leaves the row's click as it is. The row shows the pointer as Mantine's own
  row-click demos set it (`styles={{ tbody: { cursor: 'pointer' } }}`), and its name reads as the
  row's text through Anchor's own props (`c`, `underline`): the row, not its name, is the target.
