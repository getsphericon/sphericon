# A use case has one call contract

[[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]] and
[[0112-an-operation-belongs-to-the-module-that-owns-its-subject]] say what a use case is; this says how one is
called. The domain modules follow the same contract
([[0167-a-domain-operation-has-the-call-contract-of-a-use-case]]).

## Context

The use cases grew one at a time, and each chose its own call shape:

- **Inputs:** positional arguments next to `XInput` structs. A Workspace's deletion took the actor
  and `now` as arguments, while the Release check and the Needs attention report read a clock
  given to them.
- **Outputs:** tuples (`(*ent.User, []string, error)`) and named results next to single values. A
  batch answered `[]BatchOutcome` in one place and `[]error` in another.
- **Shape:** some operations were package functions (`stepexecution.OnEvent`,
  `auditlogretention.Prune`), and the Abuse detector was a `Detector`, not a `UseCase`.
- **Driver code:** some packages wrote a command's report to an `io.Writer`.

A caller had to learn each package's shape anew, and a reviewer could check none of it.

## Decisions

- **A use case package exports its roles, each with its constructor and its methods.**
  - `New(deps...) *UseCase` builds the one role of a package. A package with several roles exports a type for
    each, built by its own `New<Role>`, which takes the dependencies that role uses
    ([[0338-a-long-operation-keeps-its-state-in-a-per-call-type-and-a-constructor-is-split-by-role]]). A package
    exports no other function. Each dependency is a parameter: there are no functional options and no `With…`
    builders.
  - A constructor returns the role alone. A dependency that can fail to build is built and checked by the wiring,
    which hands it in.
  - No other exported type has methods that take a `context.Context`: an operation is a method of a role. A port
    the use case declares is an interface the wiring fills.
  - Value types are allowed: an input, a result, a port's argument, a job's args.
- **A method takes `ctx`, then the scope, then at most two required arguments.**
  - The scope is the `*scoped.Scoped` of the Workspace the operation acts in.
  - An operation that belongs to no Workspace when it starts takes no scope argument. Its use case holds the raw
    client from its constructor (a closed list, in [Workspace scoping](../architecture/workspace-scoping.md)),
    because a driver holds no raw client to pass. A method that joins its caller's transaction would take that
    transaction's client as its scope.
  - A third argument, or any optional one, goes into a typed `XInput` struct named after the method.
- **The actor is part of the input. The clock is a dependency.**
  - An operation audited through its Workspace scope gets who acts from that scope: the driver
    builds the `*scoped.Scoped` with its actor (`As`, ADR 0022), and the scope is part of the input.
    Any other operation takes the actor as one of its required arguments or as a field of its
    `XInput`.
  - The time comes from the Instance clock (`app.Clock`), which the wiring gives to `New`. No
    method takes `now`, and no use case reads `time.Now`; a test gives `New` the clock it needs.
- **A method returns one value, or a named struct.**
  - One value is returned as it is (`*ent.Workspace`, `[]Item`), with an `error` beside it.
  - Two or more values go into a named result struct (`XResult`, or a name of the glossary).
  - No exported method returns a tuple or has named results.
- **Errors come from the shared taxonomy.** A refusal is a `validation` error that `api/problem` maps (ADR
  0103). A protocol's driver that answers in its own words maps the same refusals: the OAuth token endpoint
  answers `oauthclients.ErrInvalidGrant` (a `validation.InvalidReference`) as `invalid_grant` and
  `apitokens.ErrScopeExceedsGrant` (a refused rule) as `invalid_scope`. Any other error is a failure the surface
  answers as 500.
- **A batch returns `batch.Result`** (`internal/kernel/batch`), one `batch.Item` per item in the order
  given: the item's value or its error. A batch never returns `[]error` or a type of its own.
- **A use case holds no driver code.** It mounts no HTTP route and writes no report to an
  `io.Writer`; the API, the CLI or the job runner does that with the value the use case returns.
  Its job's args may stay with it, since it queues the job, but the worker and the schedule belong
  to the runner (#1153).
- **The `callshape` analyzer checks the form** (`tools/analyzers/callshape`, review rule 5) of both tiers. In a
  use case package it refuses:
  - an exported function that is no role's constructor, and a constructor that returns anything but its role;
  - an exported type that is no role with a method that takes a `context.Context`, and an exported method that
    returns its role (a builder);
  - an exported method with more than two results, a second result that is not `error`, or named results;
  - more than two arguments after `ctx` and the scope;
  - a `now` argument, a `func() time.Time` argument of a method, and a `[]error` result.

  `forbidigo` refuses `time.Now`, and the `nowriter` analyzer an `io.Writer`.

## Considered options

- **Functional options for optional dependencies.** An option hides a dependency the wiring must
  remember to give, and the use cases that had them always got them in production. Each one is a
  parameter of `New` instead.
- **`now` as an argument.** It lets a test pick the time, but so does a clock given to `New`. With
  an argument, each driver reads the time on its own, and two operations of the same request can see
  two different moments.
- **The raw client as an argument of a cross-Workspace operation.** A driver holds no raw client
  (`docs/architecture/workspace-scoping.md`), so it could not pass one. The use cases that need one hold it.
- **An ast-grep rule.** The checks need types (`*scoped.Scoped`, `error`, `io.Writer`), so the rule
  is an analyzer of our own.
- **One `UseCase` per package.** We did this and dropped it: the constructor took the union of what all the
  operations of the package need, up to 16 parameters in one package, where eight of its dependencies were used
  in one file each
  ([[0338-a-long-operation-keeps-its-state-in-a-per-call-type-and-a-constructor-is-split-by-role]]).
