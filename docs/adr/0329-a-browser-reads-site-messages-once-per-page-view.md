---
build: [3822, 3829, 3830]
---

# A browser reads Site messages once per page view

## Context

A shopper keeps the store open on a laptop while the cart offer arrives, reads it on the phone and
buys there; a second tab is open, the laptop sleeps, the network drops. When does the page learn of a
new message, a read count or an ended offer? Decided in getsphericon/sphericon#3044. Each decision
below takes what a product already does, and the simpler of the choices found.

No case needs a message within the visit it is sent in. A cart offer is sent after the shopper left; an
announcement can wait for the next page; an offer bought on the phone or an item read there changes the laptop
at its next page; a purchase in the same tab ends on a confirmation page. A message sent in answer to what the
person does on the page now would need more; a click on a Site message can start one
([[0363-a-site-message-records-a-view-and-a-click-and-only-the-click-starts-anything]]), and it waits for the
next page view too.

What the products do. Braze and CleverTap read at a session or page start; Intercom on `update`, which a
single-page site calls on a route change, at most 20 times in 30 minutes; Iterable only when the site asks.
Customer.io polls every 600 seconds by default. Knock, Novu, Courier, SuprSend and MagicBell hold a WebSocket.
No SDK sends an `ETag`; most fetch the whole list. Courier, SuprSend, MagicBell and Knock's guides change a
message on screen when it changes elsewhere; Customer.io, Iterable and CleverTap leave it until the next load.
Most compare an expiry with nothing but the server's answer. Knock, Novu, SuprSend and MagicBell apply a read or
a dismissal at once and never undo it, Courier undoes it on failure, and no product retries a write itself. On a
failed read most keep the last list. Only Customer.io keeps a popup from opening in two tabs at once, through a
`localStorage` key that is not atomic. Neither `EventSource` nor a browser WebSocket can send a header, and the
token never travels in a URL ([[0321-a-browser-reads-a-contacts-site-messages-only-with-an-identity-token]]).

## Decisions

- **No freshness within a visit.** A Site message reaches a page at its next page view or when the
  tab returns. No timer, no stream and no refresh call for the site.
- **One read per page view.** The SDK reads with the Identity token in a header (ADR 0321): when a
  page loads and the site gives a token under `granted` Tracker consent, or the grant arrives with a
  token waiting (ADR 0323); on a single-page navigation; when a page returns from the back-forward
  cache; and when the tab becomes visible with its last read older than a minute. A switch to another
  Contact reads at once (ADR 0321). A hidden tab reads nothing. A renewal for the same Contact and
  the `online` event read nothing. The Page rules run again on each navigation over the new answer
  (ADR 0328).
- **One answer holds everything live.** A read returns every live Site message of the Contact: each
  Display's content and Page rules, each Inbox item and whether it is read. The SDK counts the Inbox
  itself. No paging, no `ETag` and no cursor; the answer stays `Cache-Control: no-store` (ADR 0321).
- **Every tab reads for itself.** No tab leads and none shares its answers; across tabs travels only
  the sign-out of ADR 0321.
- **Each read replaces what the page knew.** The Inbox items and the count it gives the site
  ([[0369-a-site-reads-the-inbox-through-one-subscription-of-the-browser-sdk]]) follow it. A Display on screen
  whose message has ended leaves the page at the first read that no longer returns it
  ([[0367-a-site-renders-the-inbox-itself-and-an-ended-display-leaves-the-page]]). One whose message is still
  live stays until it is closed or the page is left
  ([[0328-a-display-shares-the-page-with-on-site-forms-by-one-priority]]), even if the read says it was closed
  on another device. A click on an ended one still on screen records nothing and still follows its link.
- **The server alone ends a message.** The browser never compares an Expiry with its own clock: an
  expired message leaves the Inbox and the count at the first read that no longer returns it.
- **A write applies at once and is never retried.** Close, click, read, unread and remove set a state
  (a `PUT`, not a toggle), so a repeat is harmless and the last to reach the server wins. The page
  shows the new state before the answer; a write that fails is lost, and a later read brings back the
  server's state. A read already under way does not undo a write the page made. A write of a token
  that was switched away is never sent (ADR 0321).
- **A failed read changes nothing on the page.** It is no withdrawal: the page keeps its last answer
  and goes on showing Displays from it. It is not retried; the next page view or return reads again.
  An expired or refused token follows ADR 0321.
- **No claim on a popup.** Two tabs opened at once may both show the same `popup` or `slide-in` in one
  visit; recording the show twice is harmless.

## Considered options

- **A poll of every visible tab once a minute**, on the configuration's timer (ADR 0296). We decided this first
  and dropped it: the configuration is public and revalidates from a cache; a personal read is `no-store` and
  finds the Contact each time, 1,440 times a day per open tab, for a freshness no case needs.
- **A poll every ten minutes, as Customer.io.** Cheaper, but a timer kept for a case that does not
  come.
- **A WebSocket or server-sent events.** A new message would show at once, but neither carries the
  token in a header, and every tab would hold a connection.
- **A refresh call for the site.** Each site would have to know when to call it.
- **Conditional reads with an `ETag`, or a cursor.** No SDK sends one, and a 304 saves only the body.
- **One tab reads for all.** Fewer requests, but a leader to elect and its failures to handle.
- **Leave an ended Display on screen until it is closed**, so that a message the person is looking at does not
  vanish under them. We decided this and dropped it: in a prototype an offer for what was just bought followed
  the person from page to page ([[0367-a-site-renders-the-inbox-itself-and-an-ended-display-leaves-the-page]]).
- **End an item at its Expiry by the browser's clock.** A wrong clock would end it early or late.
- **Retry or undo a failed write or read.** No product retries a write, and the next read already
  corrects the page.
- **A claim before a popup opens.** A request before every show to spare a rare double one.

## Consequences

- The Form host's personal read grows with the page views of signed-in Contacts, as the tracked page
  views do, not with the time a page stays open.
- A page left open learns of nothing until the person navigates or returns to the tab: a badge there
  may lag for as long.
- An offer bought on another device may stay on screen until the page's next read.
- A message sent in answer to an interaction shows at the next page view at the earliest; a later
  decision that needs it sooner reopens this one.
- The site does not start a read. It learns from the Inbox's status whether one is under way, done or not
  possible ([[0369-a-site-reads-the-inbox-through-one-subscription-of-the-browser-sdk]]).
