# Inbound adapters

How a provider's callbacks (bounces, complaints, deliveries, an SMS reply, a Telegram update) are
read (ADR 0254). The glossary's **Inbound adapter**, **Ingest hook** and **Callback interpretation**
are the words to use.

- **The seam is `internal/domain/sending/inbound`, and the facts are the stateless package
  `internal/domain/sending/stateless/inboundfacts`** (ADR 0312). The seam holds the generic `Settings`
  (below), the `Request` and the test certificates of the SNS verification (`sns.go`). `handler` is
  the one path every callback takes: it passes the request to the Provider's `VerifyCallback`
  through the provider executor and reads the reply into facts by the Channel of the Integration
  (`emailcallback`, `smscallback` and `handler/telegram.go`). `inboundfacts` holds the closed set of
  three facts (`DeliveryNotice`, `InboundMessage`, `ReachabilityChange`), their limits and
  `Normalize*` validation, the `Builder` the readers return the facts through, the `Callback` a hook hands over and the five typed
  errors (`ErrNoHook` 404, `ErrUnauthentic` 403, `ErrUnavailable` 502, `ErrMalformed` 400, `ErrUnreadable` 500). An
  adapter verifies before it parses and reads no meaning into a fact; what a Delivery notice means is
  `internal/domain/sending/stateless/deliverynotice`.
- **The app knows no adapter.** An Inbound adapter is one of the `inbound_adapters` of its
  Provider's manifest (ADR 0319): a name, a signing scheme and a JSON Schema of its fields, in
  which a field marked `writeOnly` is a secret. A new adapter is a manifest entry and a
  `VerifyCallback` in the Provider's module; the app, the contract and the frontend change in
  nothing. The request to `VerifyCallback` names the adapter in its `adapter` setting, carries the
  other fields as settings, and every field, a secret too, as a credential; a retiring secret is
  the credential under its name with `previous` before it, capitalized.
- **Settings are generic**: `Settings{Adapter, Values, Secrets}` holds the adapter's name, the
  values of its fields and its secrets, each one `Secret` (the current value and the one
  retiring). They are checked by the adapter's schema (`integrations` validates a write against
  the manifest), never by a type of ours. A rotation is `Over` the stored settings: blank keeps,
  the same value changes nothing, a new value retires the stored one. Settings of another adapter
  carry no secret over.
- **Sphericon resolves the Workspace and Sending integration** from the secret hook key before
  selecting the executor. An SMS Integration on a Connection has no adapter: the Connection's
  Provider verifies its callbacks. A callback of every Channel, and of a Data source, forwards the
  headers the Provider's manifest declares in `request_headers` and `Content-Type`
  (`inbound.Headers`); no other header leaves the app, and registration in `integrations` refuses a
  manifest that declares a browser's or a proxy's credentials. The Provider's adapter verifies the signature and returns facts. Sphericon
  validates the facts and decides how they affect messages, recipients and Automations. Tests
  exercise the HTTP boundary through `internal/api/hooks`, and the generic path with the made-up
  Provider of `internal/testhelper/fixtureprovider.go`.
- **An Integration stores** `inbound_adapter`, the adapter's name as a plain string, and
  `inbound_settings_encrypted`, the settings' JSON, encrypted. A secret is never returned; the read
  names the secrets that are set and the ones retiring. What the Event's `provider` and the metrics
  carry is the Provider the Integration sends through, not the adapter.
- **The providers decide which adapters they take**: a write that names an adapter the Provider's
  manifest does not list is refused on `inbound.adapter`, and an Integration's read lists the
  adapters its provider lets a caller choose among (`inboundAdapters`, each with its name, signing
  scheme and schema), which the frontend's dialog is drawn from. A provider the app points at its hook itself has a **fixed**
  adapter (`adapterRule.fixed` in `internal/domain/sending/integrations/kind.go`, Telegram's
  `telegram`): it is set when the Integration is created, with settings the app generates (the
  webhook's secret token, registered with `setWebhook`), a write may name it only as it read it, and
  it cannot be removed. An SMS sender of a Connection names no adapter.
- **A Test send's origin** is echoed by the provider behind an SMTP relay in its own way (a header
  or a tag), so the outbound path picks it by the Integration's adapter (`testSendAdapter` in
  `internal/domain/sending/outboundmessages/testsend.go`, `BuildMIME`), and the adapter reads it
  back as the notice's `TestSend`. The names `BuildMIME` switches on are kept in
  `internal/vocabulary/inboundadapter` until a Provider's own echo moves into its adapter.
- **The Site and external API contracts** each declare an `inbound` object in their own
  `transport/integrations.tsp`: `{adapter, values, secrets}` to write, the fields the adapter's
  schema marks `writeOnly` in `secrets` and the rest in `values` (ADR 0307), and `{adapter, values,
  secretsSet, secretsRetiring}` to read, the secrets left out. An update's blank secret keeps the stored one and a new value rotates it (ADR 0234); the Site
  API's write takes the read (ADR 0203, 0206). The frontend draws the adapter's fields from its
  schema (ADR 0307) in a dialog its pencil opens, converting nothing.

## Adding callback support

Implement verification and parsing in the provider module and declare the supported events and
required headers in its manifest. Exercise the same signed fixtures through embedded and gRPC
execution. A new adapter needs nothing in Sphericon: the manifest's schema checks its settings and draws its form.

## Upgrading an extension

SMS over HTTP and the generic Ingest adapter were retired together ([ADR 0293](../adr/0293-one-provider-implementation-runs-embedded-or-over-grpc.md)). Before upgrading, pause Broadcasts and Automations using those routes and let in-flight deliveries finish. Replace an SMS over HTTP route with a Sending integration on a supported Connection. Set it as the Channel default if needed, and update any explicit Broadcast and Automation selections before resuming their sends. The upgrade disables and discards retired SMS routes while preserving references in send history.

SMTP routes remain available. To restore feedback after upgrading, configure your provider-specific Ingest hook and verify that it reports the events you need. Plain SMTP can send without an Ingest hook and has no delivery, bounce or complaint reports in that setup.

Custom providers implement the [published Go interfaces and v1 gRPC contract](https://github.com/getsphericon/integrations). Install the adapter with its Provider manifest and configure its execution mode on the Instance, then create a Connection, activate its Sending integration and register or configure its callback URL in Sphericon. Test a send through the new route and check the provider's declared feedback and reply coverage before resuming production sends.
