---
build: [2560, 2561, 2562, 2563, 2564, 2565, 2566, 2567, 2568, 2569, 2570]
---

# The Workspace scope stays an argument, and its holes close statically

> Builds on [[0017-workspace-scoping-generated-scoped-client]]: why the scope is not read from the context, which
> references the database checks, a `workspace_id` written once, and a type in place of a list of raw-client
> packages.

## Context

ADR 0017 chose a generated scoped client over ent's documented multi-tenancy, privacy policies and
interceptors that read the Workspace from the context. The project takes a framework's documented
pattern over a custom one unless a reason the defaults cannot meet is written next to it, and the
scoped client is the largest custom part of the ent layer: a package of its own (`ent/scoped`, from `ent/template/scoped/*.tmpl`).
This decision weighs it again, against what changed since: the application has one ent client and
every transaction is ent's (ADR 0241), and the copies of relations that never change are write-once
through ent's `Immutable`.

Three facts shaped it:

- `easement.yml` confines `ent.Client` by package, but inside an allowed package the raw client
  reaches every Workspace-owned entity. The narrower grants `docs/architecture/workspace-scoping.md`
  states ("only `Purge`", "only `FenceOn`") are left to review, and a function in such a package that
  knows its Workspace creates rows with the raw client and a hand-set `SetWorkspaceID`
  (`identity/workspaces/sendingrules.go`).
- `verifyRefs` counts the referenced rows in the Workspace before a write, and the composite foreign
  keys of ADR 0017 refuse the same reference again in the database.
- The scope carries the Actor (ADR 0022) and the Author (ADR 0132) beside the Workspace; the
  templates built on it (audit, author, the Workspace and Destination locks, the Versioned writes,
  the edit of the Workspace row) read them from it.

## Decisions

- **The scoped client stays, and nothing reads the Workspace from the context.** No privacy policy,
  no interceptor and no hybrid of the two with the scoped client. The reasons that hold:
  1. The Workspace and the Actor are required arguments of every operation on Workspace-owned data.
     In the context they are invisible to the type checker and to every analyzer, and a context
     reused across Workspaces (a job or a bus subscriber walking rows of many) reads and writes
     another Workspace's rows without an error. ADR 0241 kept the transaction out of the context for
     the same reason.
  2. The standard bypass, `privacy.DecisionContext(ctx, privacy.Allow)`, can be called anywhere and
     reaches every callee of the context it returns. A value in a context cannot be confined by a
     static check; a symbol can, as easement confines `ent.Client`.

  ADR 0017's third reason, that the Intercept and Privacy features change every generated builder,
  is withdrawn: the size of generated code is not a cost.

- **What the standard path would give, and why it is given up.** A privacy policy would also filter
  a read or a write through an entity loaded from a scope (ADR 0017's known hole), and ent's soft
  delete is an interceptor of the same kind. The hole stays closed without them: `entityupdate`
  refuses a write through a loaded entity, and a read along an edge of a loaded entity stays in its
  Workspace because every foreign key between Workspace-owned tables is composite. What such a read
  does not apply is the scoped Query's discard and archive filters.
- **`workspace_id` is write-once.** `WorkspaceMixin` declares the `workspace_id` field and the
  `workspace` edge `Immutable()`, so no update builder, raw or scoped, can move a row to another
  Workspace; the Create keeps its setter for the raw paths that create rows.
- **The database checks a reference.** `verifyRefs` goes. A scoped write reads a violation of a
  composite Workspace key as `ErrNotInWorkspace`, naming the edge the key serves. The violation aborts
  the caller's transaction as any failed statement does; a caller that must go on runs the write
  through `db.Constraints.Write`, whose savepoint (ADR 0106) leaves its transaction usable. One check
  holds the rule, with no count before the write and no gap between the count and the write.
- **A hook keeps what the mutation alone decides; the scope keeps what needs its caller.** An ent hook
  (`client.Use`) holds an invariant the mutation determines by itself: the revision (ADR 0119), the
  no-op detector, the recorded logs of ADR 0241; it reads a `workspace_id` from the mutation when it
  needs one. What needs the caller's Workspace or Actor (the audit, the Author, the locks, the
  Versioned writes) is the scoped client's. A value bound to a `db.Tx` is on an object passed
  explicitly, not in the context.
- **Raw access to a Workspace-owned entity is a type, `*scoped.Unscoped`.** A generated wrapper of the
  client is the only way to reach a Workspace-owned entity when the Workspace is not known up front:
  a scan across Workspaces, a lookup by a secret that names the Workspace, a job entry that loads the
  row naming it. `*ent.Client` keeps the entities that belong to no Workspace. A check in
  `entityaccess` refuses `<client>.<Entity>` on a `*ent.Client` for every entity `ent.Kinds` marks
  Workspace-owned, test code included (`internal/testhelper` builds its fixtures on a
  `*scoped.Unscoped`). easement's `forbid_symbol` holds who may hold `scoped.Unscoped`, as it holds
  `ent.Client` today, and a grant narrower than a package is a signature: only the function that
  takes `*scoped.Unscoped` reaches across Workspaces. A function that knows its Workspace takes the
  scope. `callshape` accepts `*scoped.Unscoped` in the scope's slot, and `underlying.tmpl` gives it the
  transaction it runs in, as it gives `Client` and `Scoped`.
- **The list of raw-client holders is `easement.yml`, described in
  `docs/architecture/workspace-scoping.md`.** ADR 0017's list of packages is superseded by them.

## Considered Options

- **ent's privacy policies and interceptors, the Workspace in the context.** Rejected for the two
  reasons above.
- **An interceptor that filters reads beside the scoped writes.** Rejected: two mechanisms for one
  rule, and the Workspace back in the context.
- **A hook that sets `workspace_id` from the context and refuses another, instead of a Create with no
  setter.** Equivalent at run time, but a compile error answers earlier than a failing test, and it
  needs the Workspace in the context.
- **`verifyRefs` beside the composite keys.** Rejected: two checks of one rule, a round trip before
  each write that sets a reference, and a gap between the count and the write.
- **A directive or a manifest naming the functions that may use the raw client.** Rejected: a
  convention no signature shows. A type is checked by the compiler and follows the scope types the
  locks already are (`WorkspaceLocked`, `DestinationLocked`).
- **easement by package alone, as today.** Rejected: the grants narrower than a package stay with
  review.

## Consequences

- The generated scoped code shrinks: the update setters of `workspace_id` and the per-entity reference
  checks go.
- `ent/template` gains a small template for `Unscoped`; the uses of the raw client on Workspace-owned
  entities move to it or, where the Workspace is known, to the scope.
- `docs/architecture/workspace-scoping.md` and `easement.yml` change with the build.
