# Inbound adapters

How a provider's callbacks (bounces, complaints, deliveries, an SMS reply, a Telegram update) are
read (ADR 0254). The glossary's **Inbound adapter**, **Ingest hook** and **Callback interpretation**
are the words to use.

- **The seam is `internal/domain/sending/inbound`, and the facts are the stateless package
  `internal/domain/sending/stateless/inboundfacts`** (ADR 0312). The seam holds the `Settings` types,
  the `Adapter[S]` interface, the `Registry` and the test certificates of the SNS verification
  (`sns.go`). `inboundfacts` holds the closed set of three facts (`DeliveryNotice`, `InboundMessage`,
  `ReachabilityChange`), their limits and `Normalize*` validation, the `Builder` an adapter returns
  its facts through and the four typed errors (`ErrUnauthentic` 403, `ErrUnavailable` 502,
  `ErrMalformed` 400, `ErrUnreadable` 500). An adapter verifies before it parses and reads no meaning
  into a fact; what a Delivery notice means is `internal/domain/sending/stateless/deliverynotice`.
- **Settings are typed, one struct per adapter** (`SESSettings`, `PostmarkSettings`,
  `MailgunSettings`, `TelegramSettings`), with json tags that
  are the contract's names; `SESSettings` holds the settings of its form (`SESSNSForm` or
  `SESEventPublishingForm`), a sealed type whose switches `gochecksumtype` holds to the full set.
  They are decoded strictly (`Decode`: an unknown field is an error, not dropped) and `Issues` says
  only what the contract's schema cannot (a missing secret once the stored one is carried over): there is no descriptor of fields. A secret is one `Secret`
  value, the current secret and the one retiring, named by a closed `SecretName`; a type names its
  secrets once (`mapSecrets`) and `Over`, `Retired`, `Redacted` and `SecretsOf` are written once over
  that. A rotation is `Over` the stored settings: blank keeps, the same value changes nothing, a new
  value retires the stored one. Settings of another adapter, or of another SES form, carry no secret
  over.
- **Sphericon resolves the Workspace and Sending integration** from the secret hook key before
  selecting the executor. Twilio is a built-in adapter like the others (`inbound/twilio`): it
  takes its Auth Tokens from its settings and the Account SID and sender from the Integration's
  configuration (`Input.Account`), and its facts carry the answer Twilio gets back (`Result.Answer`).
  An SMS Integration on a Connection has no adapter: `callbackinterpretation/executor.go` forwards the original URL,
  method, body and selected headers for verification. Browser cookies and unrelated credentials
  stay local. The executor verifies the signature and returns facts. Sphericon validates the facts
  and decides how they affect messages, recipients and Automations.
- **Email and Telegram** use the typed bindings in `inbound/builtin`. They translate the settings
  and results at the executor boundary. The SES binding also supports an injected certificate
  source for SNS verification. Tests exercise the HTTP boundary through `internal/api/hooks`.
- **Amazon SES is one adapter**, `ses`, reading two forms: `sns` (the SNS topic's notifications) and
  `eventPublishing` (the Amazon EventBridge event that carries it, under basic auth). They share what they read of an
  SES event but not their settings. The adapter's name is the provider of what it reads, which the
  Event's `provider` and the metrics carry.
- **An Integration stores** `inbound_adapter` (the `internal/vocabulary/inboundadapter` enum),
  `inbound_form` (its `Form`, set with `ses` alone) and `inbound_settings_encrypted`, the settings'
  JSON, encrypted. A secret is never returned; the read
  names the secrets that are set and the ones retiring.
- **The providers decide which adapters they take** (`adapterRule` in
  `internal/domain/sending/integrations/kind.go`, the one source); a write that names another is
  refused on `inbound.adapter`, and an Integration's read lists the ones its provider lets a caller
  choose among (`inboundAdapters`), which the console's picker is made from. A provider the app points at its hook itself has a **fixed** adapter
  (`adapterRule.fixed`, Telegram's `telegram`): it is set when the Integration is created, with
  settings the app generates (the webhook's secret token, registered with `setWebhook`), a write may
  name it only as it read it, and it cannot be removed. An SMS sender of a Connection names no adapter: the Connection's adapter
  verifies its callbacks.
- **A Test send's origin** is echoed by the provider behind an SMTP relay in its own way (a header
  or a tag), so the outbound path picks it by the Integration's adapter (`testSendAdapter` in
  `internal/domain/sending/outboundmessages/testsend.go`, `BuildMIME`), and the adapter reads it
  back as the notice's `TestSend`. An adapter that echoes an origin adds its case to both; the
  `exhaustive` lint holds every switch over the adapters to the full set.
- **The contract** carries `inbound` as a union discriminated on the adapter's name, on both the
  Site API and the external API (`typespec/common/integrations.tsp`), so the generated clients are
  typed per adapter; SES's arm holds a second union on its `form`, and each arm's `secretsSet` and
  `secretsRetiring` are arrays of an enum of that arm's secrets. It follows the Integration `config` pattern: an update's secret is a
  `KeptSecret` (blank keeps it) and a create's a `NewSecret` (ADR 0234); the Site API has its own
  read arms and write arms that take the read (ADR 0203, 0206); the console edits the generated
  union as it is, converting nothing. The external API's arms are closed (no read-only members).

## Adding callback support

Implement verification and parsing in the provider module and declare the supported events and
required headers in its manifest. Exercise the same signed fixtures through embedded and gRPC
execution. When a new adapter needs typed settings in Sphericon, extend `inboundadapter`,
`inbound/settings.go`, the provider rules in `kind.go`, the Site and external API unions and
their resource mappings. Include the settings in the console's inbound editor.

## Upgrading an extension

SMS over HTTP and the generic Ingest adapter were retired together ([ADR 0293](../adr/0293-one-provider-implementation-runs-embedded-or-over-grpc.md)). Before upgrading, pause Broadcasts and Automations using those routes and let in-flight deliveries finish. Replace an SMS over HTTP route with a Sending integration on a supported Connection. Set it as the Channel default if needed, and update any explicit Broadcast and Automation selections before resuming their sends. The upgrade disables and discards retired SMS routes while preserving references in send history.

SMTP routes remain available. To restore feedback after upgrading, configure your provider-specific Ingest hook and verify that it reports the events you need. Plain SMTP can send without an Ingest hook and has no delivery, bounce or complaint reports in that setup.

Custom providers implement the [published Go interfaces and v1 gRPC contract](https://github.com/getsphericon/integrations). Install the adapter with its Provider manifest and configure its execution mode on the Instance, then create a Connection, activate its Sending integration and register or configure its callback URL in Sphericon. Test a send through the new route and check the provider's declared feedback and reply coverage before resuming production sends.
