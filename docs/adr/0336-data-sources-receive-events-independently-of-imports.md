---
status: accepted
build: [3463]
terms: [Import stream]
---

# Data sources receive events independently of imports

> **Amended by [[0350-each-subscription-and-import-stream-keeps-its-own-state-and-runs-in-the-background]]:**
> each subscription and Import stream has a row of its own, an import runs in the background, and its
> runs are recorded.

> **Amended by [[0388-a-topic-subscription-keeps-what-its-service-made-and-is-applied-again]]:** a subscription
> is applied again periodically, and a check names the account the Connection is bound to.

> **Amended by [[0401-an-account-with-keys-of-its-own-keeps-one-token]]:** an account may authorize by a
> client ID and a secret of its own, entered as its settings.

Amends [[0294-direct-business-events-and-imports-share-a-connection]] and
[[0295-event-sources-use-platform-adapters]]. Extends
[[0335-one-catalog-for-all-external-providers]].

Receiving a Business event currently requires an order subscription. Importing customers requires
an adapter that can read orders too. A support desk may report a closed ticket without offering
an import or any way for the app to register a subscription.

## Data sources and access

A Data source can supply customer data in several ways. A Connection authorizes access to an
account when needed. An Event source retains its inputs, Keys and trust rules under ADR 0300.
A Provider can offer event reception, subscription management, customer import and order import
independently. A store can offer all four. A support desk can offer just the first and give the
Member instructions for registering a callback manually.

The HTTP API, web tracker, forms and CSV import are built-in Data sources. Sphericon supplies
their definitions and handles their input directly. They share the catalog, setup components and
applicable domain operations with external Data sources. Each entry point retains its own access
checks, trust rules and batch guarantees. Built-in sources work with an empty external catalog.

Direct support for an external service requires an adapter. For other services the sending
application or an external workflow maps fields and calls the HTTP API with a scoped token,
as in ADR 0300.

## Source definitions

Adding a subscription topic or a set of records to import should take only an adapter change
when the app already understands the resulting facts. Give each source a definition with optional
sections for receiving events, managing subscriptions and reading Import streams. Derive supported
operations from those sections. A topic or stream has a stable identifier within the source,
a name and any parameters it needs. A stream also declares its supported sync modes. Keep these
identifiers out of the app's Capability enumeration and avoid duplicate flags for the sections.
This decision concerns Data sources only.

The adapter declares the topics and streams in its manifest. Defer discovering additional resources
from a particular account. A Connection check can still restrict what an account can use. Account
permissions and the values available in a settings field can change without changing the manifest.

An adapter maps each stream into supported operations. A support desk can supply ticket closures
as historical Events. The app does not store tickets as independently editable or queryable objects.
If a workflow needs the current state of a ticket, it can read it from the support desk and send
the resulting Event or Contact update through the HTTP API. Keep the Backfill and field selection
rules of ADR 0294 for imported data.

## Setup

Compose each source page from the source definition, settings schemas and instructions under
ADRs 0307 and 0335. The app supplies the controls and checks account availability and Member
permissions. An adapter describes the available subscription topics and imports, including their
parameters. The app can offer a different page for each source without a route or component tied
to a particular external Provider.

Adding an external source that uses existing operations requires no changes to Sphericon's
production code. This includes configuration parsing, APIs, the console, diagnostics and metrics.
Apply the same architectural checks to every external Provider without provider-specific exceptions.

## Operations and ownership

An adapter translates one delivery into an ordered sequence of normalized operations. One
notification can identify a person and report an action. Use the same vocabulary across adapters.
Track carries a customer-defined action and properties. A new action such as `Ticket Closed` is
available to Segments and Automations without changing the app. System actions stay reserved.
Use a typed fact when the app must apply specific rules, such as financial identity and conflicts
for Orders. Preserve ignored and refused outcomes for diagnostics. For forwarded Event sources, Live Events
stores the normalized diagnostic fields. Count forwarded deliveries under the shared `other`
platform label (amending ADR 0260).

The adapter interprets headers and batches, verifies signatures, handles challenges and describes
the response required by the provider. Sphericon owns the HTTP endpoint, resource limits and the
decision to acknowledge delivery. The adapter exchanges and refreshes tokens, manages subscriptions
at the provider and reads and translates pages of records. Sphericon keeps credentials, schedules
refreshes, tracks subscriptions and import progress, and owns queues, retries, deduplication and
diagnostics. It applies identity, consent and the effects of each operation. An executor can be
replaced without moving application state.

Sphericon asks an adapter to exchange, refresh or revoke tokens with no transaction open, so a slow
service holds no connection to the database and no lock. One change of an account's access runs at a
time, because a refresh token may work only once, and others wait for it. Its answer is kept also when
the request that needed it has ended.

The adapter interprets the position within each Import stream. Sphericon stores the adapter's
checkpoint for that configured stream and passes it back unchanged on resume. Advance the
checkpoint only after the corresponding records are durable. A failure while reading orders
must leave the customer import's position unchanged.

## Execution and delivery

Keep the embedded default for a single-image installation and the same adapters over gRPC for
independent releases. An embedded adapter update requires a module update and rebuild. A compatible
remote adapter requires executor deployment and routing configuration. Routing calls remotely
leaves the bundled adapters in the app binary. Maintaining a second build without them would add
release work without improving the source contract.

Sphericon receives public HTTP requests in both modes. A separate receiver would add a network
hop and would need durable storage to accept deliveries during an app outage. Revisit it if traffic
isolation or independent availability warrants that cost.

Preserve each entry point's delivery guarantees. Process forwarded Event source calls in order
within each batch before acknowledging it under ADR 0295. For direct Business events, answer challenges
synchronously and durably enqueue verified facts before acknowledging delivery under ADR 0294.

Support notifications that carry enough information for the adapter to produce the facts directly.
Defer notifications that require a second API call until a supported service needs them. Accepting
only a reference would require a recovery policy for failed reads. Fetching a resource later may
also return a different state from the one that caused the notification.

Keep the existing identity and replay scopes. Two stores can each have order 42. Reconnecting one
store preserves its origin. An order arriving through two feeds shares financial identity only
when the common origin is established. Receiving an event grants no marketing consent.

## Acceptance test

Supply a test support desk adapter entirely in the integrations module. Exercise the same
contract embedded and over gRPC. In the remote case start with an app built without that adapter.
Use only the normal deployment steps above.

1. Find the source in the catalog, open its generated setup page and authorize the account.
2. Manage a ticket subscription and verify a signed delivery. Reject an invalid signature.
3. Record a live `Ticket Closed` Event. Verify Segment membership and an eligible Automation
   trigger. Retrying the delivery must not trigger the Automation again.
4. Import earlier closures as Backfill. Interrupt the import between pages and resume it.
   Include two closures with the same timestamp across the page boundary. Verify that each
   appears once, Segments see the history and neither Automations nor outgoing Webhooks run.
5. Run the built-in source tests with an empty external catalog.

The test must require no order support and no source-specific change to Sphericon.
