# An edit names the revision it was made on

Two writers who read the same resource and both save lose the first save without being told, unless a write
compares what its author loaded with what is stored. The same writes serve the console, the external API and
MCP (ADR 0016, ADR 0111), so a script and an agent overwrite a person, and a person overwrites them, the same
way. A resource therefore carries a `revision`, and an edit that could undo what its author never saw names it.

## Decisions

- **A resource a person edits carries a `revision`**: an integer column of its row, starting at 1,
  that every write of the row moves by one. It is declared once, by a schema mixin (`RevisionMixin`), and moved
  by one ent hook that every application client carries (`entclient.Revision`, on `UpdateOne` and `Update` of any
  type that has the column), so no writer can forget it. A schema hook would have moved ent's runtime
  into a package every binary must import for its defaults to run. The hook does not see an
  upsert's `ON CONFLICT DO UPDATE`, which ent runs as a create, nor a client built without
  `entclient`: a writer of either kind moves the revision itself. A versioned
  definition (Automation, Rule) keeps it on the definition row, because its name is written there
  and a draft rewritten in place keeps its number and id: one token per row.
- **Every write of the row moves it, whoever writes**: the console, the external API, MCP, Identify
  and imports, a Rule's Tag action, an Automation's Tag step, the Tag endpoints of both surfaces, a change of a
  Broadcast's segment. Each of these changes what an editor of the row shows, so a save made
  over it is a real conflict.
- **A write that changes nothing writes nothing**: it moves neither `revision` nor `updated_at`, so an active
  Contact or an unchanged save never makes an edit stale. The hook enforces it for every writer, in the write
  itself: on an update of one row of a type with a revision (`UpdateOne`), a generated condition
  (`ent.IfChanged`) adds to the UPDATE that some column it sets `IS DISTINCT FROM` the value (or one
  it clears `IS NOT NULL`), so a real change reads nothing before it writes.
  An UPDATE that matches no row is told apart by a read of the row by its id and the update's own
  predicates, in the innermost hook: the row found is returned as the no-op's, and its absence is
  the miss. The predicates come first: a no-op over a stale revision, or over a row a state
  predicate excludes, is refused like any other write. The hooks between the two see a no-op as a
  write that failed and record nothing; a guard, which decides before looking at any row, refuses
  outside a transaction a no-op of a column its hook keeps, as it refuses that column's write.
  Postgres compares what it would store: a JSON column as jsonb (by value, whatever the order of
  its keys), a time at the microseconds it keeps, a sealed column by its ciphertext, which is new
  each time. An edge change and an added number are changes, as is an update that names no column
  (a touch, as a Contact's Tag change makes); in doubt, a change. An edit at a revision that
  sets nothing is no touch: it reads the row at its revision and writes nothing, refused as its
  write would be. A bulk `Update` is outside the rule: a state move is
  conditioned on the state it leaves (ADR 0109). A Versioned definition is outside it too: its
  compare-and-swap names the revision with the rest of its position.
- **State that jobs write is not in the edited row.** It lives in tables of its own
  ([[0168-state-written-by-jobs-lives-beside-the-edited-row]]), so a job that writes on every delivery or every
  check does not refuse the save of a person who has the resource open. A job that changes what an editor shows
  moves the revision: a delivery worker that turns an endpoint off does, since the editor's form sends whether
  it is on.
- **The conditional write is generated, not written per module** (`UPDATE … WHERE id = ? AND revision = ?`):
  the scoped client's `EditAt(id, revision)` for every Workspace-owned type with one, and
  `Scoped.EditWorkspaceAt(revision)` for the scope's own Workspace. An edit of one row goes by id,
  never through a bulk update. A miss is classified at the write: the same client reads the row
  again in the edit's transaction and returns a typed miss carrying it, or none when it is gone,
  whose `Refuse` applies the order of refusals (gone, then the owner's state guards in order, such
  as archived or not a draft, then stale) with the owner's own sentinels (ADR 0106); the owner names
  them once on the edit (`Refusing`), and the edit returns its refusal in place of the miss. A not found
  from anything else the transaction does is never a stale revision. A rotation of the secrets inside a
  definition is such a write too ([[0169-definition-documents-are-typed-jsonb-values]]).
- **On `/api` and MCP every update names the revision, and so does Revert.** It is the resource's `ETag`, and a
  write requires `If-Match`: `428` without it, `412` when the resource has moved
  ([[0222-the-external-api-follows-http-standards-then-stripes-practice]]). An update without one is the lost
  update itself, and there is no client to keep: a script or an agent reads the resource before it writes. An
  MCP tool, which has no headers, takes it as an argument.
- **On the console's API the last write wins.** An ordinary Save is compared with nothing
  ([[0205-a-console-form-is-a-tanstack-form-and-its-save-blocks]]), but for the rename of an Organization. A
  Contact's Custom fields, which a machine often writes, are sent as changes by key
  ([[0415-the-console-edits-a-contacts-custom-fields-as-changes]]).
- **An operation over what a review showed names the revision on every surface.** Publish, Send now and Schedule
  act on stored content a person approved, so each takes the `revision` of what the review showed. A stale one
  is refused, on the console's API as a 409 with the code `revision_changed`: it is "lost a race" in the sense
  of ADR 0109, and the client branches on the code, not on the status. A state move that approves no content
  (archive or discard from a list, a worker's move) stays a compare-and-swap on the state alone (ADR 0046).

## Considered options

- **The console names the revision on every Save, and says that the resource changed.** We did this and dropped
  it: the notice and the base revision were most of the editor session, and a console edited by one team at a
  time rarely meets a conflict.
- **The `revision` as a field of an update's body on `/api`.** We did this and dropped it for `ETag` and
  `If-Match`, which are what HTTP has for it.
- **A list of bookkeeping columns whose writes leave the revision alone.** We did this and dropped it: the hook had
  to know the list, every new column had to join it, and an editor's row carried state no editor shows.
- **`updated_at` as the token, sent with microseconds.** It needs no column, but it is a time, not a
  counter: it is set by the process clock, it moves on writes that are not edits, and nothing stops
  two writes from reading the same value.
- **`revision` optional on `/api` and MCP**, an update without it written unconditionally, for
  scripts that write blind. It keeps the lost update for exactly the writers a person cannot see,
  and the project has no external client whose calls it would keep working.
- **Merging concurrent edits.** Field-level merge breaks on the fields that are replaced whole
  (`steps`, `condition`, `tags`, a body), which are the ones people edit. A refusal the person
  resolves is honest; a merge that is right most of the time is not.

## Consequences

- That a resource starts at revision 1 is the application's rule, which ent sets on every insert (a Go default,
  not copied into the column), so a row written past ent, a fixture included, names its own.
- Each resource with a revision has a test that a stale one is refused and leaves the row as it was.
