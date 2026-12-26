---
status: accepted
build: done
---

# An Edition is a module outside this repository

Refines [[0014-open-core-boundary]] and [[0393-the-core-names-no-edition-and-a-program-hands-it-one]]:
the seam stays as it was, and the code behind it is no longer in this tree.

## Context

The Enterprise code was `ee/`, a directory of the core's own Go module and frontend, compiled into the one
binary and locked by the License key. Since ADR 0393 the core builds without it, but every generator, check
and image of the repository still read both.

## Decisions

- **This repository is the core, whole.** Its binary, image, chart and compose file hold no code a key
  unlocks and read no License key. `cmd/sphericon` hands the command line the zero `commands.Edition`.
- **An Edition is a Go module of its own at the import path `github.com/getsphericon/sphericon/ee`.** The path
  lies under the core's, so Go lets it import the core's `internal/` packages. It requires the core and the
  core never requires it.
- **An Edition is built against one commit of the core.** The seam (`app.Edition`, `commands.Edition`,
  `#edition/`) and the packages under `internal/` promise no compatibility between commits: whoever moves the
  Edition to a newer core adapts it.
- **The tables stay in the core's schema.** `audit_entries`, `usages` and `service_credentials` are declared in
  `ent/schema` and migrated by the core, though only an Edition writes them. ent has one schema package, one
  migration history serves every program, and an Instance moves between the core and an Edition on the same
  database.
- **The core's tools serve an Edition.** The harness (`internal/testhelper`), the generators, the constraint
  check, the frontend's build and the linter's analyzers of `tools/analyzers` work for a module outside the
  tree; the reports over the tree itself (`tools/contractcopy`, the coupling report) read this one alone. The
  analyzers know the Edition by its import path (`tools/analyzers/tier`) and the owners of its tables by name.

## Considered options

- **A plugin the core loads at run time.** Go's plugins need the same toolchain and the same versions of
  every dependency on both sides, and a process over RPC could not join the core's transactions.
- **The seam as public packages outside `internal/`.** It would promise a stable API over most of the core
  for one consumer that pins a commit.

## Consequences

- A change of the core that breaks an Edition shows when the Edition is built against it, not in the core's
  own checks. The seam is small so that this is rare.
- An operation only an Edition calls (`reputation`'s reads across Workspaces) stays in the module that owns its
  data, and the Edition's tests cover it.
- A test of what an Edition stores or shows is not here. A test of a core operation asserts the Audit entry
  it publishes (ADR 0393).
