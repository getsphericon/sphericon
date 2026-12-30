---
status: accepted
build: [2209, 2210, 2211, 2212, 2213, 2214, 2215, 2216]
---

# Workspace analytics are per Channel

> **Amended by [[0423-the-menu-keeps-one-place-for-each-thing-and-a-channel-adds-no-entry]]:** the Channel reports share one entry of the menu, Channels, with a tab for each.

> **Amended by [[0394-the-overview-shows-the-last-30-days-and-the-analytics-summary-any-dates]]:**
> the section opens on its Summary, which has the Channels table and the revenue over any dates.

> **Amended by [[0370-an-agent-reads-the-workspaces-results-in-one-overview-over-dates-it-names]]:** `/api`
> has the Overview, with each Channel's own figures in its row and a period of any dates.

> **Amended by [[0364-a-site-messages-report-is-emails-with-views-and-its-split-test-reaches-everyone-at-once]]:**
> `site` has a view rate and a click-to-view rate, as email has its open rates.

> **Amended by [[0302-public-events-describe-changes-and-their-outcomes]]**
> Shared message actions carry the Channel. Email Confirmation uses `email.confirmed`.

> **Amended by [[0286-an-automations-report-is-per-channel-and-per-step]]:**
> the report of an Automation is per Channel and per Step.

> **Amended by [[0262-the-overviews-channels-lead-with-revenue-and-its-revenue-per-recipient]]:** the Channels table leads with revenue and Revenue per recipient, and shows no tracked column.

> **Amended by [[0215-facts-are-never-deleted-by-age]]:** every Event is kept, so the flow does not rest on a kept list.

> Applies [[0210-a-broadcasts-pages-and-contract-are-per-channel]] to the analytics section and the
> Workspace overview. Amends [[0053-delivery-and-engagement-events-cover-every-send]] and
> [[0073-the-overview-leads-with-what-needs-attention]] (the overview's open and click rates become
> a Channel's), [[0011-deliverability-rate-metrics]] (the overview no longer shows the Sending
> domains' rates) and [[0077-consent-on-the-new-channels]] (a Telegram return by `/start` records
> an Event, and the SMS and Telegram consent Events are kept).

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
  `/analytics/email/deliverability`). `/analytics` opens on the report of the first Channel, in the
  order email, Telegram, SMS, that has an Integration, and on email's when none has. The contract
  change is on `/site` alone: `/api` has no analytics.
- **What a Channel's report holds.** Every report splits its sent by surface (Broadcast,
  Automation, Transactional) and counts its untracked messages. Email: the send cohort (sent,
  opened, clicked, untracked, the open, click and click-to-open rates, machine opens beside them),
  bounced and complained, its pages above. SMS: sent, delivered, undelivered with its rate over sent and its split by
  `undelivered_code`, clicked, the click rate, unsubscribed, received. Telegram: sent, clicked, the
  click rate, unsubscribed, received; its model has no delivered, and the page says in one line
  that Telegram reports no delivery. Each report has its daily series of its cohort (sent and
  clicked, opened on email, undelivered on SMS).
- **Engagement rates are a Channel's.** A send cohort is the tracked Broadcast and Automation
  messages of one Channel; the click rate is per Channel, the open and click-to-open rates are
  email's. No rate is pooled across Channels: a pooled click rate moves with the mix of Channels,
  not with how the messages did, so it cannot be compared across periods. Counts may be summed.
- **The overview shows what every Channel has**: sent, clicked, unsubscribed and Revenue. It is a
  table with a row per Channel and a row of totals that carries counts and no rate. A row holds
  sent, every message of the Channel through every surface (ADR 0073); tracked, its send cohort;
  clicked; the click rate, clicked over tracked; and unsubscribed. A Channel has a row when it has an Integration or sent in the
  period or in the one before it, so a Channel that stopped sending keeps its row and its sends
  count in the previous totals. The previous period stays beside every figure (ADR 0073). Its daily series is the sent of
  each Channel per Report day, stacked, with the clicked. Delivered is not among the shared figures,
  since Telegram has none; a delivery failure is the report of the Channel that has one.
- **The overview drops what belongs to one Channel.** The Sending domains' rates leave it for the
  email report's Deliverability page; ADR 0011's rule that the core sets no limit and raises no
  Needs attention item for them stands. Its Contacts block keeps the total and the new Contacts; the
  unsubscribed, which meant unsubscribed from email, moves to Subscribed people. The analytics
  section's own Contacts and Automations blocks go: the overview has the total, New people the new
  Contacts, and the overview's Sends the live Automations.
- **Subscribed people is per Channel.** For each Channel: the current number, the Contacts a
  marketing Broadcast on it would reach now, counted by the Broadcast audience's predicate (ADR
  0149), so the Destination, consent, a Channel stop and Suppression all count; on Telegram, whose
  audience is a bot's, a Contact counts once when it has an eligible Binding on any live bot of the
  Workspace. And the daily flow: subscribed (`marketing.confirmed` on email, `sms.confirmed` on SMS,
  `telegram.bound` and `telegram.resubscribed` on Telegram) and unsubscribed
  (`<channel>.unsubscribed`). The current number is read from state, never rebuilt from the flow.
  There is no number of the Contacts reachable on any Channel.
- **The flow survives Event retention.** `sms.unsubscribed`, `telegram.unsubscribed`,
  `telegram.bound` and the new `telegram.resubscribed` are kept like `email.unsubscribed` and
  `sms.confirmed`: they are evidence of consent. A `/start` or an unblock that lifts a Telegram
  opt-out without a new Binding records `telegram.resubscribed`, as a fresh confirmation link
  records `email.resubscribed`; until now it recorded nothing, and the flow would show only the
  leaving. The unblock counts because blocking the bot records `telegram.unsubscribed`, and because
  restarting a blocked bot unblocks it before its `/start`, which then has nothing to lift.
- **Revenue stays one total, split by Channel.** `credited` and `creditedOrders` are split by the
  Channel of the click an Order is credited to, which the credit stores beside the message it names
  (`credited_channel`): the message is deleted with age (ADR 0143), and the Channel is known when
  the credit is set. One Attribution window and a click on any Channel stay as ADR 0083 decided. The
  split is shown in the overview's revenue block; the section has no revenue page.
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
