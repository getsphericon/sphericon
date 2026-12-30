---
build: [3822, 3823, 3827, 3829, 3830]
---

# A browser reads a Contact's Site messages only with an Identity token

Builds on [[0171-an-identify-through-the-collect-key-is-a-claim-until-the-customers-server-proves-it]] (the
tracker's token gains a renewal hook, and `reset()` reaches every tab).

## Context

A Site message waits for its Contact, and any browser that proves it is that Contact reads it
([[0320-a-site-message-is-one-outbound-message-with-a-display-and-an-inbox-item]]). Under ADR 0171 the public
collect key only claims: whoever types another person's email into a form binds an anonymous Visitor to that
person's Contact. Under ADR 0090 the audience answer admits on that claim, and returns form ids only, since a
form holds no personal content. A Site message does: Liquid, an offer, a count of unread items. Decided in
getsphericon/sphericon#3040.

Products split on this. Customer.io, Intercom, Knock and Braze serve a person's in-app messages to an
unsigned identifier by default and name the risk of someone posing as another person; signing it is
an option. Iterable's web SDK and Courier require a signed token. Braze, Iterable and CleverTap keep
content or the token in Web Storage, and Braze warns its cards reach the next user of a shared device
without a wipe; Knock holds both in memory. Knock, Novu, Iterable and Customer.io renew a token
through a hook shortly before it expires; Novu and Knock drop a late response of the previous user.
No product binds the token to an origin.

## Decisions

- **Only an Identity token that verifies opens anything personal**, carried with every personal request: the
  Inbox, its count, whether there is anything at all, a Display's content, and marking an item read, closing a
  Display or recording a click. A Visitor's Contact, a claim, a Form submit and a Link identity token open
  nothing. A read finds the Contact as a proven Identify does (`sub`, then email, then phone) and writes
  nothing; a token naming no Contact reads an empty Inbox. A token that does not verify refuses the request.
  Besides the token a request needs Tracker consent `granted`
  ([[0323-a-site-message-is-shown-only-with-tracker-consent-and-measured-only-when-tracked]]).
- **A site without a sign-in shows no Site messages.** The `site` Sender's setup says so and leads to the
  Identity secret, as the web push Sender's does (ADR 0179).
- **Personal content travels apart from public content.** Site messages are never in the public configuration or
  the audience answer (ADRs 0090, 0296). A request of its own on the Form host carries the token in a header,
  never in the URL, and its response is `Cache-Control: no-store`. The SDK holds the token, the content and the
  count in page memory only, never in Web Storage, IndexedDB or the Cache API. A read is a plain one of
  everything live, never conditional, once per page view
  ([[0329-a-browser-reads-site-messages-once-per-page-view]]).
- **The token is not bound to a site.** No `aud`, no Origin check: the token is the credential, a
  Workspace's sites share one Inbox per Contact (ADR 0320), and where a Display appears is the page
  rules'.
- **Every page passes its own token.** A new tab or page load reads nothing until the site gives the
  SDK a token on that page.
- **Expiry.** The site may register a hook, `onIdentityTokenExpiring`, that returns a new token
  ([[0369-a-site-reads-the-inbox-through-one-subscription-of-the-browser-sdk]]). The SDK calls it a minute
  before the token's `exp` and when the server refuses an expired one. Without a new token, at `exp` the SDK
  stops personal requests, removes the Displays, the Inbox and the count, and the Inbox's status tells the site
  that the token expired.
- **A token for someone else is a switch.** A new token naming the same alias keys renews. One naming
  others clears everything personal, aborts the requests in flight, drops every late response of the
  previous token and sends none of its writes.
- **`reset()` clears everything personal and reaches every tab** of the site and Workspace, as a
  withdrawal of Tracker consent does (ADR 0296). It also writes a sign-out marker with no personal
  data to Web Storage; a tab checks it on `pageshow`, on becoming visible and before each personal
  request, and a changed marker resets it. A frozen tab or a page restored from the back-forward cache
  thus never shows the previous person's Inbox.
- **A write names only the token's Contact's messages.** Another Contact's id and an unknown one get
  the same refusal. After a Merge the survivor reads the messages of both.

## Consequences

- The SDK gains the token renewal hook and the cross-tab reset; the Form host gains the personal read and write
  paths (new contracts under ADR 0036).
- A copied token reads its Contact's Site messages until its `exp`, and a site that ends a session on
  its server without calling `reset()` leaves the page's token working until then. No single token
  can be revoked; regenerating the Identity secret revokes them all. The integration guide says to
  call `reset()` at sign-out and to issue short-lived tokens.
- There is no offline Inbox: nothing personal outlives the page.

## Considered options

- **The Visitor's Contact, once a proven Identify bound it.** It outlives the sign-out, as ADR 0171
  found for Telegram.
- **A claim for a Display, a token for the Inbox.** Typing another person's email would show their
  offer.
- **A Link identity token from a click.** A forwarded email would open the recipient's Inbox to whoever
  it reached.
- **The token in Web Storage, shared by tabs**, as Customer.io and Iterable keep it. It outlives the
  sign-out on a shared computer.
- **A token bound to one site.** A Workspace's sites share one Inbox, and no product found binds one.
