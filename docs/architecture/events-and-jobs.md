# Events, jobs and Notices

[Architecture](../architecture.md) → Events, jobs and Notices

## Notices

**Notices (ADR 0105)**: every mail sphericon sends on its own behalf, through the System sender, is
a reaction to a domain event. A module or a use case that changes something a person must be told
of (a User's account, an Invitation, the Two-factor requirement, a suspension, an abuse warning, a
lost Join domain or Sending domain verification, a replaced or removed Tracking host, a disabled
Webhook endpoint) publishes its event in the transaction of the change
(`internal/infra/events` and the `<context>events` packages under it), and knows neither the recipients nor
the sender; a request that changes no state publishes with `events.Bus.Publish`: an account's
requests for a mailed link (a password reset, the verification link sent again, an email change,
a deletion link) are `users.Requests`, which take the address's mail budget and publish the same
work for every address (ADR 0031), and the `/ui` handlers only call them. Notice delivery
(`internal/domain/identity/noticedelivery`, a domain module of identity without a table) answers
the Notices an event calls for, who is told and what, read when the event is handled, a link minted
then; what happened in another context is worded from the facts its event carries, as they were
when it happened (a disabled Webhook endpoint's run of failures), and the Notices' consumer
(`internal/jobs/notices.go`) queues one send job per Notice, unique on the event and the address,
which calls Notice delivery to send it through the System sender: it judges a failed send, alerts
the operator and answers a `jobrun.Outcome` the worker only maps. Notice delivery also holds that
nothing about an erased Contact is sent (ADR 0021): it asks the Contacts, through an interface the
wiring fills, when it issues a Notice about one and again before it sends it. A change of a
Connection's sending is told only while it stands: it asks sending, through such an interface too,
when it issues the Notice, and sending records that the Owners were told in the transaction that queues
the send jobs (`noticedelivery.Module.Issue`), so that the end of a stop or
of a silence is published only for one they were told of (ADR 0327). A provider's silence is the one
change no write finds: a periodic job publishes it once it has lasted an hour. Do not mail a person anywhere else: publish the event and add its
Notice to Notice delivery.

The webhooks consumer's job hands an event to the Webhook endpoints in the scope of the envelope's
Workspace. They hold that nothing about an erased Contact leaves (ADR 0021): once an endpoint is
found that receives the event, they read the Contact it names, and keep no delivery for one that is
gone. A queued delivery answers a `jobrun.Outcome` the worker only maps.

## Transactional reactions

**Transactional reactions (ADR 0114)**: a publish first consumes a stable external fact's
identity, including a nonprojected fact, by a scoped digest in `event_receipts`. Synchronous
subscribers (`events.Subscriber`, registered by the wiring) join the publishing transaction
and call the domain owners; an error rolls back state, receipt and asynchronous work. The
event module imports no domain owner. `OnStored` remains after-commit and is not this seam.
A repeated external observation never runs mandatory writes again after a later reversal.
Transition reactions follow only a real state change, not every observation.

## Event history and replay

**Event history and replay (ADR 0116)**: the bus journals every accepted publication's metadata
in its transaction, independently of River retention. `EventJournalEntry` belongs to the bus;
its Workspace is optional for Instance facts, so the owner's operations explicitly scope their
reads and deletes. Only consumers with a `Replay` policy retain versioned anonymous job args,
initially message observations and Broadcast unsubscribe attribution. The original envelope,
personal source keys and arbitrary request ids are never copied. `Bus.Replay` selects one
supported consumer and a bounded recorded-time interval of one Workspace, validates versions and
scope and queues its normal jobs atomically, under the Workspace's key-share lock, refusing one
deleted or erased; it never publishes or runs mandatory subscribers. An operator names the
Workspace by its id (`sphericon events list` and `replay`): the command line
(`internal/commandline`) resolves it through `workspaces` once and hands the bus the Workspace, since
the bus touches a Workspace row only to lock it; it reads the Instance's own facts only when
`--instance` is given, never for an empty id. History
has no automatic expiry. Contact Erasure preserves anonymous report inputs; Workspace erasure
drains its history in batches, then fences publication and replay's `FOR KEY SHARE` locks with
the Workspace's `FOR UPDATE` row lock
while purging any final history and jobs and committing the tombstone.

## Transactions of the bus

A transaction's callback gets the scope, or the client where there is none, and nothing else. What it
publishes and queues goes through the bus with that scope or client: `PublishIn` (`PublishManyIn` for
several Events), `RecordAuditIn`, and `EnqueueIn`, `EnqueueNewIn` (tells whether the job was new),
`EnqueueNowIn` (runs now), `EnqueueManyIn` and `UnfinishedIn`. Each refuses a client outside a
transaction of the bus (`events.ErrNotInBusTx`) and stores nothing. Each opener is there for a
guarantee of its own:

- `WithinTx`: a plain transaction, over the client;
- `WithinScopedTx`: over a Workspace's scope; an intake runs in it too;
- `WithinWorkspaceLockTx`: holding the Workspace's lock ([lifecycles](lifecycles.md#workspace-lock));
- `WithinDestinationLockTx`: holding the locks of the Destinations (ADR 0178);
- `TryWithinWorkspaceLockTx`: the lock that does not wait (ADR 0169), a function over the raw client;
- `WithinSnapshotTx`: read-only, one snapshot (ADR 0064); nothing is published or queued in it;
- `WithinOneEntryTx`: one Audit entry for one action;
- `WithinWorkspaceLockOneEntryTx`: one Audit entry for one action, holding the Workspace's lock;
- `WithinHandOverTx`: a hand-over between two Workspaces;
- `WithinWorkspacePurgeTx`: the last transaction of a Workspace's erase, the only one
  `PurgeWorkspaceJobsIn` works in;
- `WithinAuditTx`: the one the audited scope opens for its writes.

## Async jobs

**Async**: one queue, river, for jobs and domain events alike (ADR 0101,
[event flow](../design/domain-events.md)). `events.Bus` publishes an event inside the transaction of
the state change: it writes the Event row (a repeated Workspace-scoped `source_id` publishes nothing) and
inserts one job per consumer whose filter wants the envelope (`events.Consumer`, registered in
`internal/app`: `jobs.EventConsumers` and the Edition's, `app.EditionGrant`). A producer never names a
consumer; a new consumer is an args type (embedding `events.EventJob` when the whole envelope
is needed), a worker and a registry
entry, its jobs in the `events` queue. Anonymous report jobs carry only Workspace, delivery reference,
measurement kind and observation time and survive Contact Erasure (ADRs 0113 and 0115); full
personal envelopes keep their purge rules. An Order job keeps the validated financial fields
and an opaque ordering key for the completion, named refund or individual source Event. For a completion originally linked to a Contact, the job uses
the stored Event row to recover that Contact while it exists. Once erased, the pending Order
still contributes revenue without a Contact or credit (ADR 0064). Its job correlates on the
internal Event ID, since a request ID may hold client-supplied text. Other event jobs run in
the chain of their envelope (`events.JobChain`), so what they publish is caused by that event.
`internal/jobs` uses river (Postgres-backed queue, `database/sql` driver, polling). A job that must
exist iff a state change commits is queued in that transaction with
`events.Bus.EnqueueIn` (a Broadcast's claim and its send job); never claim first and
enqueue after, with a best-effort undo. River keeps a job's args after it ran (a day once
completed, 30 days once discarded) and a waiting one still runs, so every job of a Workspace names
it at the top-level args field `workspaceId`: its args embed `jobkind.Workspace`, or, for an event
job, the envelope carries it. A job of the Instance (a periodic sweep, a Notice to a User) names
none. The erase of a deleted Workspace deletes every job that names it, any kind, queue or state but
running, in its last transaction (`events.Bus.PurgeWorkspaceJobsIn`). The job
runner keeps both ends: every insert refuses a job of a Workspace whose Workspace is 0
(`jobs.BaseConfig`), and a job of an erased Workspace is cancelled before its worker runs
(`jobs.WorkerConfig`), so no consumer writes into a Workspace that is gone.

**One list of jobs**: `jobs.Registrations` is every job the runner works, built from `jobs.Deps`;
the composition root appends the Instance's ticks and the Edition's jobs (`app.EditionParts.Jobs`)
and hands the whole list out as `app.JobRegistrations`. A job is added to that list and nowhere
else: the worker client adds each worker with `river.AddWorker`, and the test harness works the
same list through river's test executor, over the raw worker of each registration. A
`jobextension.Registration` (`internal/jobs/jobextension`) is made with `OfWorkspace`, whose args must name their Workspace (by
embedding `jobkind.Workspace` or, for an event job, the envelope), which the compiler checks, with
`OfInstance` for a job no Workspace owns, or with `Scheduled` for a periodic job and its schedule.
The test executor's client holds every worker, so river refuses a job of an unknown kind queued
from within a job.
