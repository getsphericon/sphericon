---
build: [3822, 3830]
---

# A site renders the Inbox itself, and an ended Display leaves the page

This ADR says who renders the Inbox of a Site message
([[0320-a-site-message-is-one-outbound-message-with-a-display-and-an-inbox-item]]), and when a Display leaves a
page that stays open.

## Context

A prototype put a cart offer on the demo store, on a laptop and a phone, as a Display and in three ready-made
Inboxes: a bell, a drawer and an account page (getsphericon/sphericon#3045). Three things came out of it.

- A person bought, and "Your cart is waiting" stayed beside "You are enrolled" and followed them from page to
  page until they closed it. The rule then was that an ended Display stays until the page is left, since a page
  load after the purchase clears it; a single-page site has no such load.
- A person followed the offer from the Inbox, and the same offer came back as a slide-in on the next visit.
- An Inbox needs a sign-in (ADR 0321), and a site with a sign-in usually has an Inbox of its own. A second
  bell beside it is the last thing it needs.

Novu and Customer.io offer both a ready-made Inbox and an API for the site's own. Knock's Guides take a message
off the screen when it ends elsewhere; Customer.io leaves it.

## Decisions

- **The Inbox comes as an API, with no ready-made one.** The site lists the Contact's Inbox items in its own
  interface, beside its own notifications if it has them. The SDK goes on rendering every Display. The API is
  one subscription and six acts ([[0369-a-site-reads-the-inbox-through-one-subscription-of-the-browser-sdk]]).
- **The site renders the buttons, and we keep the state.** Opening an item, marking it read or unread, removing
  it and following its link are calls the site makes when the person acts. Each sets the one state every device
  reads ([[0322-a-site-message-keeps-one-state-for-every-device-and-ends-for-good]]). The site keeps no copy of
  a message: one that ended is no longer returned, and nothing else tells the site.
- **The site renders the opt-out of an Inbox item.** Every item is returned with its link to the Preference
  page, and the site must show it
  ([[0323-a-site-message-is-shown-only-with-tracker-consent-and-measured-only-when-tracked]]). On a Display the
  SDK still renders it.
- **Following the link of an Inbox item ends the Display** of the same message, as a click on the Display does,
  and reads the item (ADR 0369). Opening the item, or marking it read, still leaves the Display.
- **An ended Display leaves the page at the next read** that no longer returns its message: a navigation or a
  return to the tab ([[0329-a-browser-reads-site-messages-once-per-page-view]]). No timer and no read of its
  own: on the page of the purchase it stays until then. A failed read removes nothing, and a message still live,
  though closed on another device, stays on screen until it is closed.
- **A Display stays on screen where its Page rules no longer match**
  ([[0328-a-display-shares-the-page-with-on-site-forms-by-one-priority]]). In the prototype a slide-in opened on
  the course list went along to the cart and covered nothing there.
- **The person is shown no Expiry.** An author who wants a deadline on the offer writes it in the text: the
  Expiry says when the message goes, not how long the offer holds.

## Considered options

- **A ready-made bell beside the API.** It serves a site with a sign-in and no Inbox. It can be added later on
  the same API.
- **Hand the message to the site, which keeps it and its state.** An Automation's HTTP step does that already. An
  offer kept there outlives the purchase, the opt-out and the Erasure.
- **Leave an ended Display until it is closed**, as Customer.io does. An offer for what was just bought.
- **Take a Display away when the new page does not match its Page rules.** No product found does it.

## Consequences

- A site with no Inbox of its own shows Displays only, and an offer closed there cannot be found again.
- We cannot tell whether a site shows the opt-out of an Inbox item. The integration guide states it as a duty.
- An author can send an Inbox item to a site that lists none. The editor warns until a site has subscribed to
  the Inbox, and the message can be sent (ADR 0369).
