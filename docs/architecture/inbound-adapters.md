# Inbound adapters

How a provider's callbacks (bounces, complaints, deliveries, an SMS reply, a Telegram update) are
read (ADR 0254). The glossary's **Inbound adapter**, **Ingest hook** and **Callback interpretation**
are the words to use.

- **The seam is `internal/domain/sending/inbound`.** It holds the closed set of three facts
  (`DeliveryNotice`, `InboundMessage`, `ReachabilityChange`), their limits and `Normalize*`
  validation, the `Builder` an adapter returns its facts through, the `Settings` types, the
  `Adapter[S]` interface, the `Registry`, the four typed errors (`ErrUnauthentic` 403,
  `ErrUnavailable` 502, `ErrMalformed` 400, `ErrUnreadable` 500) and the verification helpers
  (`verify.go`, `sns.go`). An adapter verifies before it parses and reads no meaning into a fact.
- **Settings are typed, one struct per adapter** (`SESSettings`, `PostmarkSettings`,
  `MailgunSettings`, `TwilioSettings`, `GenericSettings`, `TelegramSettings`), with json tags that
  are the contract's names; `SESSettings` holds the settings of its form (`SESSNSForm` or
  `SESEventPublishingForm`), a sealed type whose switches `gochecksumtype` holds to the full set.
  They are decoded strictly (`Decode`: an unknown field is an error, not dropped) and `Issues` says
  only what the contract's schema cannot (a missing secret once the stored one is carried over, a
  `whsec_` secret the library refuses): there is no descriptor of fields. A secret is one `Secret`
  value, the current secret and the one retiring, named by a closed `SecretName`; a type names its
  secrets once (`mapSecrets`) and `Over`, `Retired`, `Redacted` and `SecretsOf` are written once over
  that. A rotation is `Over` the stored settings: blank keeps, the same value changes nothing, a new
  value retires the stored one. Settings of another adapter, or of another SES form, carry no secret
  over.
- **An adapter is a package beside it**, `inbound/<provider>`, implementing `Adapter[S]` for its own
  settings type (`Reporting(S)`, `Handle(ctx, Input, S)`); `Bind` erases the type for the
  `Registry`, which decodes the stored JSON into the right type. The adapters are tested through
  the Ingest hook (`internal/api/hooks`), and each package's own tests cover what it reads.
  `inbound/builtin` is the one list of them.
- **Verification is the ready-made kind**: the Standard Webhooks library for the generic adapter,
  twilio-go's `RequestValidator` for Twilio (each rotating token is tried), our own verifier for an
  SNS message, and `crypto/hmac` and constant-time comparison for Mailgun's signature, the basic
  auth of Postmark and SES event publishing, and Telegram's secret token.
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
  name it only as it read it, and it cannot be removed. Twilio's is fixed too, but its Auth Token is the caller's
  (`generate` is nil): the write gives it, or an account that sends with its Auth Token signs with that.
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

To add a provider: a constant in `inboundadapter`, a settings struct in
`inbound/settings.go`, an `inbound/<provider>` package implementing `Adapter[S]`, a `Bind` line in
`inbound/builtin`, the providers that take it in `kind.go`, an arm in each of the unions of the
contract (write, read, and the Site's own) with its case in
`internal/api/{site,external}/resources/inbound.go`, and its fields in the console's inbound modal
(`src/pages/workspace/InboundModal.tsx`).
