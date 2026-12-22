---
status: accepted
build: [3430, 3431, 3432, 3433, 3434, 3435, 3436, 3437, 3438, 3439, 3440, 3441, 3442, 3443, 3444]
---

# One catalog for all external Providers

> **Amended by [[0349-an-adapter-reads-older-settings-and-a-fault-stops-one-connection]]:** from 1.0 the
> app speaks the current and the previous protocol version, so executors are upgraded after it.

Amends [[0293-one-provider-implementation-runs-embedded-or-over-grpc]] and
[[0319-the-app-has-no-code-for-a-particular-provider]].

Two lists of constructors let the embedded catalog drift from the remote one. An adapter can
also require an app release when a DNS check, a setup form or the System sender knows its
settings. Adding a Provider for existing Capabilities must take only deployment configuration
for remote execution or a module update and rebuild for embedded execution.

## Ownership

- The integrations module registers external adapters explicitly in one catalog shared by the
  app and executor server. Operator policy controls availability. Each adapter package owns
  its manifest, assets, settings, endpoint defaults, authorization and token refresh, protocol
  handling and fixtures. No production app package imports a concrete external adapter.
  Enforce this across all Categories in CI, including startup, config, TypeSpec and the console.
- Keep the Test inbox local. Capturing a message belongs to a Workspace and uses its storage
  and retention rules. It uses the Built-in provider flag and the common send path.
- The System sender keeps separate operator credentials and needs no Workspace. Any suitable
  email Provider can serve it. Execution defaults to embedded. An operator choosing remote
  execution accepts that an executor outage can interrupt password resets and invitations.
- The catalog supplies names, icons, instructions, links and the JSON Schema used for both
  forms and validation. Cache icons and keep Provider text in English. Render declarative
  data without executable content or arbitrary HTML. A field can request options through
  ListOptions with dependencies, search and pagination. A Connection check reports which
  declared Capabilities the account can use.

## Operations

Keep typed operations per Capability and sends per Channel. Telegram chat messages and
WhatsApp templates have different content and addressing. Share account identification,
Connection checks, hook setup, inspection and release, callback verification and normalization
where the semantics agree. An adapter returns facts, typed failures and safe diagnostic codes.
The app owns credential storage, consent, limits, queues, retries and the consequences of facts.

For MAIL FROM the adapter supplies normalized status, fallback behavior, MX target and suggested
priority, SPF include and recommended TXT. The app validates the owner under the Sending domain,
performs lookups and stores the expected values with the results. Match the MX target regardless
of priority. Check for a positive direct include before any all mechanism in a single valid SPF
policy. A lookup timeout leaves the result unknown.

## Execution and contract changes

Run shared contract tests for every declared Capability embedded and over gRPC. Switching
execution requires explicit configuration and compatible settings. Preserve Provider ids and
Connections. Never fail over automatically after a send that might have been accepted.

For this redesign change the versioned Protobuf contract, adapters and consumers together.
Remove superseded operations in place without a period of serving both versions. Coordinate
deployment of the app and executors and reject incompatible executors before use. Keep
settings version checks separate from RPC version checks.
