---
status: accepted
build: [3822, 3835, 3836, 3839]
---

# A Site message's report is email's with views, and its Split test reaches everyone at once

Applies [[0211-workspace-analytics-are-per-channel]],
[[0286-an-automations-report-is-per-channel-and-per-step]] and
[[0083-clicks-on-every-channel-and-attribution-across-them]] to `site`. Amends
[[0152-a-broadcast-tests-its-variants-on-a-share-and-sends-the-winner-to-the-rest]] (a Split test on `site`).

## Context

A Site message is one message with one or two Presentations (ADR 0320). It is sent when it is stored (ADR 0361) and seen when the person comes, perhaps weeks later or never. A shopper may see a banner, come back
through the Inbox and buy once. What the marketer then sees is decided in getsphericon/sphericon#3051.

On-site and in-app tools divide clicks by views (Customer.io, Braze's Content Cards, Iterable, HubSpot),
notification services by sent or delivered. A view earns credit for a purchase in Braze, MoEngage and Insider,
and Customer.io leaves it to the author; Google Ads and OneSignal keep it apart from the main figure. For a
test, Customer.io sends a one-time message's winner to the rest within 7 days, on-site forms of Klaviyo and
Omnisend run for days or weeks and show the winner to later visitors, and Braze says to wait longer in-app.

## Decisions

### The report

- **Three rates over the tracked messages, as email has them**, with viewed for opened: the view rate (viewed
  over sent), the click rate (clicked over sent, the one definition of every Channel) and click-to-view
  (clicked over viewed). Untracked messages are counted beside them.
- **A message counts once**, whether it was viewed or clicked as a Display, as an Inbox item or as both.
- **Beside the total, viewed and clicked per Presentation**, when the message has both. The two may add up to
  more than the total. Orders and revenue are not split by Presentation.
- **No figure for "never seen" and none for closes.** A message that expired, was removed or was withdrawn
  before anyone saw it stays sent and not viewed, which the view rate says.
- **The same figures everywhere**: a Broadcast, its Variants, an Automation, its send Step and the Channel's
  report. The overview's row is every Channel's, without views.

### Credit

- **Only a click credits an Order**, the last on any Channel inside the Attribution window (ADR 0083). A view
  credits nothing. Revenue per recipient stays over the tracked messages (ADR 0191), viewed or not.

### A Split test on `site`

- **Every Recipient gets a Variant at once**, split evenly: the test share is always 100%, with no rest and
  nobody waiting for a message while the test runs.
- **It ends 7 days after the last message was stored, or at the Expiry if that is earlier.** The author sets no
  duration.
- **The report then names the Winner, or says there is no significant one**, by ADR 0152's rule (the
  leader against the runner-up, read once). Nothing is sent, and no message changes (ADR 0361): the result
  is for the next Broadcast. There is no pick by hand, as
  nothing waits for it. The figures go on counting after the test; the result does not move.
- **The winner metric is the click rate over sent, or the Revenue per recipient**, as on every Channel. Never
  click-to-view: Variants may differ in Format (ADR 0328), and a `popup` is seen by more people than an
  `embedded` Display low on a page, so the viewers of two Variants are not the same kind of people.
- **A Cancel during the test ends it with no Winner**, since it ends the messages too.

## Considered options

- **A click rate over views as the only one.** What most on-site tools show, but the overview would then hold
  two meanings of one name.
- **Credit for a view.** A banner on the home page would take the Order from the email that brought the person
  to the site.
- **A test share, then the Winner to the rest.** A test of hours sees few visitors, and during one of days most
  visitors would find no message.
- **The Winner in place of a losing message not seen yet.** A sent message does not change (ADR 0361), and the
  figures of two Variants would mix.
- **No Split test on `site`.** Simpler still, but a test share of 100% exists already.

## Consequences

- People who got a losing Variant keep it until it ends.
- A test in which few people visit dilutes the difference between its Variants. The sample size warning before
  Schedule reads the Channel's recent click rate over sent, so it accounts for them.
- Revenue credited to `site` reads lower than in a tool that credits views.
- A recent send's rates still grow until its messages end.
