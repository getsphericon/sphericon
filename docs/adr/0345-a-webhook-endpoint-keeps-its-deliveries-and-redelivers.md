---
status: accepted
build: [3516]
---

# A Webhook endpoint keeps its deliveries and redelivers them

> Amends [[0039-outbound-calls-to-third-party-hooks]] ("There is no delivery table and no replay", the
> secret that stops at once, and the two live signatures it left out of scope) and
> [[0222-the-external-api-follows-http-standards-then-stripes-practice]] (the OpenAPI `webhooks`
> object that waited for TypeSpec).

> **Amended by [[0418-a-webhook-delivery-that-waits-is-kept-until-its-turn]]:** a delivery that waits
> for a disabled endpoint is sent once the endpoint is enabled, within 72 hours, and a Redelivery waits for
> the end of a pause of the receiver.

> **Amended by [[0420-a-webhook-endpoint-leaves-out-the-changes-of-the-api-tokens-it-names]]:** no delivery is
> kept for an endpoint that names the API token the change was made with.

> **Amended by [[0421-a-webhook-delivery-says-what-made-the-change]]:** the body says what made the change, by an
> open enum too, and a Redelivery sends what the first delivery said.

A Webhook endpoint retries a delivery for 72 hours and disables itself on a `410` or after persistent
failure (ADR 0039). What it cannot do is let its owner see what happened and fix it. Every request is
recorded as a Webhook attempt, but only the console reads the latest hundred, and they are kept
forever. The body of a delivery lives only in the queued job, so an event the receiver lost, or that
went out while it was broken, cannot be sent again. Changing the signing secret stops the old one at
once, so a receiver that verifies signatures breaks until it is redeployed. Standard Webhooks, whose
signature the endpoint already uses, asks a sender for all three: a log of attempts with their
reasons, a manual resend, and a rotation that signs with both secrets for a while.

The body cannot be built again later. Several event types have no Event row to build it from (Audit
entries, Suppression changes, Needs attention), `contact.erased` carries a field its Event row never
holds, and an Erasure anonymizes the rows of the rest.

## Decisions

- **A Webhook delivery is kept.** Each event sent to an endpoint is stored with the signed body, its
  `webhook-id` and the Contact it concerns, for 30 days. An Erasure deletes the Contact's deliveries
  with the rest of its data (ADR 0021). It is a diagnostic record, not a fact, so its age limit does not
  conflict with ADR 0215.
- **Webhook attempts are kept 30 days and readable through `/api`**:
  `GET /webhooks/{webhookId}/attempts`, newest first, paged by number (ADR 0342), filtered by outcome
  (`delivered`, `failed`), and `GET /webhook-attempts/{webhookAttemptId}`, with the request's event
  type, the answer's status and the kind of failure.
- **A Redelivery sends a kept delivery again**: `POST /webhooks/{webhookId}/redeliveries` with the
  delivery's id answers `202`. It sends the stored body with the same `webhook-id`, so a receiver that
  already has it drops it, signed again at the time of sending. Any delivery younger than 30 days can be
  redelivered, delivered or given up. It is one attempt: it follows no retry schedule, and its failure
  does not count toward disabling the endpoint. A disabled endpoint refuses it (`409`,
  `webhook_endpoint_disabled`); a delivery no longer kept, aged out or erased, is `404`.
- **Redelivering a range waits.** Events an endpoint missed while disabled have no delivery to resend;
  resending them means building deliveries from the Event log, a decision of its own.
- **The signing secret changes by Key rotation**: `POST /webhooks/{webhookId}/secret-rotations`. The new
  secret signs at once, and the previous one signs beside it for 24 hours, the two signatures in one
  `webhook-signature` header. The rotation is recorded (when it started, until when the previous
  secret signs), a rotation during an overlap is refused (`409`), and the answer shows the new secret
  once, on `/api` too. It is hidden from MCP, like the other credentials.
- **Failures reach a receiver as Needs attention.** A lost domain verification, a stopped or refusing
  Connection, a disabled endpoint and the other operational failures stay `needs_attention.opened` and
  `.resolved` with a kind, subscribed to explicitly. The kind is an open enum in the contract, so a new
  one is not a breaking change. It is declared as a plain `string` field that carries the extension
  `x-open-enum` naming the enum (`AttentionWebhookKind`) that lists the kinds known today, and not as
  an `anyOf` of the string and the enum: the generators of the SDKs (ogen, Kiota) cannot take that
  union. A receiver accepts a kind it does not know and ignores it; the enum documents the known ones
  and is the one place a new kind is added.
- **The OpenAPI document has its `webhooks`.** `mise run generate` adds one entry per event type of the
  `WebhookEvent` union, since the TypeSpec emitter writes none.

## Considered options

- **Build the body again from the Event row.** No stored body, but no Redelivery for the types without
  a row, an anonymized body after an Erasure, and a reverse decoder from row to event to keep.
- **A Redelivery that follows the retry schedule.** It would keep failing for 72 hours against a
  receiver the person is still fixing, and its failures would disable the endpoint again.
- **A dedicated event type per failure** (sending paused, domain verification lost). Needs attention
  already carries them, with an open and a resolved state a receiver can act on.
- **A longer overlap for the previous secret.** A day covers a redeploy; a longer one leaves a leaked
  secret valid for longer.

## Consequences

A table of deliveries with its own pruning, and the pruning of Webhook attempts, which today grow
without limit; both keep one retention of 30 days. A Redelivery job retries an error of ours that
stopped it before an attempt was made, while a receiver's failure is the attempt and is not retried.
Erasure deletes deliveries. The delivery job reads its body from the delivery, not from its arguments. The `regenerate-secret` operation goes on `/api` and `/site`; the console's endpoint page
reads attempts from the same operation and offers Redelivery.
