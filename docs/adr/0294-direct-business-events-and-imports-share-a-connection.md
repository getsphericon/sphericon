---
status: accepted
build: [2926]
terms: [Data sync, Business event]
---

> **Amended by [[0309-a-callback-sent-only-to-the-accounts-address-reaches-its-integration-through-the-connection]]:**
> a sending callback the Provider sends only to the account's address arrives at the Connection's endpoint,
> which hands it to the Integration it names.

# Direct business events and imports share a Connection

> **Amended by [[0386-a-stores-order-report-is-compared-with-what-is-known-of-the-order]]:** the financial conflict checks no longer meet a
> store's own changes of an order.

> **Amended by [[0350-each-subscription-and-import-stream-keeps-its-own-state-and-runs-in-the-background]]:**
> each subscription and Import stream has a row of its own, an import runs in the background, and its
> runs are recorded.

> **Amended by [[0324-a-stores-order-delivery-is-a-receipt-once-it-is-settled]]:** a store's
> settled order delivery is a receipt that ends after 30 days, a paused Connection keeps what
> arrives, and a member discards a failed delivery or acknowledges a Conflict.

A store can send new purchases while a Workspace imports older orders. A historical purchase should
not launch the same Automation as a live one. Keep Data sync and Business events independently
activatable. Use Shopify as the first full exercise of authorization, import, mapping and callbacks.

## Intake

The app receives public callbacks in both execution modes. Use a logical endpoint per Connection
for business callbacks with extra routes where needed. The address is `/hooks/connections/{key}`: the
key alone names the Connection, or one of its subscriptions, so the address shows no id of the
database, as an Ingest hook's `/hooks/{key}` does not. Keep delivery reports and replies on the
Sending integration's Ingest hook (ADR 0254). Give the adapter the method, original URL, required
headers and raw body to verify and normalize. The adapter can propose a bounded status, headers
and body for challenges and provider-specific responses. The app controls acknowledgment.
Register, update and remove subscriptions through the adapter when supported. Otherwise show
manual instructions and a connection check.

Persist verified business facts and enqueue processing durably before acknowledging success.
Handle verification challenges synchronously. Deduplicate by source and provider event ID when
available. Retain normalized data through retries and allow manual recovery of exhausted failures.
Protect completed effects against replay. Record safe diagnostics and metadata without keeping
raw requests by default.

Keep the separate Event source of ADR 0236 for Segment and RudderStack, including its key,
identity namespace and trust rules. A Workspace can use both routes. The app interprets identity,
consent and Suppression. A purchase alone grants no marketing permission.

## Records and identity

- Start with inbound sync. Import history as Backfill by default. Save checkpoints in the app.
  Reconcile periodically where supported and use notifications for timely changes. Defer
  bidirectional conflict resolution.
- Normalize common records such as Orders across Providers. Import additional data fields by
  default, including newly discovered ones, under the Provider's namespace. Exclude credentials
  and technical secrets. In manual selection mode only selected fields enter the import.
- Amend ADRs 0064 and 0249. Within a Workspace scope an external business ID by its originating
  system and stable account or store. Two stores may each have order 42. Reconnecting one store
  preserves its orders. A purchase arriving directly and via a customer data platform can describe
  the same order. Choose the authoritative feed explicitly and use shared origin when established.
  Never infer equivalence from the order number alone. Preserve financial conflict checks within
  the resulting identity. Event delivery deduplication alone cannot prevent double attribution.

## External workflows

Keep the HTTP step and its bounded response for later steps (ADRs 0039 and 0161). Maintain outgoing
event subscriptions separately. External automation tools integrate via the public API and Webhooks.
Defer general Action and Search contracts until concrete marketing operations warrant them.
