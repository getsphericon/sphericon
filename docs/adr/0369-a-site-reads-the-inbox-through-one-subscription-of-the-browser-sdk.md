---
status: accepted
build: [3822, 3826, 3829, 3830]
---

# A site reads the Inbox through one subscription of the browser SDK

> **Amended by [[0371-a-site-message-is-plain-text-with-one-link-and-its-test-send-lives-for-an-hour]]:**
> the text is plain in a Display too, and an item's button is the label of its one link.

Amends [[0321-a-browser-reads-a-contacts-site-messages-only-with-an-identity-token]] (the shape of the renewal
hook, and a status in place of the expiry event),
[[0322-a-site-message-keeps-one-state-for-every-device-and-ends-for-good]] (a followed link reads the item),
[[0323-a-site-message-is-shown-only-with-tracker-consent-and-measured-only-when-tracked]] (a status in place of the
reason event), [[0328-a-display-shares-the-page-with-on-site-forms-by-one-priority]] (the site draws no Display),
[[0329-a-browser-reads-site-messages-once-per-page-view]] (what the SDK tells the site about a read),
[[0363-a-site-message-records-a-view-and-a-click-and-only-the-click-starts-anything]] (a click also reads the item) and
[[0367-a-site-renders-the-inbox-itself-and-an-ended-display-leaves-the-page]] (the Inbox API and the author's warning).

## Context

The SDK draws every Display and the site lists the Inbox itself (ADR 0367). What a site installs, signs, calls and
reports, and what it learns when a read fails, is decided in getsphericon/sphericon#3046.

Every product with a custom inbox gives a list, a count and a way to hear of changes; Customer.io's is the smallest
(`messages()`, `totalUnopened()`, `onUpdates()`, and four calls on a message). Its list is the same empty array while it
loads and when there is nothing. Braze, Iterable and Knock let a site draw an on-page message too, and leave the views,
clicks and closes to it; Customer.io and Intercom draw it themselves. Novu and Knock let the customer's server read a
person's inbox, Customer.io does not. Customer.io, Braze, Courier and CleverTap report a click by a call beside the
site's own link. Only Novu tells an author that no site has connected an inbox.

## Decisions

### Install and sign

- **One SDK, two forms, one API.** The `t.js` snippet offers under `window.sphericon` what the module exports. There
  is no package for a framework yet; one can be added over the same API.
- **The Identity token arrives with Identify.** The site calls `identify({ identityToken })` on every page while the
  person is signed in, and `reset()` at sign-out. No second call opens Site messages, so a site that already proves its
  Identify gets Displays with no new code.
- **One renewal hook, `onIdentityTokenExpiring(callback)`**, registered once and queued in `_spq` before the SDK loads.
  The callback returns a promise of a new token. The SDK calls it when ADR 0321 says: a minute before the `exp`, and
  when the server refuses an expired token. `null` or an error leaves the SDK without a token.

### Displays

- **Only the SDK draws a Display.** The SDK hands none over to the site. A site that wants a message in its own look
  draws an Inbox item, wherever it likes.
- **The site's code sets where and when, the author how it looks.** The site puts `data-sphericon-placement` elements on
  its pages, whose width an `embedded` Display takes, and calls `pause()` and `resume()` (ADR 0328). There is no theme,
  CSS class or `z-index` to set in the SDK, and the shadow root keeps the site's styles out (ADR 0094).

### The Inbox

- **One subscription, `onInboxChange(callback)`.** It calls back at once with what is known and again at each change, with
  the items, the count of unread ones and a status. It is queued in `_spq` before the SDK loads, and returns its own
  unsubscribe.
- **Six acts:** `open`, `markRead`, `markUnread`, `markAllRead`, `remove` and `click`. Each applies at once and is not
  retried (ADR 0329).
- **A status says why there is no list:** `loading`; `ready`, where an empty list means that there is nothing; and
  `unavailable` with its reason: no Tracker consent, no Identity token, a token refused or expired, a failed request.
  A read that fails after one that succeeded keeps the last list and stays `ready` (ADR 0329). The status takes the
  place of the events of ADRs 0321 and 0323.
- **The browser only.** The customer's server has no read of a Contact's Inbox: it does not know this browser's Tracker
  consent, without which nothing is shown (ADR 0323).
- **An item is plain text and checked addresses.** It has an id, a title, a text, an image with its alternative text, a
  link, a button, the time it was sent, whether it is read, and its opt-out link. There is no HTML or Markdown in it, and
  the server lets through only `http` and `https` addresses. It has no fields of the author's own, so an item is the
  same for every site.
- **A link is the site's own `<a>`, with `click` called beside it.** The SDK does not navigate, and sends the report so
  that it outlives the page (`keepalive`).
- **A followed link also reads the item**, besides viewing it (ADR 0363) and ending its Display (ADR 0367).
- **`open` is for an act of the person on that item**: expanding or pressing it. Showing the list opens nothing, even
  where its rows hold the whole text (ADR 0363).

### An author whose site shows no Inbox

- **A warning, not a stop.** With its read the SDK says that the site has subscribed to the Inbox, and the Workspace
  records the first time. Until then the `site` Integration, and the editor of a message with an Inbox item, say that no
  site has shown the Inbox yet. The message can be sent.

### Who does what

| The site                                                 | Sphericon                                                        |
| -------------------------------------------------------- | ---------------------------------------------------------------- |
| Signs the token, gives it on every page, renews it       | Verifies it at every personal request                            |
| Calls `reset()` at sign-out                              | Clears everything personal in every tab                          |
| Reports Tracker consent                                  | Reads and shows nothing without `granted`                        |
| Puts Placements on its pages, pauses new overlays        | Draws Displays: Page rules, priority, accessibility, the opt-out |
| Lists Inbox items as text, with the opt-out link of each | Keeps their state for every device and ends them                 |
| Calls the six acts when the person acts, keeps no copy   | Records the view and the click of a tracked message              |
| Nothing for a navigation inside a single-page site       | Notices it, reads again and checks the Page rules                |

## Considered options

- **Hand a Display to the site**, as Braze and Iterable can. Each site would write again the priority shared with forms,
  the accessibility and the opt-out, and report its own views. It can be added later.
- **Theme settings in the SDK**, as Intercom has. The look would have two owners.
- **A call of its own for the token.** Two calls that must name the same person.
- **Separate calls for the list and the count**, as Customer.io has. The site would combine them itself, with no sign of
  what is still loading.
- **A read for the customer's server**, as Novu and Knock have. It can be added once a case shows how consent is known.
- **HTML or Markdown in an item**, as Knock and SuprSend send. Every site would have to sanitize it.
- **The author's own data fields**, as most products have. An item would work only on a site written for them.
- **A `click` that navigates, or a redirect address.** The first takes the link from the site, with its new tabs and its
  router; the second hides where it leads.
- **Refuse or hide an Inbox item until a site lists the Inbox.** No product found does it, and an author may prepare a
  message before the site is ready.

## Consequences

- A site that does not call `click` has no clicks in the report, and its Displays do not end by one. Neither this nor a
  missing opt-out link can be seen from our side: the integration guide states both as duties.
- An item whose text is all in the list stays unread until the person presses it, follows its link or marks it.
- Without the renewal hook, Site messages leave a page still open at the token's `exp`.
- A site that shows Displays only and does not subscribe learns of an expired token from the renewal hook alone, and of
  no other reason why nothing shows.
- The first subscription proves that code is installed, not that a person sees a list.
- How the author's text becomes plain text, if it can be formatted in a Display, is decided in
  getsphericon/sphericon#3048.
