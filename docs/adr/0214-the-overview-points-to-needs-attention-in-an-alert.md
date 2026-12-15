---
status: superseded by ADR 0275 (the overview says nothing of Needs attention; the navigation does)
build: done
---

# The overview points to Needs attention in an alert

> Amends [[0209-needs-attention-is-a-page-and-the-overview-only-points-to-it]] (the overview's
> pointer to the page had no card and no colour).

## Context

ADR 0209 moved the items of Needs attention to a page of their own and left the overview one
neutral sentence with the count and a link, with no card and no colour. On the overview, a plain
line of linked text above the cards reads as a caption and is easy to pass over, while it is the
one thing on the page that asks the person to act. `docs/standards/ui.md` keeps an alert for a
state the person has to know about now, which an open item of Needs attention is.

## Decision

- **The pointer is an alert**: Mantine's `Alert`, yellow in its `outline` variant with a warning
  icon, the same whatever the severity of the items, holding the one sentence with the count ("3
  things need your attention") and a link to the page ("Review").
- The rest of ADR 0209 stands: the sentence names no item, the count is the page's rows, the alert
  is absent while nothing is open, and severity reaches the console as the page's order alone.

## Considered options

- **The plain sentence of ADR 0209**: rejected, it does not read as something to act on.
- **The theme's colour with an info icon** (the alert's default): rejected, its blue fill is the
  colour of the selected item of the navigation beside it, and an open item is a problem, not
  information.
- **A colour by severity** (yellow or red while an item blocks sending): rejected for the reason
  ADR 0209 gives, it alarms a marketer over a disabled Webhook endpoint as much as over stopped
  mail.
- **The items themselves on the overview**: rejected by ADR 0209, and not reopened here.
