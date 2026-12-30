---
build: [3822, 3835]
---

# A Site message records a view and a click, and only the click starts anything

Builds on [[0301-the-contract-defines-each-system-event-and-where-it-can-be-used]] (two rows of the consumer
matrix), [[0302-public-events-describe-changes-and-their-outcomes]] (`message.clicked` on `site`),
[[0122-an-automation-branches-into-nested-paths-that-rejoin]] and
[[0124-an-automation-chooses-a-path-by-condition-by-weight-or-by-an-awaited-event]] (a view of the Enrollment's
own message is tested and awaited) and [[0123-engagement-history-is-unknown-for-an-untracked-destination]] (its
counts on `site`).

## Context

A person can see, close, open, read, mark unread, remove and click a Site message (ADR 0322). Which of these
become System events, and what each may do, is decided in getsphericon/sphericon#3050. A tracked message
only: of an untracked one none is an Event (ADR 0323).

Viewed and clicked are what products share, and what web analytics record of a promotion (Google Analytics,
Segment). Customer.io and Iterable use one event for a message seen on the page and one opened in the inbox.
Customer.io, Braze, Knock and Novu let a journey wait for or branch on its own message being seen. They split
on what starts a journey: Braze, Klaviyo and HubSpot offer a view, Customer.io offers no message event. A
close starts one in ActiveCampaign and, for cards and banners, in Braze; Braze's click filter leaves it out,
Klaviyo has no metric for it, and Nielsen Norman Group finds that people often close overlays by reflex.

## Decisions

- **Two Events: `site.viewed` and `message.clicked`.** Each names its Presentation, `display` or `inbox`,
  beside the message's source, as every message Event does.
- **Everything else is state and no Event**: a close, read and unread, and a removal. A close only ends the
  Display, and a report has no figure for it
  ([[0364-a-site-messages-report-is-emails-with-views-and-its-split-test-reaches-everyone-at-once]]).
- **A view of a Display** is half of it visible for one second without a break, in the active tab. One rule
  for all four Formats; it matters for an `embedded` one below the fold.
- **A view of an Inbox item** is the person opening it. Its row in the list is none, and neither is marking
  it, or all of them, read.
- **The first view of each Presentation is recorded, and no later one.** A message makes two at most.
- **A click is a link or a link button followed**, in either Presentation. The close button and opening an Inbox
  item are none. It is filtered by its URL, as on every Channel. A click on a Presentation not viewed yet
  records its view too, and one on an Inbox item also reads the item
  ([[0369-a-site-reads-the-inbox-through-one-subscription-of-the-browser-sdk]]).
- **A button sends no Event of the author's own.** The site sends its own through the SDK.
- **What each may do:**

| Action                      | History | Count | Rule | Start | Exit | Goal | Wait             | Webhook |
| --------------------------- | ------- | ----- | ---- | ----- | ---- | ---- | ---------------- | ------- |
| `message.clicked` on `site` | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes     |
| `site.viewed`               | yes     | yes   | –    | –     | –    | –    | own message only | yes     |

- **A Branch and a Wait for event ask it of the Enrollment's own message**: viewed or clicked, in either
  Presentation, as they ask opened or clicked of an email. "Not viewed on the site in three days, so send an
  email" is a Wait for event on the view with its timeout.
- **A view ends no Site message either**: it is not offered as an End event.
- **A count of either on `site` is unknown** while (`site`, Contact) is not tracked, as ADR 0323 has it.

## Considered options

- **`onsite_form.shown` and `.closed` as the model, with an Event for the close.** A close says little about
  the offer, and few of the products read let a segment count it. The form's own Events stay as they are.
- **A view that starts an Automation or fires a Rule.** A view is only a chance to see. A Segment, a Branch
  and a Wait for event cover the uses found, and a start can be added later but hardly taken away.
- **An Event for each view.** More Events on every page view, and no Condition reads differently.
- **Viewed as soon as it is on the page.** Simpler, but an `embedded` Display below the fold would count
  without being seen.
- **Separate Events for the Display and the Inbox item.** Every Condition on "saw it" would name both.
- **An Event of the author's on a button.** A second way to do what the click's URL and the SDK do.

## Consequences

- The SDK measures visibility and reports a view, a write beside those of ADR 0329. It is not retried; as
  the server keeps the first, the next view records one that was lost.
- A Display that showed can be left unviewed: how often it returns within a visit still follows its last
  show (ADR 0328).
- An answer to a view or a click reaches the site at the next page view at the earliest (ADR 0329).
