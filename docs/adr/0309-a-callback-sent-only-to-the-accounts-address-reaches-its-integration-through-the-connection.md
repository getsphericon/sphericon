---
status: accepted
build: [3192]
---

# A callback sent only to the account's address reaches its Integration through the Connection

> Amends [[0294-direct-business-events-and-imports-share-a-connection]] (a logical endpoint per
> Connection for business callbacks; delivery reports and replies on the Sending integration's Ingest
> hook) and builds on [[0308-callback-setup-reads-before-it-writes-and-never-takes-a-sender-another-route-holds]].

## Context

ADR 0294 splits a Provider's callbacks between the Connection's endpoint (business callbacks) and the
Sending integration's Ingest hook (delivery reports and replies). It assumes every sending callback can
be pointed at one Integration.

WhatsApp breaks that assumption. A Connection is one Meta app, and an Integration is one business phone
number of it. Meta posts every webhook to the app's single callback URL. A number can take an alternate
URL only for the `messages` field, which carries statuses, inbound messages and system messages.
`user_preferences` (the marketing stop and resume), template and account webhooks always go to the app's
URL ([Meta: webhook overrides](https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/override)).
The marketing stop is a consent signal the Channel cannot do without: a resume arrives only as that
webhook.

## Decision

- **A sending callback the Provider sends only to the account's address arrives at the Connection's
  endpoint**, which hands it to the Integration it names (on WhatsApp, by the business phone number in
  the payload). That Integration's Inbound adapter interprets it as if its own Ingest hook had received
  it. This holds for every Provider, not for Meta alone.
- **Whatever the Provider can address to one sender still goes to that Integration's Ingest hook**, as
  ADR 0294 says. On WhatsApp, the `messages` field is pointed at the number's Ingest hook.
- **Both addresses follow Callback setup** (ADR 0308): the adapter registers them where the Provider's
  API allows, reads before it writes, and never replaces an address something else holds. The app's
  own callback URL may serve the customer's other systems, so a foreign one stays and the setup becomes
  `manual`.
- **The Ingest hook stays one Integration's.** The Connection's endpoint routes; it does not interpret.

## Considered options

- **An Ingest hook per Connection for WhatsApp alone.** It would make one Channel an exception to the
  glossary's Ingest hook.
- **Every Provider's callbacks through the Connection's endpoint.** One rule, but it rebuilds the SMS
  and Telegram routes for the needs of one Provider.
- **One WhatsApp Integration per Meta app.** The app's URL would be the Ingest hook, at the price of a
  Meta app per business number, against ADR 0292.

## Consequences

A Connection's endpoint learns to forward to an Integration, and the adapter names the Integration a
callback belongs to. A callback naming no Integration of the Connection is acknowledged and dropped.
