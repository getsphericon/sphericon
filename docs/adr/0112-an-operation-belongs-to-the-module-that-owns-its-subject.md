# An operation belongs to the module that owns its subject

This is the test of a use case that [[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]]
names. It builds on [[0110-an-unchecked-operation-lives-where-only-a-use-case-can-import-it]] (the cause goes
before the fence) and [[0111-every-entry-point-is-a-driver-that-calls-one-operation-of-the-core]] (the use case
tier stays open).

## Context

ADR 0102 first made a use case of "an operation that spans several domain modules". Two later decisions moved
the line without restating the test:

- ADR 0110 moved a check that needs nothing above its owner into the owner, and left a write
  unchecked only where its check needs a module the owner may not call.
- ADR 0111 kept the use case tier open: a driver calls one operation of a domain module when one
  module holds it, and a use case only when the operation spans several.

The test counted modules, not their order. ADR 0102 lets a domain module call the modules of its own context and
of the contexts below, yet an operation that did so was a use case as soon as it called two of them. Of 26 use
cases, six called nothing their subject's owner could not import itself. Among them:

- The Contact intake upserted a Contact through `contacts` and recorded its imported SMS Confirmation through
  `confirmations`. Both are contacts modules, and `contacts` exported three functions only for it.
- The Transactional send read a Template, resolved the Contact and handed the request to the Outbound send: all
  of it is the Outbound send's own context or below. It reached the Outbound send through an interface, so its
  test stubbed an internal module.
- The Release check and the Telemetry report read and wrote the Instance state's one row through
  `instancestates`, and each called one outside party.

Each of them split its subject in two: the rules of the rows lived in the owner, the operation in a package
beside it, and the owner exported its steps for that package alone. A reader who looked for what a Contact
intake does read two packages, and a new operation that composes two modules of one context got a package of its
own by the same test.

## Decisions

- **An operation belongs to the domain module that owns its subject.** It is a use case only when
  one of two holds:
  1. Its owner would have to call a module above it in the order of contexts: no base module knows
     its users (ADR 0102).
  2. No single module can own it: it composes modules of several contexts none of which owns the operation, or
     an Edition's License with a core module's rows.

  Otherwise the owner holds it, and the modules it composes are the owner's imports.

- **An operation whose subject no domain module owns** (an Event's row is the bus's) and which needs only
  modules of one context and below is a domain module of that context without a table, named after its glossary
  term (ADR 0102's naming): the Event recording in contacts, the Callback interpretation in sending, the Sign-up
  and Notice delivery in identity.
- **The cause goes before the tier.** As ADR 0110 moves a check into its owner when it needs nothing
  above the owner, an operation moves into its owner by the same reasoning. A function the owner
  exported only for the use case becomes unexported.
- **An outside party stays a port of the owner; an internal module does not.** The release source and the
  Telemetry receiver's client are seams with two real sides, production and the test's stub of the outside
  service, which ADR 0102 keeps. A port in front of a module of the core is not, and the `coreport` analyzer
  refuses it ([[0195-a-core-port-has-an-outside-party-the-edition-or-several-implementations-behind-it]]): the
  tests of the Transactional send run through the real Outbound send.
- **Use cases by the test**, for example (they are described in
  [`docs/architecture/use-cases.md`](../architecture/use-cases.md)):
  - The owner sits below the readers of the Removal check (orchestration): `tagdeletion`, `customfieldretyping`,
    `integrationdeletion` and `sendingdomaindeletion` (condition 1).
  - The subject is low and the operation must touch modules above it: `contacterasure` (the pending work of
    Broadcasts, Rules and Automations), `workspacedeletion` (the rows of every context), `unsubscriberecording`
    (the opt-out's attribution to the Broadcast, the Enrollment's exit), `visitoridentification` (the click
    token of a tracked link and the Telegram start link, two of the three ways a browser is tied to a person, in
    sending) and `workspaceview` (its reads of sending) (condition 1).
  - Across contexts: `analyticsreport` (contacts and sending) and `needsattentionreport` (sending, orchestration
    and insights) (condition 2).
  - The License with a core module's rows: the Retention of the Audit log, an Edition's (condition 2).
- **What the test left with an owner**, where one could expect a use case:
  - The creation of a Workspace with its Owner is an operation of `memberships`: the Send cap it starts with is
    `suspension`'s, in identity too ([[0146-the-send-cap-a-workspace-starts-with-belongs-to-suspension]]).
  - The Second factor reset, which also removes Passkeys, is an operation of `secondfactors`: `passkeys` imports
    only `users`, so it is not above the factor.
  - Notice delivery tells Users and Owners what happened in other contexts. It is identity's, since the events
    it reads carry what it words: a disabled Webhook endpoint is worded from the run of failures its event
    carries, as it was then, not from the endpoint as it is when the notice is sent.
  - The Step execution is `automations.StepExecution`: it composes modules below orchestration, beside the
    Enrollment's lifecycle it moves, as the Broadcast's delivery is `broadcasts.Delivery`.
- **What holds no operation of the core is no use case and no domain module.** The re-encryption of stored
  secrets is one call over the owners' sweeps, whose list and order are the wiring's. The Event history turns
  the Workspace id an operator types into a Workspace, which is input mapping, and asks the bus, which checks
  the scope, the bound and a deleted Workspace itself. Neither decides anything, so the wiring and the CLI hold
  them (#1361).
- **An operation of an owner follows the domain module's conventions.** It reads the Instance clock its module
  holds, never `time.Now`, opens its own transaction and checks every input to its writes
  ([[0107-a-domain-module-checks-every-input-to-its-writes]]). It has the call contract of a use case
  ([[0167-a-domain-operation-has-the-call-contract-of-a-use-case]]).

## Considered options

- **"Spans several domain modules".** We did this and dropped it: every operation that composes two modules of
  one context was a package of its own, and its owner exported steps that no other caller may use. The tier grew
  with packages the order of contexts gives no reason for.
- **Drivers call only use cases.** ADR 0111 rejected the closed tier: a forwarding use case for each
  single-module call, with nothing behind it.
- **Every operation in its owner, with ports for the modules above.** ADR 0102 keeps a port for a
  seam with two real sides, not to turn a dependency around.
- **A use case per context.** ADR 0111 rejected it as a facade per context.
