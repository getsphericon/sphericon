---
status: accepted
build: done
---

# Needs attention sits at the foot of the navigation

> Amends [[0209-needs-attention-is-a-page-and-the-overview-only-points-to-it]] (the page's entry
> right below the overview in the Workspace navigation).

> **Amended by [[0275-one-alert-above-the-page-and-attention-in-the-navigation]]:** the badge is yellow,
> and ADR 0214's alert on the overview is gone.

> **Amended by [[0352-the-sidebar-reads-from-the-workspace-to-the-person]]:** the entry and the settings
> end the navigation, inside its scroll, and the person's menu is at the foot.

## Context

ADR 0209 put the entry of Needs attention right below the overview in the Workspace navigation,
with the count of its rows in a neutral badge. The navigation lists the sections where the work is
done: people, Broadcasts, emails, workflows, reports. Needs attention is none of them: it is a state
of the whole Workspace, and ADR 0214's alert already carries it on the overview, the page a person
lands on. At the foot of the sidebar stands what is apart from the sections, the settings.

## Decision

- **The entry sits at the foot of the sidebar**, right above the settings, outside the scroll of
  the sections. It is always there and keeps its neutral badge with the count of the page's rows,
  absent while the page holds none, as ADR 0209 says; inside the settings area, whose own sidebar
  replaces the Workspace's, it is not shown, as the settings entry is not.
- The header's search lists Needs attention among the pages it goes to.
- The rest of ADR 0209 stands, and ADR 0214's alert on the overview with it.

## Considered options

- **The entry right below the overview** (ADR 0209): rejected, it took the second place of the
  sections for something that is not one, while the overview's alert already leads with it.
- **A control in the header with the count**: rejected, the header holds the search, the
  Workspace switcher and the account, and a second count beside the overview's alert adds an icon
  that says nothing while the page is empty.
- **No entry at all**, the overview's alert as the only way in: rejected, ADR 0209 keeps the page
  reachable while it is empty, to say why.
