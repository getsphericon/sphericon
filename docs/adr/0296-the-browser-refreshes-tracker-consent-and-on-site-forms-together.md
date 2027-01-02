---
build: [2974]
terms: [Tracker consent, Form host]
---

# The browser refreshes Tracker consent and On-site forms together

Builds on ADRs 0059, 0090, 0092 and 0093. A visitor can stay on a page through a publication, a stop or a change
of the Workspace default. Loading rules only at startup misses those changes. Filtering Events at the server
alone would still let a browser create a Visitor before permission.

## One installation

Serve the static `/t.js` SDK, public configuration, display code, form content, audience checks
and Form submits on the Form host. Keep tracking calls on the Tracking domain at `/collect`.
A blocked Tracking domain must leave an ordinary form usable through submission. Blocking the
Form host can now prevent the SDK itself from loading. Use a single installation snippet.
There is no legacy installation to migrate. ADR 0036 still governs published paths going forward.

Fetch the public Workspace configuration at startup without visitor identifiers, credentials
or referrer. Include the consent default, the Workspace's sites
([[0431-a-visitor-goes-on-between-the-workspaces-sites-in-the-fragment-of-a-link]]) and a list of live form IDs,
versions and display rules.
Fetch a version's content separately when needed. Keep drafts, Segment definitions, Conditions
and personal audience answers out of public caches (ADR 0090).

Use the HTTP cache and ETag revalidation. Check each minute while visible, even with an empty
list. Check on return and on a route change if stale. Count cache age toward the minute.
This bounds ordinary discovery delay without a persistent connection. Offline or suspended
tabs can take longer. With missing or expired configuration, suspend tracking and new displays,
retry with backoff and keep an open form intact. A failed refresh is not a withdrawal.
A click on a Teaser made meanwhile waits for the next configuration, and for a personal audience's answer
under it. The form then opens if it is still live and the visitor still qualifies, and its Teaser goes if not.

## Tracker consent

The site collects and remembers the choice, interprets GPC and Do Not Track, and reports the
choice on each page. Provide an API and integration examples for Cookiebot, OneTrust, Google
Consent Mode and a site's own banner. The Workspace switch **Require visitor consent before
tracking** defaults to off. Explain on the Tracking page that enabling it stops tracking until
the site grants permission and leaves non-personalized forms available. Link to the integration
guide. Apply changes to installed SDKs on refresh.

- With no site decision the default is `granted` when off and `pending` when on. An explicit
  state from the site takes precedence, including a command queued before the SDK loads.
  A late configuration response cannot override it.
- Expose `setTrackerConsent(state)`, `getTrackerConsent()` and `onTrackerConsentChange(callback)`.
  Accept `_spq.push(['setTrackerConsent', 'granted'])` and the other two states. No second
  default in `init`. Report effective state changes, including a changed Workspace default.
- During initial configuration loading, hold calls in page memory until the policy is
  known. Replay in order only those allowed at call time under that policy. Drop them on
  timeout or refusal. Never replay activity from before a grant while waiting for the banner.
- Once the configuration has expired or its refresh has failed, hold the calls that the site's choice and the
  last known policy allow at call time, in a hidden tab too. Replay them in order, each with the time and the
  Visitor of its call, once the refreshed configuration still permits tracking. Drop them on a withdrawal or
  without a grant. A call that only the Workspace default allowed is dropped too when the refreshed default
  requires consent, even if the site has granted since.
- Hold at most 100 calls, the oldest Events dropped first, and store none before the grant is confirmed.
- A Form observation not yet delivered when the configuration is refreshed waits in page memory, as
  unsent Events and Identifies do, one made during the refresh or after it failed included. It leaves once the refreshed
  configuration still permits tracking, and is dropped without a grant.
- A close or a submit made in the same time is kept for the tab session at once. It moves to `localStorage`,
  with the time and the visit of its moment, once the refreshed configuration still grants, and is dropped
  from the wait on a withdrawal.
- A form submitted in the same time waits for the refreshed configuration, 5 seconds at most and only
  while the page is visible: the browser may freeze or close a hidden one. Once it still grants, the submit
  names the Visitor and the page of its moment. Without an answer in that time or without a grant, and after a
  withdrawal even if consent is granted anew, the form is sent without them: a submit is never lost, refused or
  sent twice for want of a configuration.
- In `pending`, leave prior identifiers and persisted events untouched and unread. In `denied`,
  clear the Visitor cookie, local queue, in-memory identifiers, tokens and unsent events,
  cancel retries and propagate withdrawal to other tabs of this site and Workspace. A later
  grant starts a new Visitor. Withdrawal leaves server history intact. Identity reset leaves
  the consent state intact.
- Only `granted` permits tracking, Identify, reading a Link identity token or linking Telegram
  (`telegramStartLink()` otherwise returns `null`). Preserve ADR 0179 for web push. Never infer
  permission to send marketing messages from Tracker consent.

## Eligibility and display

Without a grant, allow everyone and anonymous audiences without creating a Visitor or asking
for a personal audience answer. Skip any rule needing identity, Segment membership or exclusion,
visit history or a tracked Event. Current URL, device, elapsed page time, scroll, desktop exit
intent and clicks still work. Remember closes and successful submits in `sessionStorage` for
the tab session only. A deliberate submit works without binding a Visitor.

With a grant, refresh the audience answer on grant, Identify, Form submit and changes to the
set or versions of personalized forms. Only ask when needed. Re-evaluate without replacing an
open form. Retain ADR 0089's split between browser triggers and server audience selection.

Detect SPA navigation automatically. Re-evaluate on each page view and configuration change.
A refresh preserves the page start time, the overlay limit and each form's history across
versions. A new 30-second trigger can qualify immediately after 40 seconds on the page.
Apply ADR 0092's priority and one-overlay rule. Cancel obsolete pending triggers on refresh.

## A form already on screen

Keep the displayed version through completion, including its field mappings and consent text
(ADRs 0085, 0086 and 0088). Deactivation or replacement leaves that formerly live version
eligible for submission for one hour from the change. This lets a visitor finish without
leaving old versions open indefinitely. Archive revokes acceptance immediately, including
during that hour. Check on the server even if a tab still has old configuration. Restore does
not republish a form. Keep the existing submission checks and record the version actually shown.
