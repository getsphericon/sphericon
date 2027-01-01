# Edition

[Architecture](../architecture.md) → Edition

## What a program adds to the core

An **Edition** is a Go module of its own, outside this repository, at the import path
`github.com/getsphericon/sphericon/ee` (ADR 0400). The core names no Edition (ADR 0393): a program hands
the command line a `commands.Edition`, and `cmd/sphericon` hands it the zero value, which adds nothing.

`commands.Edition` holds the `app.Edition`, the names of the Edition's own variables, the doctor's line on
the License key and the Edition's commands. The `app.Edition` registers its services in the core's container
and overrides the two values the core reads:

- `app.EditionGrant` is what is switched on: the License features in effect, when the key lapsed, the ent
  hooks, the event consumers. It is read before any module is built.
- `app.EditionParts` is what the Edition fills over the core's modules: the Audit log, the Condition's event
  sets, the Staff console's sections, the service endpoints, the jobs and the frontend it built.

The defaults add nothing, and the core alone refuses the `saas` Mode, except in a developer's own
build (`Config.IsDevBuild`), which gets the `staff` feature so that the dev stack runs `saas` (ADR 0060). The core serves an Edition's part over an
interface of its own (`auditlog.Reader`, which `auditlog.Log` serves the Audit log over and refuses as
unlicensed without it).

The core's tests build with no Edition: `testhelper.Setup` grants the `staff` feature the `saas` Mode needs and
no part (`WithoutLicense()` grants nothing), and a test of an operation reads the Audit entries it published
with `env.AuditEntries`.

The tables only an Edition writes (`audit_entries`, `usages`, `service_credentials`) are declared in
`ent/schema` and migrated here. Their owners in `tools/analyzers/entityaccess` are packages of the Edition.

## Audit capture

An Audit entry is an event that is not Projected (`events.Projected`): it has no Event row, automations skip
it, and a Webhook endpoint receives it only when it names `audit.entry`. The core publishes it, and an
Edition's consumer stores it. The Workspace erase (`internal/usecase/workspacedeletion`) deletes a deleted
Workspace's entries directly (ADR 0110).

An explicit entry, one no audited write produces (a Workspace setting, a login, a membership change), is
recorded one way: `Bus.RecordAuditIn` inside the transaction of the change (`bus.WithinTx`, or
`bus.WithinScopedTx` with the scope's `Actor()` when there is a scope), given that transaction's client or
scope; `events.ExplicitAuditActions` lists its actions. An action is an `auditaction.Action`, declared in
`typespec/core/audit.tsp`, and each surface's `AuditAction` enum is mapped from it value by value. Many
of them have no scope to take the actor from (a User's action goes to each of their Workspaces, a suspension
names its Staff actor), so the scoped client has no recorder of its own.

**Audit capture in the scoped client (ADR 0022):** a `*scoped.Scoped` carries its actor
(`s.As(actor, opener)`, set at the construction points: `Accounts.Scope` user,
`HandleBearerAuth` api_token, collect/SES/consent/bootstrap `events.Ingest`; `bus.Act` for
system). An entity opts in with `schema.Audited{Action, NameField}` (fields: `.Sensitive()` or `schema.Sensitive{}`);
its generated wrappers then run in their own transaction, or join the one the scope is bound
to (`WithinScopedTx` keeps the actor), and publish the entry. Ingest and actor-less scopes take
the plain path. Upserts of an audited entity must be `DoNothing`. Add the annotation, nothing
per handler.
