---
build: [3822, 3827, 3828, 3829, 3833]
terms: [End event]
---

# A Site message keeps one state for every device and ends for good

This ADR says what a close, a read, a removal, a purchase and time do to the Display and the Inbox item of a
Site message ([[0320-a-site-message-is-one-outbound-message-with-a-display-and-an-inbox-item]]).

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

- **One state per Site message, on the server.** Closed, read, removed and ended hold for every device and tab
  of the Contact; a browser keeps none of it
  ([[0321-a-browser-reads-a-contacts-site-messages-only-with-an-identity-token]]).
- **A Display returns until it is done with.** It shows on every visit, on any device, until the person closes
  or clicks it, or the message ends. A Display seen and left alone is not done with. Within a visit a `popup` or
  a `slide-in` shows once, and a `bar` or an `embedded` one on every page view that matches; where on the site
  it shows is for its Page rules to say ([[0328-a-display-shares-the-page-with-on-site-forms-by-one-priority]]).
- **Unread and read, nothing else.** An Inbox item is unread until the person opens it; the person marks it read
  or unread at will. Each Presentation keeps its own state, as Customer.io's inline message and Inbox do:
  showing, closing or clicking the Display reads nothing, and opening the Inbox item or marking it read leaves
  the Display. One act reaches both: following the link of the Inbox item reads it
  ([[0369-a-site-reads-the-inbox-through-one-subscription-of-the-browser-sdk]]) and ends the Display
  ([[0367-a-site-renders-the-inbox-itself-and-an-ended-display-leaves-the-page]]), since a person who followed
  the offer from the Inbox is done with it on the page. The Inbox's count is its unread items that have not
  ended. No seen, archived or snoozed state.
- **Removing ends the message.** The person removes an Inbox item for good, on every device, and the
  Display goes with it.
- **One Expiry.** Every Site message ends at its Expiry, both Presentations at once, an absolute moment or a
  period from its send: 30 days until set, a year at most. No Liquid in it. A Test send ends an hour after it
  was sent, whatever its Expiry
  ([[0371-a-site-message-is-plain-text-with-one-link-and-its-test-send-lives-for-an-hour]]). An announcement a
  week on the home page and a year in the Inbox is two sends, a Display and an Inbox item, as in Customer.io.
- **End events.** A Site message may name Event matchers; the Contact's Event matching one, occurred after the
  send, ends it. A Broadcast's offer ends at the purchase as an Automation's does.
- **A stop of its source ends it**: a Deactivate of its Automation or a Cancel of its Broadcast. Leaving the
  Automation, by an Exit event or at the end of its steps, does not
  ([[0361-a-site-message-is-sent-when-it-is-stored-and-ends-when-its-source-is-stopped]]).
- **An opt-out or a Suppression that covers it ends it**
  ([[0323-a-site-message-is-shown-only-with-tracker-consent-and-measured-only-when-tracked]]).
- **An ended message is gone.** Whatever ends it, both Presentations end at once, read or not, and nothing
  brings them back. The person has no history of ended messages and the Inbox no size limit beyond the Expiry.
  The stored content is deleted then; the Outbound message stays a fact (Retention), with its title, state and
  times ([[0366-a-site-messages-content-is-deleted-when-it-ends]]).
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
- **An optional Display until, ending the Display before the Expiry.** We decided this first and dropped it: no
  product sets two deadlines on one message.
- **Keep an ended item as expired.** An expired coupon reads as an offer still open.
- **End only through the sender's stop.** A Broadcast has no exit events, and an offer would outlive
  the purchase.
- **A newer send from the same Step replaces the live one.** We decided this first and dropped it: it leaves one
  cart offer instead of two, but no product has a replace key.

## Consequences

- The `site` Message content gains the Expiry and the End events; the Inbox gains
  read, unread and remove, and a Display its close.
- An End event matches by Contact alone, as an Exit event does; an Event that arrives late ends the
  message when it is handled.
