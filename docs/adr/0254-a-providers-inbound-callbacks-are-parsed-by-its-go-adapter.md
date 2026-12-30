---
build: [2687, 2688, 2689, 2690, 2691, 2692, 2694, 2695]
---

# A provider's inbound callbacks are parsed by its Go adapter

## Context

A provider calls back with what became of a message (delivered, bounced, complained), with a message a person sent, and
with its own word that someone is out of reach. Suppression, consent, Bindings and Automations all rest on these
callbacks, so a forged one does harm: whoever can post a bounce can suppress any address for good.

## Decision

- **Each provider's adapter, in Go, parses and verifies its own callbacks**, next to its outbound
  side, in the `integrations` module (ADR 0293). The Provider's manifest names the Inbound adapters it accepts, with
  their signing scheme and secret schema (ADR 0319). A Workspace never supplies one. A provider the app does not ship
  implements the same interface or serves it over gRPC (ADR 0293).
- **The adapter parses; the core interprets.** What a message means on its Channel is the same for
  every provider and lives in the core: in each adapter it would be repeated, and two providers could
  disagree. The adapter emits the closed set of three facts, each
  carrying the provider's event id; the set grows only by a decision like this one:
  - a **Delivery notice**: a Destination, its Channel (email when it names none), its kind, the
    provider's own status and error code, and the provider's message id when it returns one;
  - an **Inbound message**: Channel, the Destination it came from, its text, the payload of a pressed
    button, the provider's message id; on email also the address it was sent to, its threading and
    auto-reply headers, the provider's verdicts and the raw message to forward (ADR 0131);
  - a **Reachability change**: the person blocked or unblocked the bot, or the account is gone.
- **The Integration owns its inbound side.** It has its own ingest key, `POST /hooks/{key}` (its
  Ingest hook), and holds the provider's secret or parameters (for SES the topic), encrypted with its
  credentials. One URL is one Integration, one adapter and one secret, so a forged source never
  matches: an SNS signature alone proves that a message came from AWS, not from this account's topic. A notice or message of another Channel than the Integration's is dropped.
- **Verify before parsing, write before answering.** A scheme that signs over a header (HMAC header,
  Standard Webhooks, token) is checked on the raw bytes; one that carries its signature in the body
  (Mailgun's fields, SNS) parses it under the body limit, verifies, and only then reads the rest. The
  request carries the full URL it was posted to, which Twilio's signature covers; a form-encoded
  body is read as well as JSON. An unknown event answers 2xx, a bad signature 4xx, a failure on our
  side 5xx so the provider retries; the fact is stored before the 2xx, a large callback's in several
  transactions (ADR 0389). A signature that leaves the body
  out is good for the first body it came with. The adapter names the one-time value that was signed and
  stores nothing; the app remembers the value, whoever the provider is: the same body again
  is a retry, and another is a bad signature, held by the receipts of ADR 0114. Redeliveries dedupe on the
  provider's event id plus the Destination. Limits on body size and event count hold, and Go
  validates every fact (a closed type, a parsed address, bounded strings). One request yields at
  most 5,000 facts, and its body is at most 1 MiB. A callback the adapter answers `UNSUPPORTED` is
  acknowledged with a 200 and records nothing: a retry would get the same answer.
- **The adapter judges the request's method.** The hook passes on any method, since a Provider may check the
  address with a GET before it saves the webhook. The adapter answers such a check with a challenge, whose
  small text or JSON body the hook serves and which records nothing.
- **SES is one adapter, `ses`, with a form chosen on the Integration** (`sns` or `eventPublishing`; the contract's `inbound` is a union on the adapter and, for SES, a nested one on the form, each arm declaring only its own settings). SNS notifications: the signature and the one
  configured topic, as now. Or the Amazon EventBridge event that carries the SES event as its `detail`,
  posted over HTTP (by an EventBridge API destination, or the operator's forwarder), verified by HTTP basic auth with a secret the
  Integration holds. Both forms map Bounce, Complaint, Delivery, DeliveryDelay, Reject and Rendering
  Failure to the same notices; Send, Open, Click and Subscription are acknowledged and ignored. The
  event id is the SNS `MessageId` or the EventBridge event's `id`: the SES event itself carries none
  ([AWS's example](https://docs.aws.amazon.com/ses/latest/dg/monitoring-eventbridge.html)), so a body that is
  the SES event alone is refused.
- **Out of scope**: a bare MTA with no provider (VERP return paths, a mailbox parsing DSNs). It is a
  subsystem of its own, and production mail goes through a provider. Correlating a failure with a message is by the provider's message id already stored.

### What the core makes of the facts

- **System events.** From a known Contact an Inbound message is recorded as `<channel>.received`, its
  text cut at 1 KiB; a Binding made or removed is `<channel>.bound` / `<channel>.unbound`.
- **A STOP keyword in any supported language opts out**, decided in the core, since some SMS
  providers do not recognise one. So does a reply the Provider says it took as an opt-out
  (`opted_out`), whatever its text: a Provider knows keywords of its own. `/start <token>` binds a chat.
- **An unknown sender creates nothing**: a message from a Destination no Contact has, a bare `/start`,
  a WhatsApp message with only a business-scoped id: no Contact, no Event, no Binding, no answer. The
  one exception is an opt-out, kept by Destination because an Unsubscribe outlives any Contact. A bare
  `/start` from a Destination with a Channel-wide opt-out lifts it (ADR 0077, #962); a `/start
  <token>` binds and lifts it likewise.
- **Start tokens.** A single-use opaque token (at most 64 characters of `[A-Za-z0-9_-]`, Telegram's limit) for
  `t.me/<bot>?start=<token>`, from a merge tag in a message of any Channel, from the tracker for the
  current Visitor, or through the API; it lapses after 30 days, since a link waits in an inbox for weeks, and a daily
  job deletes the lapsed and the used. The chat binds to whoever the token was issued to, a Contact or a Visitor. A Visitor's
  Binding reaches a Contact only through a proven Identify (ADR 0171). A Start token also rides in a
  prefilled `START <token>` on SMS and WhatsApp and makes its sender known (ADR 0088).
- **sphericon connects the bot.** Saving a Telegram Integration calls `setWebhook` with the
  Integration's hook URL and a secret token, replacing any webhook the bot had, which the UI says
  first.
- **A pressed button is an Inbound message with a payload.** sphericon answers a Telegram callback at
  once; what the button does belongs to the consent and click-tracking decisions.
- Inbound text of known Contacts is stored in Events, bounded, and erased with them.

## Considered options

- **A Preset: a YAML file with a verification scheme and a gojq program that turns the payload into facts**, so that a
  Self-hoster adds a provider with no fork. We did this and dropped it: nobody wrote one, Telegram and Twilio needed Go
  code anyway, and it cost a language of our own with its schema, sandbox, limits and test command. A Preset had one
  scheme and no modules, so a second form of the same provider's callback meant a copy of the whole program.
- **Go for the built-in providers, YAML for custom ones.** It keeps the whole cost of that language for a capability
  nobody uses.
- **`generic`, an adapter that reads facts already in the app's shape** from a small service the operator writes. We did
  this and dropped it: a custom provider now serves the published interface, sending included (ADR 0293).

## Consequences

- A new provider is a Go adapter with its tests, and no change in this repository (ADR 0319).
