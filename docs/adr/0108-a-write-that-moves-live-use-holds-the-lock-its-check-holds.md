# A write that moves Live use holds the lock its check holds

[[0099-live-use-is-what-will-still-send-and-upkeep-skips-a-deleted-row]] lists the writes that take the
Workspace lock; this defines them and makes the lock part of their types.

## Context

ADR 0099 puts a removal's check of Live use and the writes that create Live use under one
transaction-scoped advisory lock of the Workspace. The writes it lists are scheduling a Broadcast,
Publish, and saving a Segment or a Rule. The check side is uniform: every removal opens
`WithinWorkspaceLockTx` and refuses with a `liveuse.Error`.

The write side was a list in prose, and it missed writes:

- Making an Integration its Channel's default moves every send that names no Integration onto it.
- Changing an Integration's config can change the From its sends go out with, and so the Sending
  domain they use.

Both changes were made in a transaction without the lock. Suppose Integration Y is promoted while its deletion
runs:

1. The deletion reads Y as not the default and finds no Live use.
2. The promotion commits.
3. The deletion discards Y.

Y is left discarded and marked default. Its Channel has no usable default, and a live Broadcast holds. ADR 0099
rejected exactly this outcome ("No lock").

Nothing in the code told such a write from any other. `WithinWorkspaceLockTx` handed over the same `*scoped.Scoped`
as an unlocked transaction, so a reader of a Live use check, a removal, or a write that moves Live use could not
see whether the lock was held. The hot paths ADR 0099 leaves to a row lock (a Rule firing, an enrollment) relied
on the same convention.

## Decisions

- **A write moves Live use when, after it, live work uses a different row.** That covers ADR 0099's
  list and adds:
  - making an Integration the default of its Channel, on create or on update;
  - changing an Integration's config so that the From its sends go out with changes.
- **A write that arms Live use refuses a row already discarded.** Under the lock it reads the Integration its
  sends go through and the Sending domain of the From they use, the inverse of what a removal reads
  ([[0140-a-write-that-arms-live-use-refuses-a-row-already-discarded]]).
- **A Provider is asked before the lock is taken.** A save of an Integration asks its Provider
  what it needs (the account's capabilities, the selected options, the settings it warns about)
  before the transaction opens, so a slow Provider holds up no other write of the Workspace. Under
  the lock it compares what it asked about, the sender and its account's authorization, and is
  refused as a stale revision when either changed. A hook or callback is registered, inspected and
  released the same way, without the lock or a transaction: creating, editing, rotating the key of a
  sender and a Member's Register or Release ask first and save under the lock, where an SMS number
  is claimed. A save that does not commit takes the registration back: it releases the hook, or
  points the Provider back at the stored key of a sender that keeps it. A Provider changes only a
  hook that is at the URL it is asked about, so a hook another route holds stays. A process that
  dies between the call and the save leaves the Provider at the URL it was given: the Member's
  Register or Release repairs one at the stored key, but not one at the key of a rotation or a new
  sender that was never saved.
- **The Workspace lock is a type.**
  - The bus hands a scope type of its own, `*scoped.WorkspaceLocked`, only inside `WithinWorkspaceLockTx`.
  - Only that type is accepted by the readers of Live use, the unchecked removals behind a Live use check
    ([[0110-an-unchecked-operation-lives-where-only-a-use-case-can-import-it]]) and the writes that move Live
    use. They are listed in [`docs/architecture/lifecycles.md`](../architecture/lifecycles.md#workspace-lock).
  - A forgotten lock does not compile, and the list in prose becomes the set of signatures that take the type.
- **A row lock is a value.**
  - Locking a row on a hot path (`contactlock`, an Automation or a Rule locked `FOR UPDATE`) returns
    a value that stands for the locked row.
  - An enrollment and a Rule Action take that value, so ADR 0099's two locks are both held by the
    compiler.
- **A removal reads its row under the lock.** The deletion of an Integration takes the id, reads the row inside
  the locked transaction, and clears the default in the same statement that discards it.

## Considered Options

- **A list of functions in `easement.yml` that only a lock holder may call.** It matches names, not the
  transaction, so a function that opened its own unlocked transaction would pass.
- **Keep the prose list and add race tests.** A test covers the writes someone thought of. The missed
  Integration edit is one no test covered.
- **Lock every row a Live use check reads.** ADR 0099 already rejected this: a Sending domain is
  referenced by the domain of an address, not by a key.
