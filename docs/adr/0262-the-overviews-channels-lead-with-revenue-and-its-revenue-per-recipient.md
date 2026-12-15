---
status: accepted
build: done
---

# The overview's Channels lead with revenue and its Revenue per recipient

> Amends [[0191-revenue-per-recipient-is-attributed-revenue-over-the-same-tracked-messages]] (the
> overview now shows the figure, per Channel) and [[0211-workspace-analytics-are-per-channel]] (the
> columns of the overview's Channels table).

## Context

The overview's Channels table (ADR 0211) shows six figures per Channel, each with the previous
period under it: sent, tracked, clicked, click rate, unsubscribed and, once the Workspace has sent
its first Order, the revenue credited through the Channel as its last column. For a Workspace that
sends Orders, revenue is what the sends are for, and it came last in the densest block of the page.

Revenue alone does not compare the Channels: email sends thousands of messages where SMS sends tens,
so the larger sum says how much was sent before it says how well. Revenue per recipient (ADR 0191)
is the figure that says how well, but ADR 0191 kept it off the overview: "it sums every send, and a
per-message average there would judge nothing". That was written of an overview that pooled every
Channel's sends. Since ADR 0211 a row of the table is one Channel, and an average over one
Channel's send cohort compares across periods as its click rate does.

Tracked, the send cohort, is the denominator of the click rate and of Revenue per recipient. To a
reader of the overview it is a technical count, and the Channel's report keeps it.

## Decision

- **Revenue per recipient is a figure of each Channel's row** on the overview, for the period and
  the period before it, by the rules of ADR 0191: the revenue credited to clicks of the Channel's
  send cohort of the period (its tracked Broadcast and Automation messages sent then), whenever
  their Movements are dated, over the same messages. It is the period figure of an Automation's
  report, with the Channel's send cohort for the Automation's. It is a `RevenuePerRecipient` of the
  row's figures on `/site`.
- **The totals row has no Revenue per recipient**: an average over several Channels moves with
  their mix, as a pooled rate does (ADR 0211).
- **Revenue leads the row.** Once the Workspace has sent its first Order, the table's columns are
  the Channel, its revenue (credited through it in the period, as ADR 0211 says), its Revenue per
  recipient, then sent, clicked, the click rate and unsubscribed. Before the first Order neither
  revenue column is there, as the revenue block is not (ADR 0064).
- **The table shows no tracked column.** The contract keeps `tracked`, which a reader of the API
  needs to check the click rate, and the Channel's report shows it.
- The two revenue columns count different Orders, as an Automation's period does: the revenue is
  what the period's Movements credited through the Channel, whichever period sent the clicked
  message; Revenue per recipient is what the period's send cohort earned, whenever it was paid. A
  note under the table says so in one line.

## Consequences

- The overview reads the per-recipient amounts of one cohort per Channel and period from the
  Orders module's one predicate (ADR 0191), as an Automation's report does.
- A current period's figure still accrues until the Attribution window of its last message closes
  (`creditClosesAt`).
