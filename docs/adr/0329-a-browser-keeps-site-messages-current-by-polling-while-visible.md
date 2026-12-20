---
status: accepted
build: none
---

# A browser keeps Site messages current by polling while visible

Amends [[0321-a-browser-reads-a-contacts-site-messages-only-with-an-identity-token]] (a personal read
is a plain read of everything live, never conditional) and
[[0296-the-browser-refreshes-tracker-consent-and-on-site-forms-together]] (its minute check now
reads Site messages too).

## Context

A shopper keeps the store open on a laptop while the cart offer arrives, reads it on the phone and
buys there; a second tab is open, the laptop sleeps, the network drops. When does the page learn of a
new message, a read count or an ended offer? Decided in getsphericon/sphericon#3044. Each decision
below takes what a product already does, and the simpler of the choices found.

What the products do. Knock, Novu, Courier, SuprSend and MagicBell hold a WebSocket after a first
fetch; Customer.io polls on an interval (600 seconds by default, set by its server) and opens a
stream only when the server asks; Braze and CleverTap read at a session start or on their own pings;
Iterable and Intercom read only when the site calls them. Knock, SuprSend, MagicBell and Customer.io
stop while the tab is hidden, and MagicBell and SuprSend read again on the return. Knock, Courier,
SuprSend and MagicBell keep one connection per tab; Novu and Customer.io share one. No SDK sends an
`ETag`; most fetch the whole list. Courier, SuprSend, MagicBell and Knock's guides change a message
on screen when it changes elsewhere; Customer.io, Iterable and CleverTap leave it until the next load.
Most compare an expiry with nothing but the server's answer. Knock, Novu, SuprSend and MagicBell
apply a read or a dismissal at once and never undo it, Courier undoes it on failure, and no product
retries a write itself. On a failed read most keep the last list. Only Customer.io keeps a popup
from opening in two tabs at once, through a `localStorage` key that is not atomic.

The platform adds its own reasons. Neither `EventSource` nor a browser WebSocket can send a header,
and the token never travels in a URL (ADR 0321). Browsers slow or freeze timers in a hidden tab. A
304 saves only the body of a small JSON. A browser's clock may differ from the server's.

## Decisions

- **A poll, not a stream.** A personal read is an ordinary `GET` on the Form host with the Identity
  token in a header (ADR 0321). No server-sent events, no WebSocket and no refresh call for the site.
- **Once a minute while visible, on the configuration's timer.** The SDK reads Site messages on the
  same minute check that refreshes the public configuration (ADR 0296). The minute is fixed: no
  server-set interval and no Workspace setting.
- **When it reads.** When the site gives a token under `granted` Tracker consent, or the grant
  arrives with a token waiting (ADR 0323); on a switch to another Contact (ADR 0321); on each minute
  check of a visible tab; and when the tab becomes visible or a page returns from the back-forward
  cache with its last read older than a minute. A hidden tab reads nothing, its first read included.
  A navigation, a single-page one included, reads nothing: the Page rules run again on what the page
  holds (ADR 0328). Neither a renewal for the same Contact nor the `online` event reads.
- **One answer holds everything live.** A read returns every live Site message of the Contact: each
  Display's content and Page rules, each Inbox item and whether it is read. The SDK counts the Inbox
  itself. No paging, no `ETag` and no cursor; the answer stays `Cache-Control: no-store` (ADR 0321).
- **Every visible tab reads for itself.** No tab leads and none shares its answers; across tabs
  travels only the sign-out of ADR 0321.
- **Each read replaces what the page knew.** The Inbox and its count, open or not, follow it. A
  Display already on screen stays until it is closed or the page is left (ADR 0328), even if the read
  says it was closed on another device or ended; a click on an ended one records nothing and still
  follows its link.
- **The server alone ends a message.** The browser never compares an Expiry with its own clock: an
  expired message leaves the Inbox and the count at the first read that no longer returns it.
- **A write applies at once and is never retried.** Close, click, read, unread and remove set a state
  (a `PUT`, not a toggle), so a repeat is harmless and the last to reach the server wins. The page
  shows the new state before the answer; a write that fails is lost, and a later read brings back the
  server's state. A read already under way does not undo a write the page made. A write of a token
  that was switched away is never sent (ADR 0321).
- **A failed read changes nothing on the page.** It is no withdrawal: the page keeps its last answer
  and goes on showing Displays from it. It retries as the configuration does (ADR 0296), and waits as
  long as a `Retry-After` on a 429 or 503 says. An expired or refused token follows ADR 0321.
- **No claim on a popup.** Two tabs opened at once may both show the same `popup` or `slide-in` in one
  visit; recording the show twice is harmless.

## Considered options

- **A WebSocket or server-sent events after the first read.** A new message would show at once, but
  neither carries the token in a header, and every tab would hold a connection.
- **A refresh call for the site.** Each site would have to know when to call it.
- **Every ten minutes, as Customer.io.** Fewer requests, but a timer of its own and a count up to ten
  minutes behind.
- **Conditional reads with an `ETag`, or a cursor.** No SDK sends one, and a 304 saves only the body.
- **One tab reads for all.** Fewer requests, but a leader to elect and its failures to handle.
- **Take a Display off the screen when it ends elsewhere.** A message the person is looking at would
  vanish under them, and ADR 0328 keeps what is on screen.
- **End an item at its Expiry by the browser's clock.** A wrong clock would end it early or late.
- **Retry or undo a failed write.** No product retries one, and the next read already corrects the
  page.
- **A claim before a popup opens.** A request before every show to spare a rare double one.

## Consequences

- The Form host's personal read serves one answer per Contact, and its load grows with signed-in
  visible tabs: one read a minute each.
- A new message reaches a page that stays open within about a minute; a hidden tab learns of it when
  it becomes visible.
- An offer bought on another device may stay on screen until the person closes it or leaves the page.
- The SDK exposes nothing about polling to the site.
