---
build: [2209, 2210, 2211, 2212, 2213, 2214, 2215, 2216]
---

# Workspace analytics are per Channel

## Context

The analytics section and the overview's figures were built when email was the one Channel. The overview's
`email` block held a send cohort with opens, clicks and click-to-open; Subscribed people counted the email
consent Events and called a Contact subscribed when it was not globally opted out of email; Deliverability was
the Sending domains and the Mailbox providers. The section opened on Email metrics.

More Channels then came to send ([[0079-one-outbound-send-for-every-channel]]), and their facts differ. Only
email has opens. SMS has delivered and undelivered (`undelivered_at`, never `bounced_at`), no bounce and no
complaint. Telegram reports nothing after acceptance: no delivered and no failure. Every Channel has clicks
through its short links (ADR 0083) and its own `<channel>.unsubscribed`. WhatsApp has a read.

The send cohort mixed them: a tracked SMS or Telegram message entered it with its click and without an open, so
the open rate was understated and click-to-open could exceed 1.

## Decisions

- **The principle of [[0210-a-broadcasts-pages-and-contract-are-per-channel]] holds here.** Where the Channel is
  known, the report and its contract are the Channel's, with no field that is null only because of the Channel;
  a union is left where Channels mix.
- **A report per Channel**, a page of its own with that Channel's model. Opens by hour and Deliverability, which
  only email has, are pages under email's. The menu has one entry for them all, Channels, with a tab for each
  ([[0423-the-menu-keeps-one-place-for-each-thing-and-a-channel-adds-no-entry]]).
- **The section opens on its Summary**: the Channels table and the revenue, over any dates, as every report is
  ([[0377-a-report-in-the-console-is-read-over-any-dates]]).
- **`/api` has one Overview for the whole Workspace**, where the row of a Channel also holds the figures only
  that Channel has ([[0370-an-agent-reads-the-workspaces-results-in-one-overview-over-dates-it-names]]).
- **What a Channel's report holds.** Every report splits its sent by surface (Broadcast, Automation,
  Transactional) and counts its untracked messages. Email: the send cohort (sent, opened, clicked, untracked,
  the open, click and click-to-open rates, machine opens beside them), bounced and complained, its pages above.
  SMS: sent, delivered, undelivered with its rate over sent and its split by `undelivered_code`, clicked, the
  click rate, unsubscribed, received. Telegram: sent, clicked, the click rate, unsubscribed, received; its model
  has no delivered, and the page says in one line that Telegram reports no delivery. `site` has a view rate and
  a click-to-view rate, as email has its open rates
  ([[0364-a-site-messages-report-is-emails-with-views-and-its-split-test-reaches-everyone-at-once]]). Each
  report has a series of its cohort (sent and clicked, opened on email, undelivered on SMS).
- **Engagement rates are a Channel's.** A send cohort is the tracked Broadcast and Automation messages of one
  Channel; the click rate is per Channel, the open and click-to-open rates are email's, the view and
  click-to-view rates `site`'s. No rate is pooled across Channels: a pooled click rate moves with the mix of
  Channels, not with how the messages did, so it cannot be compared across periods. Counts may be summed.
- **The overview's Channels table shows what every Channel has.** It has a row per Channel and a row of totals
  that carries counts and no rate. A row leads with revenue and Revenue per recipient
  ([[0191-revenue-per-recipient-is-attributed-revenue-over-the-same-tracked-messages]]), then holds sent, every
  message of the Channel through every surface; clicked; the click rate, clicked over the tracked messages of
  its send cohort; and unsubscribed. The tracked have no column. A Channel has a row when it has an Integration
  or sent in the period or in the one before it, so a Channel that stopped sending keeps its row and its sends
  count in the previous totals. The previous period stays beside every figure (ADR 0377). Its series is the sent
  of each Channel, stacked, with the clicked. Delivered is not among the shared figures, since Telegram has
  none; a delivery failure is the report of the Channel that has one.
- **The overview drops what belongs to one Channel.** The Sending domains' rates leave it for the email
  report's Deliverability page. Its Contacts block keeps the total and the new Contacts; the unsubscribed,
  which meant unsubscribed from email, moves to Subscribed people. The analytics section's own Contacts and
  Automations blocks go: the overview has the total, New people the new Contacts, and the overview's Sends the
  live Automations.
- **Subscribed people is per Channel.** For each Channel: the current number, the Contacts a marketing Broadcast
  on it would reach now, counted by the Broadcast audience's predicate (ADR 0149), so the Destination, consent,
  a Channel stop and Suppression all count; on Telegram, whose audience is a bot's, a Contact counts once when
  it has an eligible Binding on any live bot of the Workspace. And the flow: subscribed (`email.confirmed` on
  email, `sms.confirmed` on SMS, `telegram.bound` and `telegram.resubscribed` on Telegram) and unsubscribed
  (`<channel>.unsubscribed`). The current number is read from state, never rebuilt from the flow. There is no
  number of the Contacts reachable on any Channel.
- **A return on Telegram is recorded, so the flow shows it.** A `/start` or an unblock that lifts a Telegram
  opt-out without a new Binding records `telegram.resubscribed`, as a fresh confirmation link records
  `email.resubscribed`; otherwise the flow would show only the leaving ([[0077-consent-on-the-new-channels]]).
  The unblock counts because blocking the bot records `telegram.unsubscribed`, and because restarting a blocked
  bot unblocks it before its `/start`, which then has nothing to lift.
- **Revenue stays one total, split by Channel.** `credited` and `creditedOrders` are split by the Channel of the
  click an Order is credited to, which the credit stores beside the message it names, since the Channel is known
  when the credit is set. One Attribution window and a click on any Channel stay as ADR 0083 decided. The split
  is shown in the overview's revenue block, which the Summary shares; the section has no page of revenue alone.
- **Clicks by link, Events, New people and Recent activity stay shared.** Links and Events mix Channels; each
  link owner carries its Channel (ADR 0210).
- **An Automation's report is per Channel and per Step**
  ([[0286-an-automations-report-is-per-channel-and-per-step]]).
- **A new Channel gets its report in the same shape.** A WhatsApp read or a push delivery stays in
  its Channel's report and is never added to email's opens.
- **Explain explains the report it sits beside**, given that report's model: the overview's table
  of Channels, or one Channel's figures (ADR 0139).

## Considered options

- **The section opening on the first Channel's report.** We did this and dropped it: no page of the console
  would say what a month brought across the Channels.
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
