---
build: done
---

# A report in the console is read over any dates

An agent can ask how November went (ADR 0370), and a Member in the console could not: its reports ended today and were 7, 30 or
90 days long. The figures of the two could not be compared for any month but the last one.

## Decisions

- **Every analytics report and an Automation's report take a period of any dates**, with one control. The analytics section keeps
  one choice for all its reports.
- **7, 30 and 90 days are presets of that control, and they stay ranges.** A link to the last 30 days shows the last 30 days on the
  day it is opened. Dates picked by hand do not move, even when they are the same as a preset's.
- **The limits are those of `/api`**: at most 366 days, none after today, compared with as many days just before.
- **The step of a series follows the length of the period**: a point per Report day up to 92 days, a point per week from Monday
  beyond. A point names its first and last day, as the period may cut the first and the last week.
- **The Overview shows the last 30 days and has no control of dates.** It answers how things are now, and the control governed only a
  part of the page. It links to the Summary with its own 30 days.
- **The analytics section opens on its Summary**: the Channels table and the revenue of the Overview, over the section's period. The
  two pages share their blocks and their reads, so the same period shows the same figures.
- **Each report is read in one snapshot**, whose queries are planned for their own values (ADR 0370): a year of email took 3.2 s
  without it and 0.6 s with it, on a million emails.

An On-site form's report keeps its fixed 30 days.

## Considered options

- **A separate switch for the step.** One more control on every report, for a choice the length of the period makes well enough.
- **The request always naming two dates.** The browser would have to work out today in the Workspace time zone from its own clock, and
  a clock ahead of the server's would be refused.
- **The same control on the Overview.** We did this and dropped it. Other email tools have one on their home page, and their home page
  is their report. Here the section is a click away, and two places to pick dates leave a Member asking which one to use.
- **No control on the Overview and no Summary.** No page of the console would say what November brought.
- **A Revenue report without the Channels.** The Channels compared over any dates would be nowhere, and most Workspaces send no Orders,
  so the page would be empty for them.
