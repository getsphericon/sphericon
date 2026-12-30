# Every entry point is a driver that calls one operation of the core

[[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]] and
[[0104-a-use-case-has-one-call-contract]] say what a driver may call; this says what a driver is and how much it
may call.

## Context

Review rule 5 said a driver "only receives input, calls a domain module or a use case and returns the result".
Nothing checked how much a driver calls, and some code that receives input was not under the driver rules at
all:

- **Handlers that composed an operation.** About 30 handler functions of `/site` and `/api` called two or more
  modules of the core. Some of them held a rule a surface should not hold: User deletion called the Login
  throttle, the deletion link and the Second factor from its handler, and the Audit log page was written three
  times, with its License check in each copy.
- **Drivers outside the driver rules.** The tracking and hooks handlers sat in the wiring, which holds the raw
  client, and opened transactions and published events themselves. Nothing checked the CLI, whose operations
  lived in the wiring with raw lookups of their own.
- **Rules in the runner.** The Broadcast worker decided when to give up and what a stale transition means.
- **Writers in the domain tier.** The CLI's reports were functions of domain modules that wrote to a writer they
  were given.
- **One resource built twice.** `/site` and `/api` shared 87 calls into the core and differed in how they built
  the same resource (an Integration, a Workspace, a Segment preview).

The obvious uniform rule is "a driver calls only use cases". Its count speaks against it: about 310 handler
functions of `/site` and `/api` call one module once. A use case for each would only forward the call.

## Decisions

- **A driver is any code that receives input from outside the program:** an HTTP handler wherever
  it is mounted, an MCP tool, a CLI command, a river worker and an event consumer. The wiring builds
  the program and handles no input.
  - The API surfaces and the tracking, hooks and TLS-ask handlers are packages under `internal/api`.
    `internal/server` keeps the router and the middleware.
  - The CLI's operations are the driver package `internal/commandline`, and `cmd/` only starts the program.
  - The workers, consumers and schedules are the job runner's, `internal/jobs`. An Edition's drivers keep the
    same rules.
  - The use cases a driver needs come from the container, not from the router.
- **A driver function calls one operation of the core.** An operation is a call into a domain
  module or a use case that takes a `context.Context`. Reading the actor, the scope middleware
  builds, and mapping to and from the contract are not operations.
  - A driver function that needs a second call holds an operation of the core. That operation moves into the
    module that owns its rule, or into a use case when no module can own it
    ([[0112-an-operation-belongs-to-the-module-that-owns-its-subject]]).
  - The analyzer `driverops` (`tools/analyzers`, review rule 5) checks every driver package.
- **The use case tier stays open.** A driver calls a domain module's operation directly when one module holds
  it, and a use case only when none can (ADR 0112). A closed tier would add a forwarding method for each of
  about 310 handler functions, with nothing behind it.
- **What a driver would compose is an operation of the core:**
  - User deletion is a use case, and the sign-in through a Sign-in provider an operation of `signup`. The
    sign-in returns what happened (signed in, a Second factor is due, a Pending sign-up), and the driver turns
    it into a cookie or a redirect.
  - A refusal without a License is a refusal of the shared taxonomy that `problem` maps once (review rule 15).
  - `outboundmessages` decides whether the System sender may send a Test send. The System sender's cap is a
    refusal with a wait, which `problem` maps.
  - `suspension` requires the reason, and `apitokens` performs a token's bootstrap.
  - The Broadcast worker hands the attempt to `broadcasts`, which decides on a retry or giving up: the job
    runner holds no domain rule ([[0107-a-domain-module-checks-every-input-to-its-writes]]).
  - An opt-out ends what it ends of an Automation in its own transaction, while its attribution to a Broadcast
    follows the accepted opt-out through one consumer after the commit, for every Channel
    ([[0115-broadcast-unsubscribe-attribution-follows-the-fact-and-survives-erasure]]).
- **A resource is built once below the contracts.** The Integration view and the Segment preview are operations
  of the core, and `/site` and `/api` map the same values. Each surface owns its contract whole: its operations
  and its transport models, even those whose fields coincide with another's
  ([[0331-each-surface-owns-its-transport-contract]]).
- **The Workspace view is one use case** (`workspaceview`): the operations of the Workspace screens, each
  answering with the Workspace summary as the caller sees it, creating, restoring and changing the settings of a
  Workspace included. A use case cannot import another and a driver makes one call, so the change in identity
  and the read of sending that follows it are one operation of the same use case (#1218).
- **The domain tier writes to no `io.Writer`.** A module returns a value or an iterator (`iter.Seq2`). The CLI
  prints its reports and an upgrade's steps, and the HTTP driver streams a Data export. The `nowriter` analyzer
  checks it.
- **easement states the order once.** `layers` lists the drivers, the use cases, the contexts from instance down
  to identity, the infrastructure and the kernel, in place of a `may_depend_on` list in each component. The use
  case layer is open.

## Considered options

- **Drivers call only use cases** (a closed use case layer). It is one flag in `layers` and one
  sentence of a rule. It costs a shallow use case for every single-module call, and the vocabulary
  the drivers import (sentinels, scopes, views) would need a re-export. The rule a driver must keep,
  one operation per function, does not need it.
- **A use case per context, grouping each context's operations.** It would be a facade per context, which ADR
  0102 rejected.
- **`max_fan_out` in easement.** It counts components a component depends on, not calls a function
  makes, so it cannot see a handler that composes two modules of one context.
- **One contract for `/site` and `/api`.** Their callers differ (a session and a token), and so do their
  promises (a public, stable `/api` that MCP projects, ADR 0016). The duplicate work was in building the
  resource, which is done below both.
- **A transport model both surfaces show declared once**, in `typespec/common`. We did this and dropped it: a
  change for one consumer became a decision for the others ([[0331-each-surface-owns-its-transport-contract]]).
- **The Workspace's view as a read use case alone.** We did this and dropped it: creating or restoring a
  Workspace answers with the same view, and would have needed a second call (#1218).

## Consequences

- MCP has no operations of its own: it runs the `/api` handlers, and inherits whatever they call.
