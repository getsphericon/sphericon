---
status: accepted
build: done
---

# Every transaction is ent's, and carries what the application needs

> Amends [[0107-a-domain-module-checks-every-input-to-its-writes]]: a hook that moves another
> module's log has no guard. It records the change in any transaction and refuses it outside one.

## Context

River inserts an Event's jobs with `InsertTx(ctx, *sql.Tx, ...)`, and a generated `ent.Tx` did not
hand out its `*sql.Tx`. So the events bus opened the `*sql.Tx` itself and bound a client of its own
to it, through a driver with a no-op nested transaction. Four things grew on that driver:

- the work a transaction does right before it commits (the Contacts peak count, through a template's
  `Client.BeforeCommit`);
- a marker telling the savepoint template that a client runs in a transaction;
- the way `PublishIn` finds the transaction's publisher;
- two ent clients, one with hooks for the bus's transactions and one with guards for everything else.

ent's own transaction covers the same ground. `Tx.Underlying` (ent/ent#4549, carried by the fork until
an ent release has it) hands out the transaction River needs. `Tx.OnCommit` runs code around the
commit. ent points to decorating `dialect.Driver` for what a transaction carries beyond its own
(ent/ent#3583).

## Decisions

- **One ent client in the application, and every transaction is its `client.Tx`.** The events bus opens
  the same `client.Tx` as any other caller.
- **The application's driver decorates ent's** (`internal/infra/db.Driver`). Its transaction
  (`db.Tx`) runs work registered under a key once, right before the commit (`BeforeCommit`). A failure
  of that work rolls the transaction back. The transaction also holds values bound to it (`Bind`,
  `Bound`). A savepoint that is rolled back takes back the work registered and the values bound since it
  began, as it takes back the writes (`Tx.Mark`). The package knows no module.
- **A hook that moves another module's log records the change in whatever transaction it runs in, and
  refuses it outside one** (`ErrNeedsTransaction`, through the mutation's `Tx()`). The Workspace and
  User feeds, the Tracking host log and the Usage peak are such hooks. The invariant is that the log
  moves with the change, not that the change goes through the bus.
- **The bus binds its publisher to the transaction under the bus itself.** `PublishIn` and its
  siblings find it with `Bound`, so a plain `client.Tx` and another bus's transaction are both
  `events.ErrNotInBusTx`. River gets the `*sql.Tx` through `Underlying`. The bus runs what follows a
  commit from a `Tx.OnCommit` hook.
- **A test injects a fault on its own client** (`env.DB.Use`), whose transactions the bus opens. The
  bus has no hooks of its own.

## Considered Options

- **A registry keyed by the transaction.** It is global state, its entries need removing, and a miss
  can be a forgotten removal as well as a client outside a bus transaction.
- **The transaction in the context** (`ent.NewTxContext`). ADR 0017 keeps such state out of the
  context: a caller cannot see what an operation depends on.
- **The bus's own driver over a `*sql.Tx` it opens**, as before. It doubles what ent's `Tx` does,
  and it needs the guards, the marker and the template that this decision removes.

## Consequences

- `entclient` builds one client, and a recorded log is one hook, not a hook and a guard.
- A module that opens `client.Tx` itself (staff members, API token exchange, the throttle) may move a
  recorded log in it.
- The Contacts peak counts in any transaction.
- `ent/template` loses `precommit.tmpl` and the savepoint marker. `underlying.tmpl` gives `Client` and
  `Scoped` the transaction they run in, as ent's `Tx.Underlying` gives it from the `Tx`.
