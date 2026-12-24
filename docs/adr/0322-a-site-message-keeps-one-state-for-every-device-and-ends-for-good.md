---
status: accepted
build: [3822, 3827, 3828, 3829, 3833]
terms: [End event]
---

# A Site message keeps one state for every device and ends for good

> **Amended by [[0328-a-display-shares-the-page-with-on-site-forms-by-one-priority]]:**
> A popup or slide-in Display returns once per visit, a bar or an embedded one on every page view that
> matches; where it shows is its Page rules'.

> **Amended by [[0361-a-site-message-is-sent-when-it-is-stored-and-ends-when-its-source-is-stopped]]:**
> a Deactivate, or a Cancel of its Broadcast, ends a Site message; leaving an Automation does not.

> **Amended by [[0366-a-site-messages-content-is-deleted-when-it-ends]]:** the stored content is deleted when the
> message ends; its title, state and times stay.

> **Amended by [[0367-a-site-renders-the-inbox-itself-and-an-ended-display-leaves-the-page]]:**
> following the link of an Inbox item ends the Display too.

> **Amended by [[0369-a-site-reads-the-inbox-through-one-subscription-of-the-browser-sdk]]:**
> following the link of an Inbox item also marks it read.

> **Amended by [[0371-a-site-message-is-plain-text-with-one-link-and-its-test-send-lives-for-an-hour]]:**
> a Test send ends an hour after it was sent, whatever its Expiry.

> Revised in getsphericon/sphericon#3036: the Display until and the replacement by a newer send are
> gone, since no product has them, and a Presentation no longer changes the other's state.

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
drops an expired item even if it was read, and none shows the person a history of them. Separate
deadlines for the page and the inbox exist only where they are two objects (Customer.io, Braze,
MoEngage); one message has one (Iterable, CleverTap). Only Braze removes a
message on the person's own event (a purchase, on Content Cards); elsewhere a cancelled workflow
leaves what it already delivered, and Knock advises archiving it. No product replaces an earlier
item when the same workflow sends again: a re-send adds an item (Customer.io, Braze, MoEngage,
CleverTap), and Knock says to archive the old one and trigger again.

## Decisions

- **One state per Site message, on the server.** Closed, read, removed and ended hold for every
  device and tab of the Contact; a browser keeps none of it (ADR 0321).
- **A Display returns until it is done with.** It shows on every visit, on any device, until the
  person closes or clicks it, or the message ends. A Display seen and left alone is not done with.
  How often it returns within a visit, and where on a page, is decided with the page rules.
- **Unread and read, nothing else.** An Inbox item is unread until the person opens it; the person
  marks it read or unread at will. Each Presentation keeps its own state, as Customer.io's inline
  message and Inbox do: showing, closing or clicking the Display reads nothing, and opening or
  clicking the Inbox item leaves the Display. The Inbox's count is its unread items
  that have not ended. No seen, archived or snoozed state.
- **Removing ends the message.** The person removes an Inbox item for good, on every device, and the
  Display goes with it.
- **One Expiry.** Every Site message ends at its Expiry, both Presentations at once, an absolute
  moment or a period from its send: 30 days until set, a year at most. No Liquid in it. An
  announcement a week on the home page and a year in the Inbox is two sends, a Display and an Inbox
  item, as in Customer.io.
- **End events.** A Site message may name Event matchers; the Contact's Event matching one, occurred
  after the send, ends it. A Broadcast's offer ends at the purchase as an Automation's does. Whether
  a sender's own stop (an Exit event, a Cancel, a Deactivation, a recall) ends what it sent is decided
  in getsphericon/sphericon#3049.
- **An ended message is gone.** Expiry, an End event or a removal ends both
  Presentations at once, read or not, and nothing brings them back. The person has no history of
  ended messages and the Inbox no size limit beyond the Expiry. The Outbound message stays a fact
  (Retention); what the stored content becomes is decided in getsphericon/sphericon#3052.
- **Every send is its own message.** A send never ends an earlier one, from the same send Step or
  not: a shopper who leaves a cart twice has two offers, both ended by the purchase's End event, and
  the On-site priority shows the newer on a page. After a Merge the survivor has the messages of both
  (ADR 0321).

## Considered options

- **State per browser.** The phone shows the offer the laptop closed, and a browser keeps nothing
  personal (ADR 0321).
- **Show once.** A shopper who missed the banner on the laptop never sees it on the phone.
- **A seen state that drives the count.** Opening the list clears the count, so it no longer says
  what is left to read.
- **Showing reads.** An offer glimpsed on a page leaves the Inbox with nothing to come back for.
- **Archive and snooze.** A state and a screen with no need the cases found.
- **An optional Display until, ending the Display before the Expiry.** No product sets two
  deadlines on one message.
- **Keep an ended item as expired.** An expired coupon reads as an offer still open.
- **End only through the sender's stop.** A Broadcast has no exit events, and an offer would outlive
  the purchase.
- **A newer send from the same Step replaces the live one.** One cart offer instead of two, but no
  product has a replace key.

## Consequences

- The `site` Message content gains the Expiry and the End events; the Inbox gains
  read, unread and remove, and a Display its close.
- An End event matches by Contact alone, as an Exit event does; an Event that arrives late ends the
  message when it is handled.
