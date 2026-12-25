---
status: accepted
build: done
---

# One alert above the page, and what needs attention in the navigation

> Supersedes [[0214-the-overview-points-to-needs-attention-in-an-alert]]. Amends
> [[0209-needs-attention-is-a-page-and-the-overview-only-points-to-it]] (the overview's pointer, the
> neutral badge) and [[0219-needs-attention-sits-at-the-foot-of-the-navigation]] (the same badge).

> **Amended by [[0352-the-sidebar-reads-from-the-workspace-to-the-person]]:** on a wide screen the sidebar
> is always shown, so only the burger of a narrow one carries the dot.

## Context

A held Workspace showed two yellow outlined boxes in a row on the overview: the Staff hold's banner
above the title and, below it, the alert that counts what needs attention. They read as one problem
said twice, though a Staff hold is never an item of Needs attention. The second repeated the count and
the link the navigation already carries on every page.

The banner said why the sending stopped last, in bold, under a paragraph that restated its title.
Cloudscape keeps an alert's description to one or two sentences and shows an action as a button.

## Decision

- **An alert above the page is for a state of the whole Workspace** that stops or will stop its work: a
  suspension, a Staff hold, the grace of a Two-factor requirement. A count of open items is not one.
- **The overview says nothing of Needs attention.** The navigation does, on every page: the entry's
  badge is yellow, one color whatever the severity, so it still does not rank the items (ADR 0209).
- **A hidden sidebar leaves its count to the burger**: a yellow dot, and the count in the button's name
  for a screen reader. In the settings, whose sidebar has no entry of Needs attention, there is none.
- **The hold's banner is the setter's message** under the title, and a button when the setter gave an
  action URL. The core adds no paragraph of its own, so the message says both why the sending stopped
  and what happens to what waits. The banner keeps `Alert`'s default variant.

## Considered options

- **A button with the count at the right of the overview's title**: seen in a prototype, rejected, a
  second place for what the navigation says.
- **One alert for both**: seen in the same prototype, rejected, the items read as the reason of the
  hold, and without a hold the alert is back.
- **The neutral badge of ADR 0209 alone**: rejected, at the foot of the sidebar it is easy to pass
  over once the overview no longer points to it.
