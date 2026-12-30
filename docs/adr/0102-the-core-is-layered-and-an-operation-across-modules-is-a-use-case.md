---
build: [2768]
---

# The core is layered, and an operation across modules is a use case

> Amends [[0016-mcp-surface-projection-of-external-api]]: its "Use-case modules" item called every domain
> package a use-case module. A use case is now only an operation no domain module can own; a package that owns
> one domain's rows is a domain module.

## Context

`easement.yml` ordered only the outside of the backend: the contract, the wiring, the API surfaces, the
Enterprise Edition. Inside, the core was one component of about 130 packages, and nothing said which of them
might know which. Go forbids import cycles, so the graph was acyclic, but every cycle a change would close got a
workaround instead of a decision. The code said so itself:

- **`liveuse`** existed for the modules "that cannot import internal/automations".
- **`ownernotice`** was a leaf "so the modules that accounts itself imports can share it".

The common shape behind those cycles was a base module that called the modules that use it:

- `tags` asked `segments`, `automations`, `rules` and `broadcasts` whether a Tag was in use before it deleted
  it;
- `contacts` asked `segments`, `rules` and `broadcasts` whether a Custom field could be retyped;
- `erasure` cancelled the pending work of `broadcasts`, `rules` and `automations`;
- `consent` ended Enrollments and counted the unsubscribe on the Broadcast.

For the bus this was already forbidden: "A producer never names a consumer".

Other parts of the core were misplaced too: the job runner sat in the core, the bus held the suppression
consumer, and `accounts` was cut by a privilege ("the raw-client home for what the scoped client cannot
express"), not by a domain. So Workspace settings sat beside sign-up and invitations, and the glossary's avoided
word "Account" named a package.

## Decisions

- **The core has five tiers, checked by easement:**
  - `internal/vocabulary/*`: the types a table stores
    ([[0253-the-types-ent-stores-are-a-vocabulary-below-the-kernel]]).
  - `internal/kernel/*`: packages that import none of ours but the vocabulary and the libraries under `libs/`
    ([[0304-libraries-live-beside-the-application-in-one-module]]).
  - `internal/infra/*`: the bus, the database connection and migrations, the message providers, the outbound
    HTTP call, the throttles. Infrastructure imports only the tiers below it and never a domain module.
  - `internal/domain/<context>/<module>`: the domain modules.
  - `internal/usecase/<name>`: the use cases.

  Above them sit the drivers, which no domain module or use case imports: the API surfaces, MCP, the CLI and
  `internal/jobs`. The wiring builds the program, the ent client and its hooks included. It imports nothing of
  an Edition: a program hands it one ([[0393-the-core-names-no-edition-and-a-program-hands-it-one]]).

- **A domain module owns its tables and the rules of its own rows.** It checks every input to its writes, and no
  caller holds one of its rules for it ([[0107-a-domain-module-checks-every-input-to-its-writes]]). It calls
  only domain modules of its own context or of contexts below it.
- **Only the owner writes a table.** A table is written only by the domain module that owns it. A use case or
  another module changes it only through its owner's functions, and reads it directly, joins included, only
  where it may import the owner ([[0194-a-table-is-read-only-where-its-owner-could-be-imported]]). Which rows a
  read takes is the reader's choice, written at the call: `Query` takes the rows the owner keeps,
  `QueryWithArchived` and `QueryWithDiscarded` the archived or discarded ones as well. The `entityaccess`
  analyzer, which forbids handlers to write or read through ent, holds an ownership map: each ent entity names
  its owning module, and a write to it from any other package fails. An infrastructure package owns the few
  tables that belong to no domain, with the same rule, as the bus owns the Events. The details are in
  [`docs/architecture/modules.md`](../architecture/modules.md#table-ownership).
- **The contexts are ordered:** identity → contacts → content → sending → orchestration → insights →
  instance. A module that targets or uses another sits above it. A Broadcast targets Contacts and uses a
  Template and an Integration, so orchestration sits above contacts, content and sending.
- **A use case is an operation no domain module can own.** An operation belongs to the module that owns its
  subject. It is a use case only when that owner would have to call a module above it, or when no single module
  can own it ([[0112-an-operation-belongs-to-the-module-that-owns-its-subject]]).
  - Examples: erasing a Contact, an unsubscribe, deleting a Tag, retyping a Custom field, deleting a User. They
    are described in [`docs/architecture/use-cases.md`](../architecture/use-cases.md).
  - It calls the domain modules, opens the transaction and, where ADR 0099 requires it, takes the Workspace lock.
  - Use cases do not import each other (easement `isolated`). A piece two of them need moves down into the
    domain module that owns it, as the creation of a Workspace with its Owner is
    `memberships.CreateWorkspaceIn`. A piece that no module can own is an unchecked operation below them
    ([[0110-an-unchecked-operation-lives-where-only-a-use-case-can-import-it]]). The one exception is Contact
    Erasure: deleting a User and pruning the Unverified Users call it, since they erase the User's Internal
    Contacts in the same transaction ([[0231-instance-activity-follows-a-workspaces-ordinary-rules]]).
  - A package that serves a protocol's or a console's endpoints is not a use case because it reaches many
    modules. Its endpoints are a driver, and only an operation across modules behind them is a use case: the
    OAuth server is the driver `internal/api/oauth`, and the exchange of a code or a refresh token is the use
    case `grantexchange`. A driver calls one operation of the core per function
    ([[0111-every-entry-point-is-a-driver-that-calls-one-operation-of-the-core]]).
- **No base module knows its users.** A dependency against the order is removed by one of three moves:
  - move the code to where it belongs;
  - move a shared piece into a package below both;
  - compose the modules in a use case above them.

  A port (an interface the lower module declares and the wiring fills) is kept for a seam with two real sides, as
  `login.Store` is. It is not used to turn a dependency around, and the `coreport` analyzer refuses one that does
  ([[0195-a-core-port-has-an-outside-party-the-edition-or-several-implementations-behind-it]]).

- **A domain module's unchecked operation is reachable only from its use case.** It lives in a subpackage of its
  owner, `<module>unchecked`, that only use cases may import
  ([[0110-an-unchecked-operation-lives-where-only-a-use-case-can-import-it]]). The check that guards it, its
  transaction and its lock live in the use case.
- **The owner of the transaction publishes the event.** A domain module owns the transaction of an
  operation on its own rows. A use case owns the transaction of an operation across modules, and the
  modules it calls join that transaction.
- **The unit of isolation is the package.** A context only orders packages; it is not a box with a facade,
  and modules keep their own exported API.
- **An Edition has the same shape:** its own domain modules by context, use cases and drivers, in a module
  outside this repository ([[0400-an-edition-is-a-module-outside-this-repository]]).
- **Names follow one rule.**
  - A domain module that owns a table is named after its ent entity, in the plural (`contacts`, `tags`,
    `workspaces`, `users`, `memberships`). The plural also keeps it apart from ent's singular packages.
  - A domain module that owns several entities is named after the entity the others belong to, in the plural.
    OAuth codes belong to an OAuth client, so the module is `oauthclients`.
  - A domain module without a table is named after its glossary term in the singular (`condition`,
    `eligibility`).
  - A use case that changes rows is named after its operation, `<subject><action>` in glossary words
    (`contacterasure`, `tagdeletion`). When the glossary names the operation, its term is the name, and the term
    may cover the few steps of one operation: `visitoridentification` (Visitor identification).
  - A use case that only reads is named after the glossary report it builds (`needsattentionreport`).
  - A name is the glossary's words joined in lower case, with spaces and hyphens dropped: `signup` is
    the package of the Sign-up, although the glossary avoids "signup" in prose.
  - Only glossary words are used. When a name needs a word the glossary lacks, the glossary changes first.
- **`accounts` is split by domain**, with no package cut by a privilege. Low in identity sit the Workspace with
  its settings, Memberships, Permissions and the Owners. Above them sit Users and their credentials, invitations
  and Join domains. The throttle is infrastructure.
- **The rules are strict from the start.** Each easement rule is switched on in the change that makes it
  hold, and no violation is recorded in a baseline.

## Considered Options

- **Ports for every dependency against the order.** The base module declares what it needs and its users
  implement it. Each rule stays with its owner, but the list of what is asked moves to the wiring and out of
  sight of a reader of the base module. Jeremy Bowers' "Layered Design in Go"
  (https://www.jerf.org/iri/post/2025/go_layered_design/) ranks breaking a cycle with an interface after
  moving code and after composing in a package above, since an interface "still creates a relationship of a
  sort". Shopify reports of its monolith that inverted dependencies "often made code harder to understand"
  (https://shopify.engineering/a-packwerk-retrospective).
- **Asynchronous domain events between modules.** These cascades must commit with the change that causes them:
  an unsubscribe and the end of the Enrollment, a Live use check and the removal under one lock. An event
  consumer runs after the commit. The synchronous subscribers of
  [[0114-mandatory-sms-reactions-run-in-the-publishing-transaction]] run inside the publishing transaction, for
  mandatory reactions; they do not move these invariants to asynchronous work.
- **A domain free of ent, behind repositories.** Every entity's shape would be stated a second time beside
  its ent schema (review rule 6). What that buys is a domain tested against fakes, which review rule 11
  rejects.
- **Contexts as isolated components with a public facade.** Shopify found components drawn by domain
  produced "monstrously large todo files", and removed Packwerk's privacy checks
  (https://shopify.engineering/a-packwerk-retrospective). A facade would also restate each exported
  signature.
- **Vertical slices per operation.** Four API surfaces, MCP and the jobs call the same module for the same
  operation. A slice per entry point would copy the rule; a slice shared by all of them is a module again.
- **Keep the flat core.** Each new cycle would get one more leaf package as its workaround.
- **"Spans several domain modules" as the test of a use case.** We did this and dropped it: it counts modules,
  not their order, so an operation whose modules its owner could import got a package beside its owner, which
  exported its steps for that package alone ([[0112-an-operation-belongs-to-the-module-that-owns-its-subject]]).
- **An unchecked removal named in the `forbid_symbol` list of every other component.** We did this and dropped
  it: the 78 names stood in full copies kept by hand, and each new unchecked write was one more name in each
  ([[0110-an-unchecked-operation-lives-where-only-a-use-case-can-import-it]]).

## Consequences

- The Live use reads are reads of the orchestration context, where `liveuse` is only the shape of a refused
  removal. The Owners' notices sit with the Owners.
- The suppression consumer is outside the bus.
- The scope vocabulary that a domain module reads is generated into a kernel package of its own, not taken from
  the generated `/site` package. TypeSpec stays its single place (ADR 0061).
