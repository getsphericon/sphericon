---
build: [2974]
terms: [Tracker consent]
---

# The tracker waits for Tracker consent when asked, and forms show without it

The tracker wrote its Visitor cookie (`sph_vid_<collect key>`, 365 days) and a localStorage queue on `init()`,
with no way for a site's consent banner to hold it back. ePrivacy art. 5(3) makes any storing in, or reading
back from, the visitor's device need consent unless it is strictly necessary for a service the visitor asked
for, whether or not it is personal data (Planet49; EDPB Guidelines 2/2023). WP29 Opinion 04/2012 exempts
customisation the user explicitly requested, by a click, only for the session or a short term. Showing a form
stores nothing. Klaviyo splits its tracking scripts from its forms so that a consent manager can block one and
keep the other. The legal targets are the US and the EU. Decided in the frequency ticket of the on-site map
(getsphericon/sphericon#957).

## Decisions

- **The tracker has a Tracker consent state:** `granted`, `pending` or `denied`. The site, or its consent
  manager, reports its choice through the SDK on each page
  ([[0296-the-browser-refreshes-tracker-consent-and-on-site-forms-together]]); until it does, the Workspace's
  default holds. It is apart from a message's Engagement tracking consent
  ([[0120-engagement-tracking-is-consented-per-destination]]).
- **The Workspace can make waiting the default.** The default is `granted`, so a site with no banner works at
  once, and `pending` when the Workspace turns on **Require visitor consent before tracking** on the Tracking
  page. So an EU customer protects visitors by default with one switch (GDPR art. 25) and grants from the
  banner's callback. The switch reaches the installed SDKs and the pages already open (ADR 0296).
- **Until consent is granted the tracker stores nothing and sends nothing about the visitor:** no Visitor
  cookie, no queue, no Events; a `denied` state also clears what an earlier grant stored. The cookie is the
  site's, not the host's, so `denied` removes it for every subdomain
  ([[0359-the-visitor-cookie-is-the-sites-not-the-hosts]]).
- **No web push without a grant** ([[0179-a-web-push-binding-reaches-a-contact-only-by-proof]]):
  `subscribeToPush()` resolves `unavailable` without asking the browser, since no Visitor exists to own the
  Binding. `denied` also stops the push reports and leaves the browser's subscription alone, which the visitor
  allowed in the browser.
- **On-site forms still load and show**, but for one whose rules need to know the visitor or the visit (ADR
  0296). A close or a submit is remembered only for the session, as the visitor's own request; a frequency rule
  the author set is kept only after a grant. A Form submit still works, as something the visitor sends on
  purpose, but binds no Visitor (ADR 0086) since there is none.
- **Adapters for consent managers come later.** Google Consent Mode v2, IAB TCF v2, Cookiebot and OneTrust each
  expose an API the tracker could read; until then the site calls the SDK from its banner's callback.
- **The consent calls are a contract** customer sites carry (ADR 0036).

## Considered options

- **The Workspace's default written into the snippet, and a state given in `init`.** We decided this first and
  dropped it: a visitor can stay on a page through a change of the default, and a page that reads its rules only
  at startup misses the change (ADR 0296).
