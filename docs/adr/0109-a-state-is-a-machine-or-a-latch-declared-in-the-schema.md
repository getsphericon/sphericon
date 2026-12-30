# A state is a machine or a latch, declared in the schema

[[0046-lifecycles-are-stateless-tables-with-a-compare-and-swap-write]] makes every machine a `stateless` table
with a compare-and-swap write; this gives a one-way latch one form too, and has the schema say which form a
field takes.

## Context

ADR 0046 and review rule 7 decide per field whether a state is a machine, a latch or a plain attribute. The code
held that decision in three places, and none of them saw every field:

- **An ast-grep rule** matched columns named `status` and `tracking_state`. A bare write to any other state
  column passed it.
- **The `statemoment` analyzer** listed by hand the moments a background job moves.
- **`versioneddefinition`**, the lifecycle of the Automation and Rule definitions, was built on a row lock. It
  has the states and the enforced order of a machine, and the ast-grep rule exempted it by name.

The writes took five shapes, among them a latch written with no condition: `accepted_at` of an Invitation could
be set twice, and a reissue cleared it. The answers diverged as well: a refused transition answered 409, while a
Broadcast that is not a draft and a change that would leave a Workspace without an Owner answered 422, although
both refuse the request because of the subject's current state.

## Decisions

- **A state field takes one of two forms:**
  - A **machine** is the ADR 0046 `stateless` table with its compare-and-swap write. It is named after the state
    it tracks: an enum `<x>_state` or a moment `<x>_at`, never a bool
    ([[0243-a-machine-is-named-after-the-state-it-tracks]]).
  - A **latch** is a primitive in `internal/kernel/lifecycle`. It writes `SET <x>_at = … WHERE <x>_at
    IS NULL` (with the row's other conditions) and answers a miss with `ErrInvalidTransition`. A latch
    is never cleared. A reissued Invitation is a new Invitation, so an accepted one stays accepted.
- **`versioneddefinition` is a machine.**
  - Its owner's activity state and its versions' publication state are two machines, moved in one transaction
    fenced by the owner's revision. The owner keeps no pointer to a version (#2541).
- **An archived row is changed by an update conditioned on `archived_at IS NULL`.** A miss is the
  module's refusal "archived". A lock is taken only where Live use needs it (ADR 0108).
- **The schema declares the form.**
  - Each field in `ent/schema` that ends in `_at`, each `status` or `state` enum and each bool carries
    an annotation: `machine`, `latch`, or `attribute` with its reason (`is_default`, a moment that
    only records history).
  - The generation fails on such a field without an annotation.
  - One analyzer, `statemoment`, reads the declared forms and refuses any write to a `machine` or `latch` field
    except through the `lifecycle` primitives.
- **Review rule 15 separates 409 from 422 by cause:**
  - 409 (`Conflict`) means the subject's current state refuses the request: it is in use, in the wrong
    state, its key is taken, or it lost a race.
  - 422 means the input itself is refused, whatever the state.
  - A refused move of a machine answers with the refusal its table names
    ([[0208-a-machines-table-names-its-refusals]]).
  - A Broadcast that is not a draft and the last Owner's removal are a `Conflict`.

## Considered Options

- **Every latch a `stateless` machine.** A one-state move gains a table and nothing else. The latch
  primitive gives it the same compare-and-swap and the same error.
- **`versioneddefinition` on its row lock.** We did this and dropped it: the lock serialises the writers, but it
  is a second idiom the checks must exempt. A compare-and-swap on the status gives the same guarantee in the
  form every other machine has.
- **Name-based checks, extended.** Any list of column names misses the next column. The schema already
  describes every field, so it is where the form is stated.

## Consequences

- `lifecycle.ErrInvalidTransition` stays the one error of a refused move, for a latch as for a machine.
