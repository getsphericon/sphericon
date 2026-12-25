---
status: accepted
build: [2687, 2688, 2689, 2690, 2691, 2692, 2694, 2695]
---

# A provider's inbound callbacks are parsed by its Go adapter

> **Amended by [[0289-an-sms-provider-the-app-does-not-ship-is-reached-over-http]]:**
> `generic` also takes Inbound messages, and declares whether they come.

> Supersedes [[0037-inbound-provider-callbacks-are-presets-on-an-integration]] and
> [[0076-presets-parse-inbound-and-the-core-reads-what-it-means]]: the YAML Preset, its gojq
> transform, `SPHERICON_PRESETS_DIR` and `sphericon preset test` go. What those two decided and
> still holds is restated below; the project is greenfield, so no Preset file, no loader and no
> compatibility layer is kept.

> **Amended by [[0319-the-app-has-no-code-for-a-particular-provider]]:** the adapters live in the `integrations` module (ADR 0293), as methods of
> the Provider's adapter, and the manifest names the Inbound adapters a Provider accepts with
> their signing scheme and secret schema. The adapter parses and the core interprets, as below.

> **Amended by [[0389-a-large-callback-is-recorded-in-several-transactions]]:** a callback of more than 500
> facts is stored in several transactions, all before the 2xx.

> **Amended:** SES's event-publishing form reads the whole EventBridge event, not the SES event alone. This
> record first took the event's id from an `eventId` of the SES event, a field that SES does not send.

## Context

ADR 0037 made a provider a Preset (YAML with a `verify` block and a gojq `transform`) so a Self-hoster
could add a provider with no fork. Nobody writes a custom Preset. The Telegram and Twilio Presets are
fixed to their Go adapters anyway: they need `setWebhook`, the full request URL, a form-encoded body
and a Binding. What the Preset machinery costs is a custom DSL with no code reuse: a schema, a gojq
sandbox with its limits, `sphericon preset test` and sample cases. A Preset has one fixed `verify`
kind and no modules, so accepting SES events without the SNS envelope would need a copy of the whole
SES transform.

## Decision

- **Each provider's adapter, in Go, parses and verifies its own callbacks**, next to its outbound
  side. The built-in providers are Amazon SES, `postmark`, `mailgun`, `telegram`, `twilio` and `generic`.
  A Workspace never supplies one.
- **The extension point for an unsupported provider is `generic`**: it reads Delivery notices already
  in the app's shape, signed with Standard Webhooks, fed by a small forwarder the operator writes.
- **The adapter parses; the core interprets.** What a message means on its Channel is the same for
  every provider and lives in the core. The adapter emits the closed set of three facts, each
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
  matches. A notice or message of another Channel than the Integration's is dropped.
- **Verify before parsing, write before answering.** A scheme that signs over a header (HMAC header,
  Standard Webhooks, token) is checked on the raw bytes; one that carries its signature in the body
  (Mailgun's fields, SNS) parses it under the body limit, verifies, and only then reads the rest. The
  request carries the full URL it was posted to, which Twilio's signature covers; a form-encoded
  body is read as well as JSON. An unknown event answers 2xx, a bad signature 4xx, a failure on our
  side 5xx so the provider retries; the fact is stored before the 2xx. A signature that leaves the body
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
- **Out of scope**, as in ADR 0037: a bare MTA with no provider (VERP return paths, a mailbox parsing
  DSNs). Correlating a failure with a message is by the provider's message id already stored.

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
- **Start tokens.** A single-use opaque token (at most 64 characters of `[A-Za-z0-9_-]`) for
  `t.me/<bot>?start=<token>`, from a merge tag in a message of any Channel, from the tracker for the
  current Visitor, or through the API; it lapses after 30 days and a daily job deletes the lapsed and
  the used. The chat binds to whoever the token was issued to, a Contact or a Visitor. A Visitor's
  Binding reaches a Contact only through a proven Identify (ADR 0171). A Start token also rides in a
  prefilled `START <token>` on SMS and WhatsApp and makes its sender known (ADR 0088).
- **sphericon connects the bot.** Saving a Telegram Integration calls `setWebhook` with the
  Integration's hook URL and a secret token, replacing any webhook the bot had, which the UI says
  first.
- **A pressed button is an Inbound message with a payload.** sphericon answers a Telegram callback at
  once; what the button does belongs to the consent and click-tracking decisions.
- Inbound text of known Contacts is stored in Events, bounded, and erased with them.

## Considered options

- **Keep Presets and copy the SES transform for the second form.** Every provider that takes two
  shapes would copy a whole transform.
- **Go for the built-in providers, YAML for custom ones.** Keeps the whole DSL cost (schema, sandbox,
  test command, samples) for a capability nobody uses; `generic` plus a forwarder already serves it.

## Consequences

- A new provider is a Go adapter in the repository, with its tests; there is no published format
  that depends on a `version` (ADR 0033).
- The glossary's **Preset** becomes **Inbound adapter**.
