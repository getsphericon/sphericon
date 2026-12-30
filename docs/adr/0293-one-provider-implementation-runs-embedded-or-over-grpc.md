---
build: [2926]
---

# One provider implementation runs embedded or over gRPC

> **Amended by [[0349-an-adapter-reads-older-settings-and-a-fault-stops-one-connection]]:** incompatible
> settings stop one Connection and not the switch, and an adapter reads a settings version a Major
> before the app writes it.

> **Amended by [[0351-a-failing-provider-is-paused-and-never-takes-every-worker]]:** a circuit breaker
> pauses a failing Provider or account, and one Provider takes at most a share of the workers.

> **Amended by [[0408-a-provider-says-why-it-did-not-answer-and-how-long-to-wait]]:** an answer
> without a result names the reason, the wait the service asked for and its error code.

An installation should work from one image. Operators also need to update a provider independently
when its API changes. Share the Go adapter and generated Protobuf types across both modes. The
extra cost is maintaining a compatible wire contract and trusting remote executors with call data.

## Boundary

The app imports a standalone Go module with a package per Provider. The module owns typed Go
interfaces per Capability and imports no app internals. Adapters authenticate, validate settings,
query limits, translate requests and errors, manage webhook subscriptions and normalize callbacks.
The app owns state, consent, rendering, MIME, tracking, DKIM, queues, retries, deduplication and
the consequences of facts. Keep the Test inbox local (ADR 0058). System mail always calls embedded
SMTP or SES independently of Workspace Connections.

Move external delivery adapters to the module. Start with email, SMS and Telegram. Additional Channels
in ADR 0074 remain future work. Declare features such as raw MIME, expiry, replies and complaint
reports per Capability. A Provider can combine SMTP delivery with its own inbound parser, as for
Postmark and Mailgun. Plain SMTP may have no feedback. Expose missing coverage explicitly.

SMS over HTTP and the generic Ingest hook adapter are retired together (see Considered options). A custom provider implements the published interfaces or serves the
versioned RPCs. Keep provider-specific Ingest hooks, the external API, outgoing Webhooks and the HTTP
step. Preserve the semantics of SMS replies, delivery correlation and unknown outcomes.

## Execution

- Ship all public adapters embedded. Operators can also configure several authenticated remote
  services over encrypted connections. The operator chooses one executor per Provider for all
  its Capabilities. A Connection records Provider ID and configuration version. Changing executor
  requires explicit configuration and compatibility checks. Never fail over automatically.
- Fetch remote manifests over gRPC at startup, periodically and on request. Cache the last good
  catalog for startup and inspection during outages. Honor operator restrictions, surface affected
  Connections before withdrawal and require opt-in for experimental adapters. Distinguish stable,
  beta, experimental and deprecated adapters. Warn before removal where possible, prevent new
  use during retirement and preserve history if a service disappears.
- Any replica can execute a call. Use deadlines, bounded concurrency and isolated queues. Classify
  authentication, permission, validation, throttling, quota, temporary, unsupported and ambiguous
  outcomes with safe provider codes. Preserve channel-specific refusals. Under ADR 0245 a lost
  response after possible acceptance is Unconfirmed. Neither transport nor worker may replay that
  send. Test failure after acceptance in both modes.
- Trace through the worker, RPC and provider call with OpenTelemetry. Run the same contract tests
  locally and remotely, including callbacks and error cases. Use reproducible fixtures in CI.
  Real-account sandbox tests are optional and chargeable operations require explicit invocation.

## Compatibility

Release the Go module, generated contracts and image together. Version the RPC package independently
starting at v1. Check Protobuf with Buf lint and breaking checks against the published contract.
Test behavior across compatible releases. Run old and new major RPC versions together during a
breaking transition. Hide unknown optional Capabilities, warn the operator and block use if an
unknown feature is required for safe operation.

Version stored configuration separately per Provider. The adapter translates old settings.
The app validates and saves the result or requests new authorization. Check all affected versions
before a switch or rollback. Block incompatible choices. Reverse migrations are optional.

## Considered options

- **SMS over HTTP, a sender that posts each message to an endpoint of the operator's**, with reports back through a
  generic Ingest hook adapter. We did this and dropped it: a custom provider implements the same interfaces as the
  shipped ones.
- **Imitating Twilio's API** as the way to add an SMS provider. Its form encoding, its signature over the URL and its
  error codes would be a contract we do not own, imitated in part by everyone.
- **SMPP in the core.** It is a session to keep open, not a request per message.
- **Plugins loaded into the process.** A Go build per installation breaks the one image, and a module shares the
  process's memory and secrets.
