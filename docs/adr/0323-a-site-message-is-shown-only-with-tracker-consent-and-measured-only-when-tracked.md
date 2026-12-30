---
build: [3822, 3828, 3829, 3835, 3837]
---

# A Site message is shown only with Tracker consent and measured only when tracked

Amends [[0296-the-browser-refreshes-tracker-consent-and-on-site-forms-together]] (Tracker consent now gates Site
messages too).

## Context

A Site message is shown in a browser, sent to a Contact and measured per Presentation
([[0320-a-site-message-is-one-outbound-message-with-a-display-and-an-inbox-item]]). Four permissions could
govern it: the browser's Tracker consent (ADR 0296), Send-eligibility (ADR 0013, ADR 0077), the Frequency cap
(ADR 0137) and Engagement tracking consent (ADR 0120). Decided in getsphericon/sphericon#3042.

The law weighed here:

- Under the EDPB's Guidelines 2/2023 on the technical scope of ePrivacy art. 5(3), a request that
  script makes the browser send, with information held on the device (page memory included), is an
  access to the terminal equipment. Every personal request carries the Identity token, so each is
  one. The exemption for what is strictly necessary for a service the person explicitly requested
  is narrow, and the ICO holds that "no advertising purposes meet the strictly necessary exception".
- The CJEU (C-102/20, StWL) found that advertising shown in a person's inbox is "use of electronic
  mail for direct marketing", unlike a banner at the edge of a page, and the ICO counts in-app
  messages as electronic mail. Under art. 13(2) a soft opt-in needs an easy opt-out "on the occasion
  of each message".
- GDPR art. 21(3): after an objection, personal data "shall no longer be processed" for direct
  marketing.
- The ICO and the CNIL (recommendation 2026-042 on tracking pixels) put measuring whether a person
  viewed or clicked a marketing message under consent.

Products split. Intercom, OneSignal and Airship start nothing until the site grants consent;
Bloomreach and Mautic show only what is not personal and track nothing without it. Braze,
Customer.io, Intercom, Airship and OneSignal require no opt-in for in-app messages, and an email
opt-out does not stop them; notification infrastructures (Knock, Novu, Courier) treat the inbox as a
preference channel. No product removes delivered in-app messages after an opt-out, and the customer
builds the opt-out UI. Braze, Customer.io and OneSignal leave in-app messages out of their frequency
caps. Per-person consent to measurement exists only for email (Notifuse), and Bloomreach drops an
in-app event without consent.

## Decisions

- **Nothing personal without Tracker consent `granted`.** In `pending` and `denied` the SDK makes no personal
  request: no Display, no Inbox, no count, no write. The Inbox's status tells the site why
  ([[0369-a-site-reads-the-inbox-through-one-subscription-of-the-browser-sdk]]). A token the site gives in
  `pending` waits unused in page memory and is read on the grant. A `denied` clears it and everything personal
  in every tab as ADR 0296 has it, a Display on screen included; after a later grant the site gives the token
  again. Tracker consent never grants a send (ADR 0296).
- **Send-eligibility has its negative layers and no positive one.** Suppression (a manual ban only: nothing
  bounces), an `everything` Unsubscribe, a source Unsubscribe and the Control group apply, keyed by (`site`,
  Contact). No Confirmation is required, as on email for a Contact the customer brought. Consent stays per Channel: an email
  opt-out, of everything or of a Topic, leaves `site` alone. The legal basis is the Workspace's: the `site`
  Sender's setup and the integration guide say that in the EU an Inbox is electronic mail for direct marketing.
- **Every Site message carries its opt-out.** It is a link to the Preference page of (`site`, Contact). The SDK
  renders it on every Display; every Inbox item is returned with it, and the site, which renders the Inbox
  itself, must show it ([[0367-a-site-renders-the-inbox-itself-and-an-ended-display-leaves-the-page]]). The
  author cannot remove it, as with an email's footer. Opting out of the message's Sending source comes first,
  then `everything` and Engagement tracking consent; no Personal frequency cap. The page widens on the proof of
  a verifying Identity token. A member and the customer's server add an opt-out as on every Channel; only the
  person lifts it. An opt-out, a Suppression and a tracking refusal on `site` are keyed by the Contact, so they
  go with it at its Erasure, after which they would refuse no one
  ([[0366-a-site-messages-content-is-deleted-when-it-ends]]).
- **An opt-out ends what it covers.** A source or `everything` Unsubscribe and a Suppression end at once every
  live Site message of the Contact they cover, read or not, both Presentations (Ended,
  [[0322-a-site-message-keeps-one-state-for-every-device-and-ends-for-good]]). A send not made yet meets
  Send-eligibility when it is made. Joining the Control group ends nothing.
- **The Frequency cap applies, with no default.** `site` has its own cap like every Channel, none until the
  Workspace sets one, counted by Contact. A Site message counts once whatever its Presentations. How often a
  Display returns within a visit is no part of the cap
  ([[0328-a-display-shares-the-page-with-on-site-forms-by-one-priority]]).
- **Measurement needs Engagement tracking consent of (`site`, Contact).** It works as on email
  (ADR 0120): the Workspace's Engagement tracking default decides where none is recorded, the send
  stamps the message `tracked`, a `denied` reaches back and deletes what was measured, and rates
  count tracked messages only. Since nothing shows without `granted`, every Presentation of a tracked
  message is observed.
- **The state of a message is not a measurement.** Close, click, read, unread and remove are kept
  for every Site message, since a Display would otherwise return on another device. Of an untracked
  message they make no Event, report line, trigger, Condition, Order attribution or Split test vote.
  A `denied` deletes the measurements of earlier messages and keeps their state.
- **What an Automation infers follows ADRs 0122 and 0123.** A Branch's test of its own Site message
  is two-valued when the message is tracked, so not shown and not clicked are known, and unknown
  when it is not. A count of `site` Events in a Condition is unknown while (`site`, Contact) is not
  tracked. A message never shown, because the person did not come or no browser granted, is not
  shown: that is a fact of delivery, not of tracking.

## Considered options

- **Show in every Tracker consent state as a service the person asked for.** Regulators deny the
  strictly necessary exemption to advertising, and each request reads the token from the device.
- **Show without measuring until a grant.** The same access for the same advertising purpose.
- **A Confirmation on `site`.** Every audience starts empty until the customer imports consent, and
  no product found gates in-app messages so; email asks for none of a Contact the customer brought either.
- **The opt-out left to the customer's own settings**, as most products do. A soft opt-in needs one
  on each message, and a Workspace would ship messages with none.
- **A delivered message kept until its Expiry after an opt-out**, as products do. A Display still
  shown after the objection is still direct marketing.
- **A Personal frequency cap on `site`.** No product offers one, and closing, removing and leaving a
  source cover the need.
- **Tracker consent alone for measurement.** The Preference page of `site` would have nothing to
  refuse, and a refusal would not reach back.
- **Both consents checked per observation.** With `granted` required to show anything, the browser's
  half always holds.
- **A click counted whenever it reaches the server.** It is the view and click measurement the ICO
  and the CNIL put under consent.

## Consequences

- A Workspace that requires visitor consent shows Site messages only to people who grant it on
  that browser; one that does not require it shows them by default.
- The SDK gains the opt-out link of a Display; the Preference page gains the `site` Channel and the token as
  proof.
- Engagement tracking consent gains the `site` Channel, with the Destination being the Contact.
- Reports and Split tests count tracked Site messages only
  ([[0364-a-site-messages-report-is-emails-with-views-and-its-split-test-reaches-everyone-at-once]]), and only a
  tracked one makes the Events that a Rule or an Automation reads
  ([[0363-a-site-message-records-a-view-and-a-click-and-only-the-click-starts-anything]]).
