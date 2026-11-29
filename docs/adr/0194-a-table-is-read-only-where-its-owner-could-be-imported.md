---
status: accepted
build: [1963, 1964, 1965, 1966, 1967, 1968, 1969, 1970, 1971]
---

# A table is read only where its owner could be imported

> Amends [[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]]: "a use case or
> another module may read it directly" now holds only where the reader may import the table's owner.

## Context

ADR 0102 checks writes against owners (`entrywrite`) and imports against the order of the tiers and
contexts (easement `layers`). Reads are free. Any package may query any table, and every domain module
imports the one generated `ent` package, which knows every table. A read therefore leaves no trace in
the import graph. A dependency the order forbids can hide in a query, where neither easement nor the
compiler sees it.

Counting by the entity packages a file imports, `ef985ccfb` has at least eleven such reads. The count
misses a traversal and a bare `s.X.Query()`, which import no entity package.

- **Contacts reads sending's tables.**
  - `channelstop`, `contactimports`, `eligibility` and `engagementtracking` read the Binding. Two of
    them, `eligibility` and `engagementtracking`, build raw SQL from `binding.Table` and
    `binding.Field*`.
  - `orders` reads the Outbound message, to tell whether a clicked message's tracking was withdrawn.
    `engagementtracking` reads it to define what a tracked message is (`IsTracked`,
    `TrackedMessages`). Both are rules of the Outbound message's own columns.
- **Infrastructure reads domain tables.**
  - The bus (`infra/events`) locks the Workspace row before a purge, checks that it is neither
    erased nor discarded, and checks that a Contact exists before it links an Event to it.
  - `infra/dkimstate` defines a verified Sending domain, and the DKIM signer (`infra/messaging`)
    queries the Sending domain by it.
  - `messaging.Resolver` selects a Workspace's Integration for a channel, its default among them.

  ADR 0102 says infrastructure imports only the kernel. Each of these reads is a domain rule
  sitting in infrastructure.

Go's layered design (Jeremy Bowers, "Go Layered Design", 2025) argues that a package's cost of
understanding is bounded by what it imports. A read the imports do not show breaks that bound.

Two stricter rules were weighed and rejected:

- **Only the owner reads its table.** Every owner would re-export ent's predicates for its readers,
  or the helpers below an owner (`contactlock`, `condition`, `confirmations`) would merge into it.
  Segments (ADR 0029), the reports and the Workspace erase (ADR 0110) all join several owners' tables
  and would lose those joins. Nothing would be gained beyond the guarantee the order already gives.
- **A package reads only the tables of owners in its import closure.** It fails 105 of the 187
  current pairs for the same reasons, and the Workspace erase would import modules it never calls.

## Decisions

- **A package reads an entity only if it owns it, or if its component may depend on the owner's
  component.** "May depend" means by easement's `layers`, or by a component's own `may_depend_on`.
  Data dependencies then follow the order that code dependencies follow. A domain module reads the
  tables of its own context and of the contexts below it. A use case reads every domain table. A
  driver keeps the narrower rules it has (review rule 5, `entityaccess`'s ban on handlers).
- **Infrastructure reads only the tables it owns,** with one exception. The kernel reads none.
- **The exception: the Workspace's row is the tenant root.** Every tier may read it, infrastructure
  included: its id, its lifecycle moments (erased, discarded) and its lock (ADR 0099). The scoped
  client already keys every query by it (ADR 0017). Only `workspaces` writes it, and its other tables
  (standing, Send caps, windows) follow the general rule.
- **A read is any use of the entity:** its client, query, select or aggregate builders, a traversal
  that reaches it from another entity's query, and any identifier of its package except a type. That
  covers predicates, orderings, column and table names. A use of the entity's enum type is a read of
  its schema too: a vocabulary two contexts share belongs in the kernel (ADR 0169).
- **The analyzer that checks writes checks reads.** `entrywrite` becomes `entityaccess`. It keeps one
  ownership map and checks both rules against it. The order of the contexts joins the tiers in
  `tools/analyzers/tier`, the one statement the analyzers read. Its test already holds the tiers to
  `layers`, and now holds the contexts to it as well. easement cannot check this alone: a traversal
  or a bare `s.Binding.Query()` imports no entity package.
- **The known reads use ADR 0102's ownership and composition rules:**
  - **The Binding moves to contacts.** A Binding is a Contact's or a Visitor's Destination (ADR 0075)
    and the opt-in itself, and the glossary's identify hands a Visitor's Bindings to the Contact.
    The module becomes `internal/domain/contacts/bindings` and keeps the Binding and Start token rows, naming the
    Integration by id. What reads the Integration moves up to sending: choosing the bot, redacting
    its configuration for a start link, and naming the bot in a list of chats. The four readers
    become readers of their own context.
  - **What a tracked message is moves to `outboundmessages`,** the owner of the columns it reads
    (`IsTracked`, `TrackedMessages`, `UntrackedMessages`). Its users in sending and orchestration
    import it there.
  - **Order recording composes the credit above Orders and Outbound messages.** Orders supplies the
    Attribution window and stores the credit once. Outbound messages finds the latest eligible
    human click and locks its message FOR SHARE through the consumer's transaction. A refusal
    that races the Order skips or clears the credit. A change of the default leaves clicks in
    place, so the message's current tracking state decides whether a kept click still credits.
  - **The bus links an Event only to a Contact its producer names as held.** The Erasure, which
    removes a Contact in the same transaction, publishes unlinked, and the bus stops querying the
    Contact. Its Workspace reads stay, under the tenant root.
  - **A verified Sending domain is `sendingdomains`' rule, and the Integration a send uses is
    `integrations`' choice.** The Outbound send reads both and hands the signer the domain's key and
    the Resolver the selected row. `infra/dkimstate` goes. `infra/messaging` builds and signs from
    what it is given.
  - **The core reaches Edition-owned Export data through Edition ports (ADR 0014).** The Audit
    entries and Erasures modules fetch their respective streams. The core keeps the Export and
    Audit license checks and the public cursor and row formats.
  - **Workspace erase may name Workspace-owned tables of either edition to remove their rows.**
    ADR 0110 already grants the scoped deletion. Its predicates and scoped clients fall under the
    same exception to the read rule.

## Consequences

- A query that the order forbids fails the lint, as an import against the order fails `check:arch`.
- Joins inside a context and downward stay as they are. Segments, the reports and the Workspace erase
  keep them.
- The ent closure itself does not shrink. Every package that imports `ent` still compiles against every
  table. The rule bounds which of those tables a package may depend on, not what it links.
