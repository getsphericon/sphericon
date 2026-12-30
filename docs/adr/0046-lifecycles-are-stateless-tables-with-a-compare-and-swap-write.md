# Lifecycles are `stateless` transition tables with a compare-and-swap write

Six entities moved through states that code changed with a bare `UpdateOneID(...).SetStatus(...)`, or with a
guard written at one call site and forgotten at the next. No transition table existed anywhere, so "which states
does a Broadcast have, and which moves are legal" was answered by reading every writer, and the writers
disagreed: a re-run of a Broadcast's plan after `sent` set it back to `sending`, an Enrollment's step could
overwrite `exited` with `completed`, and `restore` and `erase` of a Workspace were unconditional updates.

## Decisions

- **One library, one idiom: [`qmuntal/stateless`](https://github.com/qmuntal/stateless) with
  external storage** (`NewStateMachineWithExternalStorage`). Each lifecycle is a declared table
  (`Configure(...).Permit(...)`) in the module that owns it, and the table is the answer to
  "what exists". States and triggers are the ent enums, not strings.
- **The write is the compare-and-swap.** The storage `write` function is a conditional `UPDATE` whose `WHERE`
  names the state read; a miss fails the transition, so the database, not the process, decides a race. Exit
  actions run before the write and are not rolled back: they carry no side effects.
- **What is a machine is declared in the schema.** Every field that holds a state declares its form there, a
  machine or a one-way latch ([[0109-a-state-is-a-machine-or-a-latch-declared-in-the-schema]]), and a machine is
  named after the state it tracks, `<x>_state` or `<x>_at`
  ([[0243-a-machine-is-named-after-the-state-it-tracks]]). Among the machines are the Broadcast, the Enrollment,
  the Outbound message (its lease fence stays inside the write), the Workspace deletion cycle (restore only from
  pending deletion inside the window, erase only from pending deletion), a Workspace's suspension and an
  Automation's activity state. A setting a Member turns on and off with no move that depends on it, as
  `Integration.enabled`, is an attribute, not a machine. A table for an any-to-any machine is still the map of
  what exists.
- **One error.** `internal/kernel/lifecycle` is a thin constructor over `stateless`: it sets
  `OnUnhandledTrigger` and maps a compare-and-swap miss to the same `ErrInvalidTransition`. The error is never
  swallowed. A worker treats it as a stale event and finishes the job without a retry; an API handler answers
  with a 409. A table names the domain refusal that the error wraps beside the guard that stops the move, so a
  person reads why ([[0208-a-machines-table-names-its-refusals]]). The tables stay in their modules.
- **A rule keeps the table the only writer.** The `statemoment` analyzer reads the forms the schema declares and
  refuses a write of a machine's field outside its table, so a new machine is covered whatever its name.
- **Gaps are fixed upstream.** The library returns an untyped `fmt.Errorf` for an unpermitted
  trigger; a typed error goes to `stateless` as a pull request, not blocking, since
  `OnUnhandledTrigger` already replaces the behavior here. A pull request to another
  repository is opened only after review of the diff.

## Rejected

- **Hand-rolled `map[Status][]Status` tables.** They validate the edge but not the race, and each
  module would invent its own error mapping. The repository prefers a maintained library to a
  local helper.
- **`looplab/fsm`.** Its state lives in the machine instance, with string states; its README
  documents no external storage, so the compare-and-swap would sit in callbacks around an
  in-memory copy of the state.
- **An ast-grep rule that matches the column names** (`status`, `tracking_state`). We did this and dropped it: a
  new machine under another name was not covered until the rule was edited
  ([[0243-a-machine-is-named-after-the-state-it-tracks]]).

## Broadcast: where the table departs from the plain flow

- **Plan is also legal from `sending`.** The claim (`Send`) moves a Broadcast to `sending` before
  the plan job runs, and a held plan is retried from `sending`, so the table permits plan as a
  re-entry there (a re-plan converges on the same recipient rows). Plan is refused from `sent`,
  `failed` and `cancelled`, which is the regression this ADR set out to fix.
- **Cancel ends a Broadcast that is sending**, in the final `cancelled`
  ([[0150-a-sending-broadcast-is-cancelled-and-a-deactivated-automation-may-end-its-enrollments]]).
- **No revert: the claim and its job are one transaction.** `Send` and `Schedule` queue the send
  job on the same `*sql.Tx` as the claim (`events.Bus.EnqueueIn`, an insert-only river
  client over `database/sql`), so a job that cannot be queued rolls the claim back and a Broadcast
  is never left in `sending` with no job behind it. The table has no move back to `draft` except
  `unschedule`.
- **Queued jobs resume, they do not plan.** A job is queued with the claim (`Send` moves to `sending`,
  `Schedule` to `scheduled`) and becomes visible to a worker only once it commits, so the worker runs the
  sequence with the `resume` trigger, legal from `scheduled` and, as a convergent re-run, from `sending`, never
  from `draft`. An unschedule that lands after the job's `Due` check therefore cannot be undone by the plan: its
  compare-and-swap loses and the job ends as stale. `Due` stays as the cheap check of the usual case. A delayed
  job also carries the schedule that queued it, and `resume` is refused once the Broadcast has another, so a
  reschedule is not planned ahead of its new time.

## Enrollment: a side effect is fenced against an exit

A compare-and-swap decides who moves the row, not whether a mail or an HTTP call already left, so a step that
checked `active` and then sent could still send after an exit. The step runs its side effect (the Outbound send
of an email step, the POST of an HTTP step) under `automations.FenceOn`: a `SELECT ... FOR SHARE` of the
Enrollment's row, taken only while it is `active`, on a transaction of its own that does nothing else, held
until the effect returns. Every move out of `active` is an UPDATE of that row and waits for a share lock, so an
exit that arrives during the effect returns after it (the mail is ordered before the exit), and an exit
committed before the lock is seen under it (the effect never starts, the step ends as stale).

- The step's own compare-and-swap runs after the lock is released, so it cannot wait on itself. The outbound
  claim, lease and idempotency key are unchanged: the effect runs on the pool's other connections.
- The hold is as long as the effect: the job's context and the provider and HTTP client timeouts bound it. An
  exit waits that long at most.
- The fence is let go while a send waits for its slot under a Provider limit, and taken again after. An exit
  that lands during the wait goes through at once, and the send does not start
  ([[0409-the-connections-bucket-alone-sets-the-pace-of-a-send]]).
- It costs one extra `database/sql` connection per in-flight email or HTTP step. The ordinary tests ride one
  transaction on one connection, where a held lock would starve the effect's own queries, so they pass a no-op
  `Fencer`; the ordering tests use a database with real connections.
- Not fenced: tag steps (they send nothing; a tag applied just after an exit is a data change,
  not a message) and a `wait`.

## A Broadcast recipient has no state of its own

A Broadcast recipient is no machine: it has no status, no sent time and no error. It is the frozen audience
snapshot, pointing at its message (ADR 0015). The Outbound message is its one machine, and a recipient is
_pending_ while it has no message, or one that is still claimed.

A state of its own (`pending`, then `sent`, `skipped` or `failed`) we did and dropped: it duplicated the
Outbound message's, so every send was recorded twice, in two writes, and a crash between them left the two rows
disagreeing until a retry repaired them.

- **Every recipient ends with exactly one message.** A recipient that can never go out (its Contact
  has no address, or its last attempt failed) still ends with a Failed message, which Outbound send
  records when no attempt ever claimed the key. A live claim is not failed: it may still reach the
  provider, so the give-up waits out the lease and asks again.
- **A Broadcast's figures are derived, never stored.** Recipients, sent, skipped, failed and pending come from
  the recipient rows and their messages, opens and clicks from the stamps of the messages (ADR 0053), and
  unsubscribes from the recipient's timestamp, set once each. The figures are live while the Broadcast sends and
  cannot drift from the rows. Finalizing the Broadcast is the `sending` to `sent` move once no recipient is
  pending.

## Browser analytics: a submission owns its captured batch

The browser tracker owns a recoverable queue and at most one submitted batch, which is immutable.
Appending an Event changes the queue and leaves the request in flight alone. Completion removes only
that batch's members from the latest queue. The tracker keeps this in plain code, a queue, a `sending`
flag and an `AbortController`, and not in a state machine library: with two states and one request,
XState was 40% of the script a customer's site loads and declared nothing the flag does not.

A batch is the oldest Events that fit a `keepalive` request, whose body the browser limits to 64 KiB
along with the page's others in flight. A request over the limit fails as if the network were down, so
a batch of the whole queue would be retried without end. An Event too large for such a request is sent
alone and without `keepalive`.

A successful HTTP response means accepted; a final non-success response means refused. Both
remove the submitted batch under the existing delivery policy, including a final 400/422. A client
result without an HTTP response is unconfirmed and retains the queue. A resolved Promise is not
itself an acknowledgement. These are explicit submission outcomes, not three persistent tracker
statuses after it has moved on to the next batch.

Ky owns retries within the submission. Pagehide cancels the pending flush timer and requests an immediate flush;
it leaves an active submission running. The newest-100 storage bound still applies while a request is active,
and only queue payloads are persisted, so a new document starts a fresh delivery lifetime with the same Event
identities.
