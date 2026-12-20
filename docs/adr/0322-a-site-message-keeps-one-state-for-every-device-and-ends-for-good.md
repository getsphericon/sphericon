---
status: accepted
build: none
terms: [End event, Display until]
---

# A Site message keeps one state for every device and ends for good

> **Amended by [[0328-a-display-shares-the-page-with-on-site-forms-by-one-priority-and-a-site-or-a-route-only-puts-it-off]]:**
> A popup or slide-in Display returns once per visit, a bar or an embedded one on every page view that
> matches; where it shows is its Page rules'.

Amends [[0320-a-site-message-is-one-outbound-message-with-a-display-and-an-inbox-item]] (what a
close, a read, a removal, a purchase and time do to its Display and its Inbox item).

## Context

A cart offer is sent while the shopper is away. It shows on their laptop, they close the banner, open
the Inbox on their phone and buy. A product announcement should stay to be read again. Decided in
getsphericon/sphericon#3041.

Products split on this. CleverTap keeps a web inbox in the browser and Airship keeps state per
device, so the phone would show what the laptop closed; Customer.io, Novu, Knock, Courier and
Intercom keep it per person on the server. Customer.io and Iterable end an on-page message when it is
shown, Braze and Intercom's banners when they are closed. Knock and SuprSend badge unseen items, Novu,
Courier and Customer.io unread ones; Iterable counts showing as reading. Every product with a deadline
drops an expired item even if it was read, and none shows the person a history of them. No product
found sets an on-page deadline apart from the inbox deadline of one message. Only Braze removes a
message on the person's own event (a purchase, on Content Cards); elsewhere a cancelled workflow
leaves what it already delivered, and Knock advises archiving it. No product replaces an earlier
item when the same workflow sends again; Knock says to archive it and trigger again.

## Decisions

- **One state per Site message, on the server.** Closed, read, removed and ended hold for every
  device and tab of the Contact; a browser keeps none of it (ADR 0321).
- **A Display returns until it is done with.** It shows on every visit, on any device, until the
  person closes it or clicks the message (on the Display or in the Inbox), its Display until passes
  or the message ends. A Display seen and left alone is not done with. How often it returns within a
  visit, and where on a page, is decided with the page rules.
- **Unread and read, nothing else.** An Inbox item is unread until the person opens it or clicks the
  message's Display; the person marks it read or unread at will, and marking it unread brings no
  Display back. Showing or closing the Display reads nothing. The Inbox's count is its unread items
  that have not ended. No seen, archived or snoozed state.
- **Removing ends the message.** The person removes an Inbox item for good, on every device, and the
  Display goes with it.
- **One Expiry, an optional Display until.** Every Site message ends at its Expiry, an absolute
  moment or a period from its send: 30 days until set, a year at most. A Display until, no later
  than the Expiry, ends the Display earlier: a week on the home page and a year in the Inbox for an
  announcement, 48 hours for both for a cart offer. No Liquid in either.
- **End events.** A Site message may name Event matchers; the Contact's Event matching one, occurred
  after the send, ends it. A Broadcast's offer ends at the purchase as an Automation's does. Whether
  a sender's own stop (an Exit event, a Cancel, a Deactivation, a recall) ends what it sent is decided
  in getsphericon/sphericon#3049.
- **An ended message is gone.** Expiry, an End event, a removal or a replacement ends both
  Presentations at once, read or not, and nothing brings them back. The person has no history of
  ended messages and the Inbox no size limit beyond the Expiry. The Outbound message stays a fact
  (Retention); what the stored content becomes is decided in getsphericon/sphericon#3052.
- **A newer send replaces.** A Site message from the send Step that sent the Contact a live one
  ends that one and arrives unread: a shopper who leaves a cart twice has one offer. After a Merge
  only the newest of two live messages from one send Step remains.

## Considered options

- **State per browser.** The phone shows the offer the laptop closed, and a browser keeps nothing
  personal (ADR 0321).
- **Show once.** A shopper who missed the banner on the laptop never sees it on the phone.
- **A seen state that drives the count.** Opening the list clears the count, so it no longer says
  what is left to read.
- **Showing reads.** An offer glimpsed on a page leaves the Inbox with nothing to come back for.
- **Archive and snooze.** A state and a screen with no need the cases found.
- **A deadline for each Presentation.** Two required dates for every message, where most need one.
- **Keep an ended item as expired.** An expired coupon reads as an offer still open.
- **End only through the sender's stop.** A Broadcast has no exit events, and an offer would outlive
  the purchase.
- **Keep every send.** Two identical cart reminders sit side by side until each expires.

## Consequences

- The `site` Message content gains the Expiry, the Display until and the End events; the Inbox gains
  read, unread and remove, and a Display its close.
- A recurring Automation step that should leave one Inbox item per send has no way to do so yet.
- An End event matches by Contact alone, as an Exit event does; an Event that arrives late ends the
  message when it is handled.
