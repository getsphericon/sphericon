# Backend wiring and API surfaces

[Architecture](../architecture.md) → Backend wiring and API surfaces

## Dependency injection

**DI**: `samber/do` container, the one composition root. `internal/app/container.go`
`Container(cfg)` registers every singleton (the clock, the pools, the ent client, the senders,
the domain modules, the surfaces' `Deps`, the handlers) as a lazy provider in a `do.Package`;
a provider takes what it needs with `do.MustInvoke` while it builds and keeps no injector for a
later lookup (a deferred lookup hides a cycle from the container, fails once the order of
building changes and undoes the shutdown order). The modules `/ui` and `/api` both call are
one `surface.Shared` (`internal/api/surface`), which both surfaces' `Deps` embed and one provider builds,
so a module both call is added there once. The server (`app.New`), the commands
(`app.NewCommandApp`) and the test harness (`testhelper.Setup`) all build from it, the harness
replacing only the seams `Container` names (`do.Override`) and setting the rest through the
config. An Edition's own singletons are providers a program adds with
`app.WithEdition` (ADR 0393). A new dependency of the core is a provider in `container.go`, never a constructor call in a handler, the
server package, the job client (`jobs.NewClient` takes its modules in `jobs.Deps`) or the
harness. No domain module or handler sees the container: `samber/do` is
imported by `internal/app`, the test harness and the end-to-end environment
(`e2e/env.go`, which writes the Edition it passes) only. The app also reports container shutdown
failures. Easement refuses container imports in the core or a surface.

## HTTP routing

**HTTP**: `internal/server/server.go` `NewPublicRoutes` mounts the five public ogen servers (the sixth,
`/service`, is served by `NewInternal` on the internal listener, which also always serves the
edge's on-demand TLS `GET /tls/ask`, core, ADR 0038, from `internal/api/tlsask`) and the
public endpoints (the tracked links of `internal/api/tracking`, the Ingest hook of
`internal/api/hooks`, the Event sources' intake of `internal/api/sources`, ADR 0236, whose handlers the container builds) onto a stdlib `http.ServeMux`.
`New` wraps those routes with middleware (recoverer, requestID, timeout, CORS). The site returns `application/json` with form-ready
`fields` and an optional `form` message (ADR 0332). The external API and the independent
Problem Details surfaces return RFC 9457 `application/problem+json`.

## Surfaces of a request

`internal/server/surface.go` names what a request is for, by its path, in one closed enum (`Surface`):
a surface the server mounts, or `SurfaceApp`, anything else. A new surface is added there: a member
and its path in `SurfaceOf`. The lint (`closedenum`, review rule 19) then names each policy that has
to say what it does with it: CORS, the cross-origin guard, the rendering of a failure, the timeout's
answer, the language (ADR 0381) and the access log's level.

The Tracking host gate, the hosts of the Instance's own (`restrictedhosts.go`), the schema guard and
the body caps are not switches over it, nor is the access log's leaving the probes out, and neither are the rate limiter (`internal/infra/ratelimit`)
and the redaction of a logged path (`internal/infra/logging`): decide what each does with a new
surface by hand.

## Intake record

What is recorded of a call to `/collect` or `POST /events` is decided in `internal/api/intakerecord`
(ADR 0111, ADR 0260): the one table of the operations that take Events or an Identify, each item's
outcome and reason for Live Events, and the count of the Events of a call that nothing read.
`internal/server` only attaches it: `Recorder.Observe` as the ogen middleware of the two surfaces,
`Recorder.Undecoded` from each surface's `NewError` (a body ogen could not decode) and
`Unrouted.Refused` for a request refused before the router, whose operation the contract's router
finds. The Event sources have no contract and record their own deliveries
(`internal/domain/contacts/eventsourceintake`). Only the intake record and the Contacts context may call
`eventintake.Unread` (`easement.yml`). A server middleware that reads a whole body hands it on with
`intakerecord.ReadBody`, so the Events of a call a surface then cannot decode are still counted.

## API surfaces

**Six API surfaces**, each with its own TypeSpec spec, ogen server, handler package,
and auth scheme:

- `/ui/*` — frontend SPA API. Auth: **JWT cookie** (issued by the `login` operation through `auth.Sessions`, ADR 0020). Handlers in `internal/api/site`.
- `/api/*` — external/public API; the path names no version: a request names it in the `Sphericon-Version`
  header and a credential (an API token, an Agent connection) and a Webhook endpoint pin the version they were
  created at (ADR 0222, `internal/vocabulary/apiversion`, `internal/server/api_version.go`). An operation the contract marks `#deprecated` names its days with `@sunset`
  and answers `Deprecation` (RFC 9745) and `Sunset` (RFC 8594) headers (`internal/server/deprecation.go`).
  Auth: **Bearer api-token** (workspace-scoped). Handlers in `internal/api/external`. `/mcp` dispatches to it
  without the header, so a tool call is answered at the pin of its Agent connection (ADR 0222).
  Every operation names the scopes a token needs in `external.ExternalOperationScopes`, generated from the
  `@requiresScopes(#[ApiTokenScope.…])` on each TypeSpec operation and checked by
  `ExternalSecurityHandler.HandleBearerAuth` before the handler runs (ADR 0061): a missing declaration fails
  `tsp compile`, no entry = refused to all, a valid token without a scope = 403, and 401 only for a missing,
  invalid, revoked or expired token. No handler checks a scope; /mcp inherits the check, as each tool call is
  dispatched to /api with the caller's token.
- `/collect/*` — tracking ingestion from customer sites. Auth: **x-collect-key** header. Handlers in `internal/api/collect`.
- `/forms/*` — the On-site forms a customer site shows and submits. Auth: the **collect key**, a field of each request. Handlers in `internal/api/forms`.
- `/ui-staff/*` — platform staff (the **Staff member**, ADR 0026, ADR 0063), on every Instance in both Modes and
  without a License key. Auth: its own **JWT cookie** (`STAFF_JWT`, `SPHERICON_STAFF_JWT_SECRET`) after password
  plus mandatory TOTP; without the secret the Staff sign-in is off and the whole prefix answers 404 (the `staff`
  license and the `saas` Mode refuse to start without it). The contract is `typespec/staff` (sign-in, me, the Sign-up items), with handlers and security
  handler in `internal/api/staff` over the Staff member module `internal/domain/identity/staffmembers` (store, login adapter,
  sessions, `Current`) and the Sign-up items module `internal/domain/identity/signupitems` (ADR 0062, ADR 0407), whose anonymous read
  `/ui` serves for the forms that set up an account. An Edition's
  sections share the prefix and the cookie under a contract of their own: `server.NewStaffAPI` mounts the core
  ogen server with the Edition's handler as its not-found handler, so each contract routes its own paths, and
  without an Edition those paths answer 404.
- `/service/*` — an Edition's service endpoints, called by a platform service with a **Service credential**
  (ADR 0026). Served **only by the internal listener** (`SPHERICON_INTERNAL_ADDR`, opt-in, ADR 0018 style;
  `NewInternal` mounts `/service` only when an Edition brings it and always serves the core `GET /tls/ask`): the
  public mux answers 404 for it.

## Sign-in

**Sign-in sequence**: `internal/domain/identity/login` (ADR 0020) is the one core module for the password and
second steps and for `Prove` (the password check behind second-factor and profile actions):
address normalization, the throttle consulted first (ADR 0025), the decoy hash, the verification
gate (ADR 0030), failure counting and the challenge. It holds no database client; an adapter
supplies the `Store`, `Throttle`, challenge `Parse`/`Verify`, and a surface issues the session.
`internal/domain/identity/userlogin` (the User's Login: the Users, their Second factors and Passkeys, the
verification gate, the challenge and the `user.login` entry of each step that signs a User in) and `internal/domain/identity/staffmembers` (`login.go`, the second adapter, ADR 0026) are
the two adapters,
both in identity: add sign-in rules in the module, not in a handler, which only turns the outcome into a
session. User deletion
(`internal/usecase/userdeletion`) proves the password through the same module's `Prove`, over the
Users' throttle and the same hasher, and counts a wrong Second factor code with `CountFailure`. The throttle is
`throttle.Attempts.For(kind)` (`internal/infra/throttle`), a `Counter` bound to one `Kind` (`KindLogin`, `KindStaffLogin`),
which satisfies `login.Throttle`. Handlers switch on the per-step outcomes (`login.Outcome`,
`login.SecondOutcome`).

## Sign-up

**Sign-up sequence**: `signup.Registration.SignUp` (ADR 0030, 0031, 0237; the Sign-up, a domain module of
identity without a table, `internal/domain/identity/signup`, ADR 0102, which also holds every other
step that makes a User Verified, and the naming of a first Organization, which makes the first Workspace) is the one place of a Sign-up with a password, shaped
like `login`: first whether sign-up is open (`signupswitch.Module.OpenIn`, an identity module the Instance states
change through, as the default Send cap; a closed one is `ErrSignupClosed` before anything reads the
form or the address, and the transaction that creates the User asks again), then the form, then the same work for every address (a mail budget slot, the hash, the
lookup, one write and exactly one published event, ADR 0105) so a Taken address is not learnable, the recovery
from a race on the unique email, the replaced password of an Unverified User, and the Sign-up
browser's value (`users.Links.SignUpBrowser`, derived from the stored password hash, which a sign-in stopped by
the verification gate gives too and `users.Links.Verification` checks, ADR 0358). The Sign-up items' answers (ADR 0062) are checked with the form, before
any work, by the Consent records module `signup.NewRegistration` takes (`consentrecords.Module.Check`): a required acceptance not
ticked, an item not in effect or a stale version is a field of the same refusal, and the Consent
records are written by `users` in the transaction that creates the User (or replaces an Unverified
User's password; a Verified User gets none). The wiring gives it the budget
(`throttle.Attempts.For(KindSignUp)`, the seam to the infrastructure's throttle), the verification
gate in `signup.SignUpConfig`. The enrollment passed to `signup.NewRegistration` checks whether a
new User owes the Sign-up survey. The `/ui` handler turns the result into the answer and the cookie. The
profile rules of a User (a blank name, the password rule, the proof of the current password and
whether the session is issued again) are `users.Module.ChangeProfile`, which takes the login module's
`Prove` as a seam.

## Resource mapping

**Resource DTOs come from goverter, not from struct literals (review rule 1, analyzer `handmapper`).** Add a method to the surface's
`Converter` (`internal/api/{site,external,staff}/resources`) with
`goverter:map` / `extend` helpers, and attach in the handler only what the mapper cannot see
(marked `goverter:ignore` with the reason). A resource `/ui` and `/api` both answer is built once
below them (ADR 0111): the Integration's `integrations.View`, the Segment preview of `segments`,
the Workspace summary of the Workspace view (`workspaceview`); each surface maps the same values into
its own contract. What one contract shows and the other does not is a separate operation, so the
other never pays for it: `/ui` calls `broadcasts.Views` (a Broadcast's figures, Progress and lint)
and `emailtemplates.Views` (the lint of a save), `/api` the modules, which answer the row. Hand-built
values are limited to response wrappers (`*ListOK`, `*Headers`) and aggregates with no single source
(setup checklist, lint findings, the integration config `oneOf`).

## Authentication context

Auth security handlers live in `internal/api/auth/auth.go`. External requests carry a
`*TokenAuth` (scopes + the Workspace's `*ent.Scoped`) in context — query through
`auth.TokenScoped(ctx)` (see [Workspace scoping](workspace-scoping.md)).

## Error mapping

The answer of every refusal and failure on every surface (ADR 0103) is decided once in
`internal/api/problem`, beside the security handlers: it is the surfaces' shared code, imported by
the surfaces, the Ingest hook (`internal/api/hooks`), the Event sources' intake (`internal/api/sources`) and `internal/server` only. A core package returns its refusal and never
imports it (easement component `api-problem`).
