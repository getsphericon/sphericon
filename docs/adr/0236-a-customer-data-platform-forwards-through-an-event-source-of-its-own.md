---
status: accepted
build: [2481, 2474, 2475, 2476, 2477, 2478, 2479, 2480]
---

# A customer data platform forwards through an Event source of its own

> Amends [[0044-history-arrives-as-a-backfill-and-a-live-event-never-claims-to-be-old]]: an Event an
> Event source receives after the live window is recorded as a Backfill, not refused. Amends the
> glossary's **Key**: a Key may travel in a header, and stays a Key.
>
> **Amended by [[0258-a-server-only-event-sources-identify-declares-custom-fields-by-use]]:** an
> Identify through a server-only Event source declares the Custom fields it names, and an
> Identify's traits are its `traits`, else its `context.traits`.

A Workspace that already collects its Events in a customer data platform (Segment, RudderStack)
could reach sphericon only through the platform's generic webhook and a transformation the customer
writes to reshape each message into the external API's body. Both platforms send one message format,
the Segment spec: `track`, `identify`, `page`, `screen`, `group` and `alias`, with `userId`,
`anonymousId`, `messageId`, `traits` and `properties`. sphericon already speaks its dialect: order
Events are the E-Commerce spec unchanged (ADR 0064) and core attributes carry the reserved trait
names (ADR 0072). What the customer had to write is the same translation for every Workspace.

## Decision

- **An Event source is a door of its own, not an Integration.** An Integration is an outbound
  connection for one Channel, and its Ingest hook never creates a Contact; a platform's messages
  create Contacts and Events. An Event source turns a message into the operations the external API
  already performs, recording an Event and identifying a Contact, and the external API does not
  change.
- **One fixed path per platform, written in Go.** `POST /sources/segment` and
  `POST /sources/rudderstack` first; another platform is added when it is asked for. Each platform's
  flow is code with its own tests on recorded payloads, and the two share one parser of the Segment
  spec. A Workspace has at most one Event source per platform. The Event source is made on the
  platform's first connect and is never archived or discarded (ADR 0100's archive and discard do not
  apply: the row is the namespace of its Visitors and of its client event ids, so it is kept for them
  and goes only with its Workspace). What is managed is its Key: removing an Event source (the
  console's "Disconnect") revokes the Key, and the Event source, its Visitors and its server-only
  declaration stay; issuing a Key again opens the same Event source.
- **The Event source's Key travels in a bearer header.** `Authorization: Bearer <key>`: the Key
  names the Event source and with it the Workspace. Both platforms' webhooks send static headers.
  It is kept as a prefix and a hash, shown once, issued, regenerated and revoked by an Owner or
  Admin, since it writes identity. An Event source without a Key opens no door: its intake answers 401. It is a Key, not an API token: one job, no scopes.
- **An Identify is a claim unless the Event source is declared server-only.** A platform forwards
  calls made in browsers, and its browser write key is public, so a forwarded `identify` can be
  forged as easily as one through the collect key (ADR 0171). By default it is a claim. An Owner or
  Admin may declare that the Event source receives only server-side sources (both platforms connect
  a destination to the sources one picks); its Identify is then proven. The declaration is in the
  Audit log.
- **An `anonymousId` is a Visitor of its Event source.** A message that carries only an
  `anonymousId` records its Event on the Visitor keyed by the Event source and that id, apart from
  the tracker's Visitors. An Event and a Tracking attempt of it record that namespace as a column
  beside the visitor id (`event_source_id`, null for the tracker's), so stitching, erasure and the
  Data export match a Visitor by both and never mix an `anonymousId` with a tracker id of the same
  text. Every public surface that shows a visitor id shows the namespace beside it, as `tracker`,
  `segment` or `rudderstack`: the Data export, the Events and Erasures export streams, the customer
  Event and `contact.erased` webhooks (an erased Visitor is `{visitorId, namespace}`), and an
  Erasure by visitor id takes an optional `visitorNamespace` (the tracker's by default), resolved to
  the Workspace's Event source of that platform, none naming no Visitor, so nothing is erased. An `identify` that
  carries both ids binds it and stitches its Events, by the claim or the proven rule. Tracker consent does not apply: the platform filters by consent
  before it forwards, and sphericon has no browser signal to check it against.
- **A `userId` that matches no Contact creates one, as a claim.** Its Subject ID is the `userId`, its
  email `context.traits.email` when Contact intake accepts it (ADR 0117), its Contact source
  `event_source`. A platform does not deliver `identify` before `track` once it retries, so "load
  the Contacts first" (ADR 0044) cannot hold here.
- **Calls map to what exists.** `track` is an Event whose action is the event name as sent, order
  Events checked as ADR 0064 says; `page` is `page.view`, as the tracker records it, and `screen`
  is `screen.view`; `identify` is an Identify. `group` and `alias` are answered 2xx and ignored:
  there is no account in the model, and a Merge is a deliberate act, never a forwarded alias.
  `messageId` is the `clientEventId`. The time is `timestamp`, which the platform corrects for a
  device's clock, and `originalTimestamp` only when `timestamp` is absent.
- **An Event older than the live window is a Backfill.** Segments see it; nothing triggers on it.
  The external API refuses it so that a client that forgot the flag sees an error; a platform cannot
  set the flag, and drops a 4xx for good, so a refusal would lose a replayed or long-queued Event.
- **The answers follow the platforms' retries.** 2xx when the message is stored or deliberately
  ignored, 401 for a Key that does not match, 400 with its reason for a message that will never be
  valid, 429 over the rate limit, 5xx only for a failure on our side. Both platforms retry a 5xx
  (RudderStack a 429 and a 408 too) and drop any other 4xx, so a 4xx is never given to a message
  sphericon could take later. Live Events shows each refusal.

## Considered options

- **One URL for every platform that speaks the Segment spec.** The format is shared, the flow is
  not: how a platform authenticates, batches, retries and names its time differs, and one handler
  would branch on the sender everywhere.
- **A declarative format on the Preset engine** (a `verify` block and a gojq `transform`, files a
  Self-hoster can add). A Preset maps a provider's callback to three closed facts; a platform's flow
  creates Contacts, binds Visitors and decides claims, and the platforms are few. Whether provider
  Presets stay declarative is a separate decision.
- **The Key in the path, like an Ingest hook.** An Ingest hook carries its Key there because the
  providers that call it set no header. A secret in a URL lands in access logs and in the platform's
  settings screen (RFC 6750, section 2.3), and both platforms can send a header.
- **Segment's own signature** (`X-Signature`, HMAC-SHA1 of the body with a shared secret). It names
  no Workspace, so it needs a second value, and Segment signs only the first message of a batch.
- **An API token with a scope.** It is the credential of the whole `/api` surface; a platform needs
  one door.
- **Every Identify proven, trusting the platform.** It reopens through a platform the forgery ADR
  0171 closed for the tracker.
- **Drop messages without a `userId`.** It loses what a visitor did before signing up, which is why a
  platform is connected at all.
- **Refuse a message whose `userId` is unknown, behind a setting.** The Event is lost; a claim already
  creates a Contact without overwriting anyone.

## Consequences

- The glossary's **Visitor** may come from an Event source, **Contact source** gains `event_source`,
  and **Backfill** includes a late forwarded Event.
- A platform's catalog destination for sphericon, if one is ever built, needs no translation: it
  sends the message to the Event source with the instance's URL and the Key.
