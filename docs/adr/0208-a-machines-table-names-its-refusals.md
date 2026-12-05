---
status: accepted
build: done
---

# A machine's table names its refusals

> Amends the "One error" decision of
> [[0046-lifecycles-are-stateless-tables-with-a-compare-and-swap-write]], and applies the 409 of
> review rule 15 in [[0109-a-state-is-a-machine-or-a-latch-declared-in-the-schema]] to every state
> refusal.

## Context

ADR 0046 made the transition table the answer to "which moves are legal" and gave every refused
move one error, `ErrInvalidTransition`. That error says a move was refused, never why. A user who
publishes an archived Automation, reverts a Rule with no draft or confirms a stale second-factor
enrollment needs the reason. So the modules worked it out themselves, in four ways:

- **Checking first:** a module tested the state before firing, repeating the table's guards in
  its own words (`versioneddefinition`, `secondfactors`, the sending, tracking and join domains,
  staff enrolment). The table and the check could drift apart, and the table's answer was never
  heard.
- **Translating after:** a module fired, then read the row again to guess which reason the bare
  error stood for (a Broadcast's arm, Unschedule and Cancel; a Workspace's restore).
- **Asking `CanFireCtx`:** a module asked the machine first and named the refusal itself (a
  Broadcast's plan, an Automation's `isActive`).
- **Nothing:** the user got a bare 409 (a Contact import's mapping and run once it has started,
  a second-factor confirmation with a stale enrollment).

The statuses drifted the same way. Rule 15 makes a state refusal a 409 and an input refusal a 422,
yet "nothing to publish" and "nothing to revert" answered 422.

A table that decides a move should also say why it refuses one. That was 0046's own intent: the
table is the only map of the lifecycle.

## Decisions

- **A refusal is written as a guard, beside its condition.** `lifecycle.Refusing(m)` gives the
  machine guards of the form `Unless(refused, refusal)`. A trigger that no move of the state takes
  fails with the refusal of the first `Unless` guard that failed, in the order the table declares
  them.
- **A state names the refusal of a trigger it has no move for.** Most refusals are the state's
  own: an import that started takes no mapping, a pending enrollment verifies nothing. The state
  declares the trigger as an `Ignore` with the guard `Refuse(refusal)`, which never holds. The
  trigger is refused, not ignored, and `CanFireCtx` reports it refused. A trigger a state does not
  declare at all stays a bare `ErrInvalidTransition`.
- **The refusal is wrapped with `ErrInvalidTransition`.** A surface answers the module's refusal by
  its kind (rule 15), and a worker that matches `ErrInvalidTransition` still sees a stale event.
- **Plain guards pick a branch; they refuse nothing.** A guard that only chooses between moves of
  one trigger (an `Ignore` of an object already where the move would take it) stays a plain guard.
  A trigger refused on plain guards alone, and a compare-and-swap miss, stay a bare
  `ErrInvalidTransition`, which means a lost race.
- **A module checks nothing the table decides.** Some work has to run between the decision and
  the write: a lock-held check of the definition, or a merge. A module that runs such work fires
  the table first over a write that stores nothing. That dry run names the refusal, or reports
  that the move writes nothing. `CanFireCtx` cannot tell an `Ignore` from a move.
- **The dry run is one kernel helper.** `lifecycle.Decide` fires a table over a write that stores
  nothing. It names the refusal, or reports whether the move writes, which `CanFireCtx` cannot.
- **An editor's stale revision is a refusal of the table.** The compare-and-swap fences the
  revision anyway; the guard names that refusal (ADR 0119) before the write is tried.
- **A state refusal is a 409** (`validation.Conflict`), per rule 15. A refusal of the input alone
  stays a 422.

## Considered Options

- **Keep one error and let each module name the refusal.** This is what produced the four
  patterns above, and the conditions repeated outside the table.
- **Guard descriptions.** stateless passes the unmet guards to `OnUnhandledTrigger` as
  descriptions taken from function names. A closure's name cannot carry an error.
- **Effects in guards** (a definition's lock-held check as a guard). Guards run on every
  evaluation, all of them, including those of moves that are not taken. A database fault in a
  guard would read as a refusal. Guards stay pure conditions over the loaded state.

## Consequences

- The pilot is `versioneddefinition`:
  - Its table names NotFound, Archived, RevisionChanged, NothingToPublish and NothingToRevert, in
    that order.
  - Edit, Publish and Archive decide by a dry run before `Merge`, `Publishable` and `Archivable`.
  - The pre-checks of each move are gone.
  - Nothing to publish and nothing to revert answer 409.
- The other machines follow, one module at a time:
  - Contact imports and second factors first, since they answer a bare 409 today:
    - An import's table names the run before a mapping is saved, and a mapping or a run once it
      started.
    - A factor's table names a confirmation with no pending enrollment, of a stale one, or with a
      factor already active, the steps that need an active factor, and a reset with nothing to
      clear. That last one moves from 422 to 409, still listed under the member field.
    - An import checks its mapping and the Member's rights before the table, and the table
      refuses a started import after them. Rule 15 makes a refusal of the input a 422 whatever
      the subject's state, so a started import with a bad mapping hears the 422 first.
    - Confirm, Verify and Disable decide by a dry run before they match a code against the
      factor's secret.
    - The TOTP step is no longer a guard. The code is matched past the last accepted step, and the
      compare-and-swap on that step fences a race.
  - Then Broadcasts:
    - The table is built over the row the move reads, so its guards see the archived mark and
      the revision.
    - It names a claim of an archived Broadcast, of one past draft and scheduled, and of a stale
      revision, in that order. It also names an unschedule of one not scheduled and a cancel of
      one not sending.
    - `arm`, Unschedule and Cancel no longer translate a bare refusal after the move. A lost race
      among them is a bare 409.
    - The plan decides by a dry run instead of `CanFireCtx`.
    - "Not sendable" and "not scheduled" answer 409.
    - A claim reads the row under a lock, so an edit waits for it and a stale revision is named,
      not lost as a race.
  - Then the Workspace restore, the domains and staff enrolment:
    - The deletion cycle is built over the Workspace as read. It names a restore past the window,
      or of an erased Workspace, as `ErrNotRestorable`, which moves from the Workspace view into
      the module. The view no longer translates a bare refusal.
    - A restore reads the row under a lock, so an erase that runs meanwhile waits or is read as
      erased, and its refusal is named.
    - A delete of a Workspace already deleted is an `Ignore`, and records nothing.
    - A Join domain verified here, a Sending domain that is not verified, and a Tracking domain
      that a check finds where it is are `Ignore`s of their tables. Verify and Recheck of a Join
      domain and the check of a Tracking domain decide by a dry run before their lookups. A
      selector edit fires the DKIM table and makes a plain edit only when it moves nothing.
    - A Staff member's accepted code is one trigger. It confirms a pending enrolment and records
      its step on a confirmed one.
    - Their other branches stay. A Tracking domain's `Set` and `Remove` choose between a role move
      and a delete, which is no move.
  - A machine that only workers fire needs nothing: a worker skips any refusal.
- A machine built with `Refusing` is fired once. A guard that fails while a sibling move takes the
  trigger still records its refusal, and the record is read only for a trigger no move takes.
