# On-site forms load from a host of their own, and the audience answer names only forms

Display rules split the work: the browser decides when, the server decides whom (ADR 0089). The tracker was one
script, `t.js`, and `/collect`, both on the Workspace's Tracking domain, a CNAME to the Instance's edge (ADR
0059, ADR 0071). uBlock Origin on Firefox and Brave resolve a CNAME and apply their lists to the canonical name,
so one listing of the edge's name would block every customer at once. Popups annoy more than tracking does, and
an annoyance list that blocks them should not take clicks, attribution and Identify with them. Klaviyo serves
its forms from `static.klaviyo.com` and Sleeknote keeps its analytics on a host of its own; Drip, Customer.io
and Braze are blocked as one host. Decided in the delivery ticket (getsphericon/sphericon#956).

## Decisions

- **The Form host serves `/t.js`, form configuration, display code, version content, audience answers and Form
  submits.** A Self-hoster sets `SPHERICON_FORM_URL`, defaulting to the Instance's app origin. The Tracking
  domain remains the endpoint for tracking requests. Blocking only the Tracking domain leaves the SDK and form
  routes reachable. Blocking the Form host can prevent the SDK itself from loading
  ([[0296-the-browser-refreshes-tracker-consent-and-on-site-forms-together]]).
- **One snippet loads the SDK and identifies the Workspace's collect endpoint.** The customer's
  Content Security Policy allows the SDK and display code from the Form origin, connections to the
  Form and tracking origins, and the inline stub through a nonce or hash.
- **The config is public and cached.** It lists the live forms with their versions: triggers, page rules,
  schedule, frequency and the kind of audience, and whether the success step shows its "check your inbox" block
  ([[0428-marketing-email-goes-only-to-a-verified-address]]). A version's content is read by itself, only when it is needed
  (ADR 0296). Neither holds a Segment, a Condition or a draft, since a Condition can reveal what a customer
  selects on ("lifetime value over 1000"). The config is cached for a minute and checked again each minute while
  the page is visible, so a Publish shows within about one, also on a page that stays open.
- **The audience answer names only forms.** When a live form has an audience other than everyone, the tracker,
  once it has Tracker consent, asks which forms its Visitor is admitted to; the server evaluates the Conditions
  of the pinned Segment versions ([[0089-display-rules-the-browser-decides-when-the-server-decides-whom]]) for
  the Visitor's Contact at that moment and returns form ids, nothing else. The tracker asks again after an
  Identify or a Form submit, and when the set or the versions of such forms change (ADR 0296). It counts against
  the existing collect limits per Workspace and per IP (ADR 0025).
- **No merge tags in a form.** A form that greeted a Contact by name could not be cached and would
  hand a Contact's attributes to whoever holds the public key and a Visitor id.
- **New contracts under ADR 0036:** the display code's path, the config and audience paths on the
  Form host, the `data-sphericon-placement` attribute, the URL parameter that shows a form, and the
  call that shows a form from the site's code.

## Considered options

- **Separate paths on the Tracking domain.** A path rule would block forms alone, but a listing of
  the edge's canonical name would still block everything.
- **A second DNS record at the customer** (`forms.example.com`). The same effect as the Form host,
  for one more setup step per customer.
- **One personal request per page view, uncached.** Every page view of every site would reach the
  Instance.
- **The SDK on the Tracking domain, and only the forms on the Form host.** We decided this first and dropped it:
  a blocked Tracking domain would take the SDK, and the forms with it (ADR 0296).
