---
build: [2926]
---

# One provider implementation runs embedded or over gRPC

An installation should work from one image. Operators also need to update a provider independently
when its API changes. Share the Go adapter and generated Protobuf types across both modes. The
extra cost is a wire contract on which both sides must agree, and trusting remote executors with call data.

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
- Any replica can execute a call. Use deadlines, bounded concurrency and isolated queues. A circuit breaker pauses a
  failing Provider or account, and one Provider takes at most a share of the workers
  ([[0351-a-failing-provider-is-paused-and-never-takes-every-worker]]). Classify authentication, permission,
  validation, throttling, quota, temporary, unsupported and ambiguous outcomes with safe provider codes and the wait
  the service asked for ([[0408-a-provider-says-why-it-did-not-answer-and-how-long-to-wait]]). Preserve
  channel-specific refusals. Under ADR 0245 a lost response after possible acceptance is Unconfirmed. Neither
  transport nor worker may replay that send. Test failure after acceptance in both modes.
- Trace through the worker, RPC and provider call with OpenTelemetry. Run the same contract tests
  locally and remotely, including callbacks and error cases. Use reproducible fixtures in CI.
  Real-account sandbox tests are optional and chargeable operations require explicit invocation.

## Compatibility

Release the Go module, generated contracts and image together. **The wire contract keeps no compatibility**, before 1.0
and after it: a change of it replaces what was there, and no two versions are served side by side. The operator upgrades
the app and its remote executors together, and two sides of different contracts refuse each other, so that neither reads
a call wrongly. An adapter alone is updated within one contract. Hide unknown optional Capabilities, warn the operator
and block use if an unknown feature is required for safe operation.

Version stored configuration separately per Provider. The adapter reads older settings and translates them, and it
reads a version a Major before the app writes it. Settings it cannot read stop that one Connection, not the switch and
not the Provider ([[0349-an-adapter-reads-older-settings-and-a-fault-stops-one-connection]]).

## Considered options

- **SMS over HTTP, a sender that posts each message to an endpoint of the operator's**, with reports back through a
  generic Ingest hook adapter. We did this and dropped it: a custom provider implements the same interfaces as the
  shipped ones.
- **Imitating Twilio's API** as the way to add an SMS provider. Its form encoding, its signature over the URL and its
  error codes would be a contract we do not own, imitated in part by everyone.
- **The app speaks the current and the previous version of the contract**, and the executors are upgraded after it. The
  operator runs both sides and can upgrade them together, while every change of the contract would be written, kept
  and tested twice.
- **Checking every Connection before a switch and blocking an incompatible one.** We did this and dropped it: one
  Connection whose settings do not open made the Provider unavailable to every Workspace.
- **SMPP in the core.** It is a session to keep open, not a request per message.
- **Plugins loaded into the process.** A Go build per installation breaks the one image, and a module shares the
  process's memory and secrets.
