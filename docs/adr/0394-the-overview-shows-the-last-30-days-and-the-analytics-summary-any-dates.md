---
status: accepted
build: done
---

# The Overview shows the last 30 days, and the analytics' Summary any dates

Amends [[0377-a-report-in-the-console-is-read-over-any-dates]] (the Overview took any dates),
[[0211-workspace-analytics-are-per-channel]] (the analytics section had no revenue page and opened on
a Channel's report) and [[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]]
(the Overview showed revenue over any dates).

## Context

The Overview answers how things are now, and the analytics section is where a Member studies a period.
Both had the same control of dates. On the Overview it governed only a part of the page: the Setup
checklist and the Sends are live, and the control stood in the middle, over the Channels.

It could not just go: the revenue and the Channels side by side were on the Overview alone, so without
the control no page of the console would say what November brought.

## Decision

- **The Overview shows the last 30 days and has no control of dates.** It names the period beside the
  Channels' heading. The previous 30 days stay under every figure (ADR 0073). Its URL holds no period.
- **The analytics section has a Summary, its first report**: the Channels table and the revenue of the
  Overview, over the section's period. `/analytics` opens on it, whichever Channels the Workspace uses.
- **The Overview links to the Summary** from the Channels' heading, with its own 30 days.
- **The two pages share their blocks and their reads**, so the same period shows the same figures.
  `/ui` does not change.

## Considered options

- **Keep the control on the Overview.** Other email tools have one on their home page, and their home
  page is their report. Here the section is a click away, and two places to pick dates leave a Member
  asking which one to use.
- **Remove the control and add no page.** The revenue of any period but the last 30 days would be in
  `/api` alone.
- **A Revenue report without the Channels.** The Channels compared over any dates would still be
  nowhere, and most Workspaces send no Orders, so the section would gain a page that is empty for them.

## Consequences

- The Contacts stay on the Overview alone: New people already reads them over any dates.
- A link to the Overview that names a period opens the last 30 days.
