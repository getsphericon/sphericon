---
status: accepted
build: none
---

# Workspace analytics are per Channel

> Applies [[0210-a-broadcasts-pages-and-contract-are-per-channel]] to the analytics section and the
> Workspace overview. Amends [[0053-delivery-and-engagement-events-cover-every-send]] and
> [[0073-the-overview-leads-with-what-needs-attention]] (the overview's open and click rates become
> a Channel's), and [[0011-deliverability-rate-metrics]] (the overview no longer shows the Sending
> domains' rates).

## Context

The analytics section and the overview's figures were built when email was the one Channel. The
overview's `email` block holds a send cohort with opens, clicks and click-to-open; Opens by hour
reads `email.opened`; Subscribed people counts `marketing.confirmed` and `email.unsubscribed` and
calls a Contact subscribed when it is not globally opted out of email; Deliverability is the
Sending domains and the Mailbox providers. The section opens on Email metrics.

SMS and Telegram now send, and WhatsApp, web push and mobile push are planned (ADR 0078). Their
facts differ. Only email has opens. SMS has delivered and undelivered (`undelivered_at`, never
`bounced_at`), no bounce and no complaint. Telegram reports nothing after acceptance: no delivered
and no failure. Every Channel has clicks through its short links (ADR 0083) and its own
`<channel>.unsubscribed`. WhatsApp will have a read.

The send cohort already mixes them: it has no Channel predicate, and a tracked SMS or Telegram
message enters it with its click and without an open, so the open rate is understated and
click-to-open can exceed 1 (#2206, fixed on its own by restricting the cohort to email).

## Decisions

- **The principle of ADR 0210 holds here.** Where the Channel is known, the report and its contract
  are the Channel's, with no field that is null only because of the Channel; a union is left where
  Channels mix.
- **A report per Channel.** `/analytics/<channel>` is a page with a route file per Channel, the
  segment hyphenated as in ADR 0210, read from `GET /workspaces/{id}/analytics/<channel>?range`
  with that Channel's model. Email metrics becomes `/analytics/email`; Opens by hour and
  Deliverability, which only email has, become its pages (`/analytics/email/opens-by-hour`,
  `/analytics/email/deliverability`). The contract change is on `/site` alone: `/api` has no
  analytics.
- **What a Channel's report holds.** Email: the send cohort (sent, opened, clicked, untracked, the
  open, click and click-to-open rates, machine opens beside them), bounced and complained, its
  pages above. SMS: sent, delivered, undelivered with its rate over sent and its split by
  `undelivered_code`, clicked, the click rate, unsubscribed, received. Telegram: sent, clicked, the
  click rate, unsubscribed, received; its model has no delivered, and the page says in one line
  that Telegram reports no delivery. Each report has its daily series of its cohort (sent and
  clicked, opened on email, undelivered on SMS).
- **Engagement rates are a Channel's.** A send cohort is the tracked Broadcast and Automation
  messages of one Channel; the click rate is per Channel, the open and click-to-open rates are
  email's. No rate is pooled across Channels: a pooled click rate moves with the mix of Channels,
  not with how the messages did, so it cannot be compared across periods. Counts may be summed.
- **The overview shows what every Channel has**: sent, clicked, unsubscribed and Revenue. It is a
  table with a row per Channel (sent, clicked, the click rate, unsubscribed) and a row of totals
  that carries counts and no rate. A Channel has a row when it has an Integration or sent in the
  period. The previous period stays beside every figure (ADR 0073). Its daily series is the sent of
  each Channel per Report day, stacked, with the clicked. Delivered is not among the shared figures,
  since Telegram has none; a delivery failure is the report of the Channel that has one.
- **The overview drops what belongs to one Channel.** The Sending domains' rates leave it for the
  email report's Deliverability page; ADR 0011's rule that the core sets no limit and raises no
  Needs attention item for them stands. Its Contacts block keeps the total and the new Contacts; the
  unsubscribed, which meant unsubscribed from email, moves to Subscribed people.
- **Subscribed people is per Channel.** For each Channel: the current number, the Contacts a
  marketing Broadcast on it would reach now, counted by the Broadcast audience's predicate
  (`eligibility.BroadcastAudience`, ADR 0149), so the Destination, consent, a Channel stop and
  Suppression all count; and the daily flow, subscribed (`marketing.confirmed` on email,
  `sms.confirmed` on SMS, `telegram.bound` on Telegram) and unsubscribed (`<channel>.unsubscribed`).
  The current number is read from state, never rebuilt from the flow. There is no number of the
  Contacts reachable on any Channel.
- **Revenue stays one total, split by Channel.** `credited` and `creditedOrders` are split by the
  Channel of the message an Order is credited to. One Attribution window and a click on any Channel
  stay as ADR 0083 decided.
- **Clicks by link, Events, New people and Recent activity stay shared.** Links and Events mix
  Channels; each link owner carries its Channel (ADR 0210). The comments and descriptions that still
  say email only are corrected.
- **A new Channel gets its report in the same shape.** A WhatsApp read or a push delivery stays in
  its Channel's report and is never added to email's opens.
- **Explain explains the report it sits beside**, given that report's model: the overview's table
  of Channels, or one Channel's figures (ADR 0139).

## Considered options

- **One report with a Channel switch**: rejected, the page would take a union of the Channels'
  models and branch on the Channel again, what ADR 0210 removed from the Broadcast.
- **One table of every metric with a dash where a Channel has none**: rejected, it is the union
  with null fields that ADR 0210 rejected, and a dash for Telegram's delivery reads as a figure that
  failed to load.
- **A pooled click or engagement rate**: rejected, above.
- **Delivered among the overview's figures**: rejected, Telegram has none, and a total of delivered
  over Channels that report it and Channels that do not means nothing.
- **One number of the Contacts reachable on any Channel**: rejected, it is hard to explain and hides
  a Channel losing its audience.
