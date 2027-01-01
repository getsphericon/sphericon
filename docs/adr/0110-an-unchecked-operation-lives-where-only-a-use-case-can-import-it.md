# An unchecked operation lives where only a use case can import it

## Context

[[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]] lets a domain module export a write
whose check lives in a use case (deleting a Tag, whose Live use only orchestration can read). Every other caller
was first kept away by name:

- `x-unchecked-removals` in `easement.yml` named 78 functions. YAML merges maps, not sequences, so each variant
  of the list (`x-core-forbids`, `x-raw-holder-forbids`, `x-runner-forbids`, `x-user-deletion-forbids`) was a
  full copy kept by hand: 624 of the file's 1563 lines.
- Of the 32 rules that took a list, 17 were domain components and 2 the Enterprise use cases; 10 were drivers. A
  rule that drivers call only use cases would remove one copy of four.
- Each new unchecked write was one more name in the definitions and in four copies.

The names fell into three groups, and most of them existed for a reason other than a check above their owner:

- **The Workspace erase: 40 functions**, each one line, exported only because "only the owner writes a table"
  also covered rows of a Workspace that is being erased, which no rule of an owner governs any more.
- **Contact Erasure: 17 steps and `contacts.DeleteIn`.** Several repeated what the foreign keys do when the
  Contact row goes. The others (anonymizing delivery records, hashing numbers, cancelling queued work, the
  Events, Visitors, short links and Captured messages) harm a live Contact when called alone.
- **Checks that bypass: 23 functions.** Some checks need modules their owner may not call (a Tag's Live use
  reads orchestration). Others needed nothing their owner lacks, or guarded state that sat in the wrong module:
  the Second factor's state was columns of `users`, while its check lived in a use case.

Two facts about easement bear on the fix:

- `forbid_symbol` accepts a member after its type (`ent.Client.Query`). A probe forbade `tags.Mod.Purge` and
  failed its call.
- A component with `allow_importers` refuses every other importer of the paths it owns. A probe
  failed a driver's import of a removal subpackage and passed a use case's. A `surfaces` entry of
  the domain component does the same, but a component with surfaces and no `public` closes every
  other path, so each domain component would also list its other paths in `public`.

## Decisions

- **The cause goes before the fence.** A write is left unchecked only when its check needs a module its owner
  may not call: one in a higher context, or several modules at once. It keeps every rule of its owner's rows:
  its input ([[0107-a-domain-module-checks-every-input-to-its-writes]]), the revision, the no-op of a repeated
  removal, the work after the commit. What it leaves to the use case is the rule across modules. Where that rule
  reads the row, the operation is opened on the row, checked, then applied
  ([[0145-an-unchecked-operation-keeps-every-rule-of-its-owners-rows]]). Otherwise:
  - the check moves into the owner, and the write becomes an ordinary checked operation of it;
  - when the state is owned by a module other than the one whose rules govern it, the state moves.
- **The Workspace erase removes rows directly.** `workspacedeletion` deletes each scoped entity's rows through
  `*scoped.Scoped`, in the order its table keeps (foreign keys first). A test checks that the order covers every
  entity of `scoped.ScopedEntities`.
  - `entityaccess` names the erase as the one writer of any Workspace-owned table besides its owner.
    The rows of a Workspace past its window have no rule of an owner left to keep.
  - An Edition's tables are scoped entities like the others.
  - Cascading foreign keys are not used for this: the erase runs in batches, one transaction each, and the hooks
    that record released hosts and advance a feed do not run on a cascade.
- **A check that needs nothing above the owner is the owner's:**
  - `sendingdomains` verifies and rechecks a Sending domain itself.
  - A Second factor is owned by `secondfactors` in identity, with a table of its own for the factor and the
    Recovery codes. The Second factor check is that module's, and so is the Second factor deadline of a
    Workspace that requires one, so `users` reads nothing of the factor. It holds the reset too, which also
    removes the User's Passkeys: `passkeys` imports only `users`, so it is not above the factor.
  - `apitokens` owns a Connection's refresh tokens and refreshes a Connection itself. `oauthclients` claims a
    code only after its own check of the client, the redirect URI and the PKCE verifier. A code or a refresh
    token is looked up before any Workspace scope exists, so `apitokens` holds the raw client.
  - `memberships` creates a Workspace with its Owner (`CreateWorkspaceIn`) and refuses an Unverified creator
    itself.
  - Restoring a Workspace needs a Membership that holds the delete Permission, so it is an operation of the use
    case that answers with the Workspace's view
    ([[0111-every-entry-point-is-a-driver-that-calls-one-operation-of-the-core]]).
  - User deletion is a use case: its check needs `memberships` and `secondfactors` beside `users`.
  - A step of Erasure that a foreign key already does has no function.
- **What stays unchecked lives in `<module>unchecked`**, a subpackage of its owner
  (`internal/domain/contacts/tags/tagsunchecked`). The name keeps the importing use case free of
  aliases: one use case imports a dozen of them.
  - Each context has one easement component for its subpackages, `domain-<context>-unchecked`, with an
    `allow_importers` that names the use cases. It sits in `layers` right above its context: a subpackage
    imports its owner and what its owner's context may, and no more. The bus's Erasure step has
    `infra-unchecked` above the infrastructure. A context with no subpackage today keeps an optional component,
    so its first one is fenced. Only `domain-identity-unchecked` may use `ent.Client`: its subpackages join
    their use case's raw transaction. An Edition's use case reaches none of the core's. No `forbid_symbol` list
    names an unchecked operation.
  - The four Live use writes (deleting a Tag, an Integration or a Sending domain, retyping a Custom field) keep
    the lock type of [[0108-a-write-that-moves-live-use-holds-the-lock-its-check-holds]] in their signatures.
  - The subpackage may import its owner. The owner does not import it.
  - `entityaccess` takes a subpackage as its owner's, by its prefix.
  - What stays unchecked is described in [`docs/architecture/use-cases.md`](../architecture/use-cases.md): the
    four Live use writes, the Erasure steps the foreign keys cannot do, the deletion cycle of a Workspace and
    the User row of User deletion.
- **An unchecked operation that composes the writes of owners in several contexts, and that more than one use
  case runs, is one package of the highest context it touches**, named for the operation, with no owner of its
  own: `internal/domain/orchestration/reachbackunchecked`.
  - A refusal's reach-back ([[0120-engagement-tracking-is-consented-per-destination]]) was written twice: by its
    own use case, a transaction per batch, and by a Contact's Erasure, which must do the same work when it comes
    first, since it blanks the Destination the messages are found by
    ([[0113-outbound-message-projections-follow-events-and-keep-the-earliest-observation]]). The two copies had
    to be kept in step by hand, though ADR 0113 asks for one outcome whichever runs first. The use cases are
    isolated, and the piece had no home below them: no owner may call the others.
  - Its name puts it in its context's unchecked component, so only a use case imports it. It is unchecked: run
    for a Destination that refused nothing, it deletes what was lawfully recorded, and whether the refusal
    stands is the use case's to know.
  - One unchecked operation may call another, when the component of the one it calls names the caller's in its
    `allow_importers`. A use case is still the only caller that reaches either. The caller does the check the
    operation it calls leaves to it: the reach-back deletes only the Events of the messages it withdrew, in the
    same transaction.
  - The transaction stays the use case's: the reach-back takes one batch in the transaction its scope is bound
    to and says whether more are left. The job loops with a transaction per batch, the Erasure in its one
    transaction.
- **What only the wiring may use keeps a short `forbid_symbol`**, written once with its own
  `because`: `ent.Client`, the ent hooks and guards, the upgrade boundaries and river's workers.
  Its reason is who builds the program, not a check.
- **A fence for any other caller has the same form.** A subpackage, and one component whose
  `allow_importers` names who may import it. A list of names in `forbid_symbol` is not used to keep
  callers away from a module's function.

## Considered options

- **Keep the names and drop the copies.** A top-level `forbid_symbol` applies to every checked file,
  and the schema has no exemption, so the use cases would be forbidden too. Per-component lists stay
  copies.
- **A type per module whose methods are the unchecked writes**, forbidden by one name per module.
  Members can be forbidden, so it works. But it is still a list of about 30 names in every rule
  except the use cases'.
- **`surfaces` on each domain component.** It refuses the same imports, but each domain component
  would then list all its other paths in `public`, a list to keep for every new module.
- **Drivers call only use cases** (ADR 0111). It would remove the runner's copy and leave the 19 rules of the
  domain components and the Enterprise use cases as they were.
- **Cascading foreign keys for the Workspace erase.** One delete of a large Workspace would be one
  transaction, and the hooks would not run.
- **One component for the unchecked subpackages of the whole core.** We did this and dropped it: it sat in
  `layers` above every context, so an identity subpackage could import an instance module and a contacts one an
  orchestration module, though its owner may import neither.
- **The reach-back's deletion of the Events as a checked operation of the bus** that a domain module may call.
  It cannot check that the messages were withdrawn without reading a table of sending, which the infrastructure
  never imports.
- **The reach-back as a checked domain module of orchestration.** Every driver and module could then delete a
  Destination's engagement, and opening `infra-unchecked` to `domain-orchestration` would open the Erasure's
  step of the bus too. A domain module handed the deletion as a function by the use cases is the same hole,
  behind a parameter.
