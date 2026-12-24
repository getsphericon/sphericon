---
status: accepted
build: done
---

> **Amended by [[0377-a-report-in-the-console-is-read-over-any-dates]]:** the console's
> reports take any dates too.

# An agent reads the Workspace's results in one overview, over dates it names

Amends [[0211-workspace-analytics-are-per-channel]] (`/api` had no analytics).

## Context

"How did we do this month?" has no answer over `/api` and `/mcp`: they have a report per Broadcast and
per Automation, and the console's analytics reports are on `/site` alone. The console's windows, 7, 30 and
90 days, cannot say "November".

Drip answers such a question in one call, for email alone. Klaviyo gives a row per campaign or flow, and
Omnisend and Notifuse a query the client writes. All take dates; the longest period is a year in Drip,
Klaviyo and Omnisend. None returns the period before, though most of their dashboards show it. The same
month also has two sets of figures, by the day a message was sent and by the day it was opened or its
Order paid.

## Decision

- **One Overview answers for the whole Workspace**, with a row per Channel. A row holds the figures its
  Channel has, opens, bounces and complaints on email, undelivered on SMS, so no field is null only
  because of the Channel, and no rate is pooled (ADR 0211).
- **Revenue and Attributed revenue are two figures under their own names.**
- **The period is `from` and `to`, two Report days, both included.** Without them it is the last 30 days,
  today included. It is at most 366 days long and may start at any time. An Automation's report over `/api`
  takes the same two in place of its named periods. The console keeps its windows.
- **The period before always comes with it**: as many Report days just before `from`, with its dates.
- **It says whether the list grew**: the Contacts and the new ones, and for each Channel who subscribed, who
  unsubscribed and how many a Broadcast would reach now.
- **A series comes only when asked for**, by day over at most 92 days, by week or by month. A point has the
  counts and rates of its Channel's row, but for the people reachable now and Revenue per recipient, and
  its own dates: weeks begin on Monday, and the first and the last may be cut by the period. A step too
  fine for the period is refused.
- **Today is included, as in the console**, though it is not over. The answer says what moment it is of. A
  `to` after today is refused.
- **`analytics:read` opens it**, a scope any member may grant, as every member reads the reports in the
  console.
- **A figure is counted by the date the console counts it by**, so the two agree. Sent, opened, clicked,
  bounced and complained are of the messages sent in the period. Unsubscribed and revenue are of the day
  they happened. The contract says so at each figure, and that the rates of a recent period still grow.

## Considered options

- **The console's reports one by one.** Nine calls, and the agent joins them.
- **A query of measures and dimensions.** It answers more, and lets an agent pool a rate over Channels or
  divide by the wrong count.
- **Named periods** (`last_month`). An agent turns the words into dates itself.
- **The comparison left to a second call.** An agent may forget it, or work out the difference wrong.
- **The best Broadcasts in the Overview**, as Drip lists its emails. `GET /broadcasts` has the figures of
  each, newest first.
- **The console's other reports**: clicks by link, events, opens by hour, new people by source. None yet:
  each is one more tool in an agent's context.
- **`broadcasts:read`.** The Overview also covers Automations, Transactional messages and Orders, which
  that scope does not name.

## Consequences

- An agent connected before must connect again to be given `analytics:read`.
- The reports are computed as they are read, all from one snapshot, and a year with the year before it is
  far more than the console's 90 days. With a million emails in those two years it takes 1.1 s, and 30 days
  take 0.2 s. It took 4.7 s where Postgres reused a plan made for any period, so the queries of a snapshot
  are each planned for their own values.
