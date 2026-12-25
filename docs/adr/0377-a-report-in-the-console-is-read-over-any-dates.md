---
status: accepted
build: done
---

# A report in the console is read over any dates

> **Amended by [[0394-the-overview-shows-the-last-30-days-and-the-analytics-summary-any-dates]]:** the Overview
> shows the last 30 days and has no control of dates.

Amends [[0370-an-agent-reads-the-workspaces-results-in-one-overview-over-dates-it-names]] (the console kept its windows)
and [[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]] (the overview showed revenue for 7, 30 or 90 days).

## Context

An agent can ask how November went, and a Member in the console cannot: its reports end today and are 7,
30 or 90 days long. The figures of the two then cannot be compared for any month but the last one.

## Decision

- **Every analytics report, the Workspace's overview and an Automation's report take a period of any
  dates**, with one control for the three. The analytics section keeps one choice for all its reports.
- **7, 30 and 90 days are presets of that control, and they stay ranges.** A link to the last 30 days
  shows the last 30 days on the day it is opened. Dates picked by hand do not move, even when they are the
  same as a preset's.
- **The limits are those of `/api`**: at most 366 days, none after today, compared with as many days just
  before.
- **The step of a series follows the length of the period**: a point per Report day up to 92 days, a point
  per week from Monday beyond. A point names its first and last day, as the first and the last week may be
  cut by the period. An Automation's report over `/api` has the same series.
- **Each report is read in one snapshot**, whose queries are planned for their own values (ADR 0370): a
  year of email took 3.2 s without it and 0.6 s with it, on a million emails.

## Considered options

- **A separate switch for the step.** One more control on every report, for a choice the length of the
  period makes well enough. The months are in `/api`.
- **The request always naming two dates.** The browser would have to work out today in the Workspace time
  zone from its own clock, and a clock ahead of the server's would be refused.
- **Any dates in the analytics section alone.** The overview links to its reports with its period, and an
  Automation's report is read next to them.

## Consequences

- An Automation's report no longer offers 14 days as a preset: the dates give it.
- An On-site form's report keeps its fixed 30 days.
