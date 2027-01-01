---
build: [4402, 4403, 4404, 4405, 4406, 4407, 4408, 4409, 4410, 4411, 4412, 4413, 4414]
terms: [Verified address, emailVerified, email.verified]
---

# Marketing email goes only to a Verified address

> Builds on [[0013-double-opt-in-confirmation]] (the policy and its default),
> [[0088-phone-consent-from-an-on-site-form-comes-from-a-message-the-person-sends]] (a form's email),
> [[0268-marketing-email-on-a-saas-instance-is-armed-after-a-person-states-the-list-consented]] (when the Consent
> statement is asked), [[0274-an-email-confirmation-follows-the-person-to-a-new-address-and-a-phones-does-not]]
> (marketing after a change of address) and
> [[0339-a-business-event-is-about-one-person-and-creates-a-contact-as-a-claim]] (what opens marketing email).

## Context

A customer's site registers a person, sends the Contact here at once and asks the person to verify the
address later, on the site itself. Until then the address may be mistyped or somebody else's. The site had no
way to say so: with confirmed opt-in off, its default, the Contact could be mailed at once. With it on, the
site had to record a consent to say that an address works, which are two different facts. A person who
verified an address to sign in may never have been asked about marketing.

A flag in a Custom field and a filter on every send would do it, until one filter is forgotten. [Gmail](https://support.google.com/a/answer/81126) asks a sender to "confirm each recipient's
email address before subscribing them", and Spamhaus and M3AAWG hold confirmed opt-in the best practice.

## Decisions

### Two facts

- **An email address is verified or it is not.** Verified means that somebody showed the address belongs to the
  person. An address nobody vouched for is not verified, whatever door it came through: there is no third
  state for "not told".
- **Consent stays a fact of its own**, the Confirmation. Neither one implies the other: `POST /confirmations` and
  `emailConsent` verify no address, and `emailVerified` records no consent. One item of the batch upsert may
  carry both.

### The rule

- **Marketing email goes only to a Verified address**, a Broadcast's and an Automation's alike. The Suppression and
  the opt-outs come first, as before. Transactional email and the confirmation email do not need it.
- **One switch of the Workspace, on by default**, takes the place of the require-confirmed-opt-in policy. An Owner
  or Admin turns it off in the console; `/api` and MCP read it. Off, no email address is held back for being unverified, one sent
  with `emailVerified: false` included.
- **It is on in a Workspace made before the rule too**, but for one with a live form that asks for an email and no
  confirmation email set up on a Sending domain that is verified: on there would break the form. Such a Workspace
  keeps the mark of when it was left out, and Needs attention and the setting ask an Owner or Admin to set that
  email up and turn the switch on. Saving the switch either way ends the notice, so a Workspace that turns it off
  after the upgrade is not asked. The mark is a column, since neither the switch nor the forms tell the two apart,
  and the Audit log forgets.
- **An "off" chosen before that upgrade does not last.** Release 0.33.0 had the switch with "off" as the default, and
  nothing stored tells a choice from the default, so the upgrade turns it on there too.
- **Turning it on marks nobody.** The provenance `grandfathered` goes: no address becomes verified by a switch.
- **A Contact whose consent is required still needs it** (ADR 0339), beside a Verified address.
- **The other Channels are unchanged**: SMS and WhatsApp ask for a Confirmation (ADR 0077).

### What verifies an address

| Door                                                                               | Verifies                                                         |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| `POST` and `PATCH` of a Contact, the batch upsert                                  | `emailVerified: true`                                            |
| A proven Identify: an Identity token, a server-only Event source                   | `emailVerified: true`, inside the token when it is one           |
| A CSV import                                                                       | A mapped column, or the Member's answer for the file             |
| The link of the confirmation email                                                 | The click on Confirm, which records the consent too              |
| A return from `everything` on the Preference page, on fresh proof (ADR 0121)       | The return, which records the consent too                        |
| A Data source, for a person with a recorded consent                                | A click the service recorded, or the Connection's switch (below) |
| An Identify that is a claim, `POST /events`, a Form submit, a Contact made by hand | Nothing                                                          |

- **A write verifies only the address it names itself**: `emailVerified: true` needs `email` beside it, while `false`
  also takes back the address the Contact holds.
- **A claim's `emailVerified` is ignored**: the collect key is public, so a browser could vouch for anybody's
  address (ADR 0171).
- **A server may take it back** with `emailVerified: false`. A write that leaves it out changes nothing.
- **A Member does not mark an address verified by hand.** They send a Confirmation request.
- **A new address is not verified** until a write says so or the person confirms. The opt-outs and the consent
  still follow the person (ADR 0265, 0274), and marketing waits for the new address.
- **A link of a Captured message verifies for captured sends only**, as it confirms (ADR 0058).

### People a Data source brings

- **A click the service recorded verifies the address.** The adapter names the exact values that mean the person
  pressed a link in an email to that address, such as Shopify's `marketingOptInLevel` of `CONFIRMED_OPT_IN`. A field is never taken by its
  name: Shopify's `verifiedEmail` [is `true` by default](https://shopify.dev/docs/api/admin-graphql/2026-07/objects/Customer) for a customer
  made in its admin or by its API.
- **Otherwise an Owner or Admin may vouch for them, one Connection at a time**: "treat the addresses of this service's
  subscribers as verified". It is off by default, is in the Audit log, and covers only people whose consent is
  recorded. The setting shows how many subscribers cannot be mailed now.
- **A service's consent alone verifies nothing**, and neither does an order receipt that was delivered or opened.
- **The Contact's page says how the address was verified**: by the person's click, by the customer's server, by an import
  or on the word of whoever vouched for the Connection.

### What follows from it

- **`email.verified` is a System event** and can start an Automation. A welcome email started at registration would be
  skipped, since the address is not verified yet. An address brought as history (a Backfill, an import) starts
  nothing.
- **A form that asks for an email sends the confirmation email** while the switch is on, to a known address too, so its answer says
  nothing about the address. It is not published, and the switch is not turned on over a live one, until the Workspace has set
  that email up, on a Sending domain that is verified now: from any other it would be held. That Sending domain is in Live use ([[0099-live-use-is-what-will-still-send-and-upkeep-skips-a-deleted-row]]) while
  such a form is live and the switch is on, so deleting it is refused, naming the form. The switch itself does not need it: a customer who verifies on their own site never sends one.
- **The success step has a "check your inbox" block**, whose text the author writes. It shows only while the switch
  is on, so a published form stays true when the switch changes, and it depends on nothing about the address.
- **A `saas` Instance always asks for the Consent statement** before marketing email is armed. Before, a required Confirmation stood for it; a
  Verified address says nothing about consent.
- **The console says it where it matters**: the setup page of a site and of the API, with the sequence "register,
  verify, tell us"; the Contact's page, with the address and the consent on lines of their own; and the
  review of an email Broadcast, with the number of people left out as unverified and a link to them. The answer of
  a write that creates a Contact with an unverified address says so.

## Considered options

- **Holding back only an explicit `emailVerified: false`.** It leaves the default unsafe, and makes the outcome depend
  on whether the browser's Identify or the server's write came first.
- **Requiring a recorded consent of every Contact.** A site that verified an address and asked nothing would have to
  record a consent nobody gave, and some mail to existing customers is lawful without one.
- **A rule nobody can turn off.** Some Workspaces want forms without a second step.
- **Leaving it to a Custom field and a Segment.** Nothing enforces it.

- **Taking a service's consent as verification.** It joins the two facts again, and some services subscribe a new customer by
  default.
- **Keeping every such address unverified until a click.** Most services record none, so their subscribers would be unreachable
  until the Workspace turned the whole rule off, for its forms and its API too.

## Consequences

- A list moved through the API without `emailVerified` gets no marketing. The import's question and the write's
  answer make that visible.
- A person who changes their address stops getting marketing until the new one is verified. ADR 0274 avoided this; a
  mistyped new address is no longer mailed.
- A site that only identifies in the browser needs an Identity token or a call from its server.
- sphericon cannot check what an Owner vouches for. A bad list still shows in its bounces and complaints (ADR 0026, 0269).
