---
status: accepted
build: done
---

# The core names no Edition, and a program hands it one

> **Refined by [[0400-an-edition-is-a-module-outside-this-repository]]:** `ee/` below is that module, and
> `cmd/sphericon` hands the core no Edition.
> The `core` rule of depguard is gone: nothing in this tree can name the module.

Refines [[0014-open-core-boundary]] and
[[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]]: the core's domain modules
never imported `ee/`, but its composition root did.

## Context

`internal/app` built the Enterprise Edition itself: it loaded the License key, registered the
Edition's modules and called them in a dozen providers. `internal/doctor` parsed the key. So the core
did not compile without `ee/`, and what the Edition adds was spread over the container.

## Decisions

- **A program hands the core its Edition.** `app.WithEdition` takes an `app.Edition`, a function that
  registers services in the container; the Enterprise Edition's is `wiring.Edition` of `ee/wiring`.
  `internal/app`, `internal/server` and `internal/doctor` import nothing of `ee/`.
- **The Edition fills two values.** `EditionGrant` is what is switched on: the License features in
  effect, when the key lapsed, the ent hooks and the event consumers. It is read before any module is
  built, because the ent client carries the hooks and the bus the consumers. `EditionParts` is what is
  built over the core's modules: the Audit log, the Condition's event sets, the Staff console's
  sections, the service endpoints and the jobs. One value could not hold both: the parts need the
  client that the grant's hooks go into.
- **The defaults add nothing.** A program with no Edition is the whole core. It refuses the `saas`
  Mode, which needs the `staff` feature (ADR 0060): the core states that rule once
  (`app.RequireStaffForSaaS`), and the provider of each grant asks it.
- **A rule of the core stays in the core, whoever licenses it.** The Holds and the gate that keeps
  `audit.entry` from Webhook endpoints (ADR 0022) are built by the core from the grant and the
  Audit log, not by the Edition.
- **The Edition reads its own configuration.** Its variables and bounds are `wiring.Settings`, not
  fields of `config.Config`, and their reference is `ee/CONFIGURATION.md`. The core is told only their
  names (`commands.Edition.Variables`), so it does not report them as read by nothing and `sphericon
  doctor` redacts the secret ones; a core given none names a leftover `SPHERICON_LICENSE_KEY`.
- **A surface of the Edition is an `http.Handler` to the core.** `internal/server` mounts the Staff
  sections and the service endpoints, and imports no client or server generated from their contracts.
- **A program brings the frontend it built.** `EditionParts.Frontend` replaces the SPA the core embeds,
  since an Edition's has screens of its own. The tracker and the changelog are the core's in every
  program, which embeds them from the core's tree with the build tags it is built with.
- **The frontend has the same seam.** The core reads its route tree, the extra section of the Staff
  console and the extra texts through `#edition/`, which is `src/edition/` and adds nothing. A build of
  an Edition points it at a directory of its own, `ee/console/` for the Enterprise one, which may lie
  outside the core's tree (`docs/architecture/frontend.md`).
- **The Edition owns its contracts.** Their TypeSpec, documents and generated servers are in `ee/`, and
  `ee/codegen` runs the core's generators over them. The core's generators and checks of a write read no
  contract of an Edition: the bounds of a Hold, which the core stores and an Edition's surface takes,
  are declared by the `/ui` resource that shows it.
- **The command line is a package, and a binary is a main over it.** `commands.Main` of
  `internal/commandline/commands` takes a `commands.Edition`: the `app.Edition`, the names of its variables, the
  doctor's line on the License key and the Edition's own commands. `cmd/sphericon` is one call with
  the `Edition` of `ee/commandline/commands`, which adds `service-credential`. The zero value is the
  core's command line.

## Considered options

- **An interface with a method per part.** Every new part would add a method that each implementation
  and each test stub writes. A struct's field left empty already says the part is absent.
- **Registration from `init` by a blank import.** What a program is built with would depend on its
  import list, and a test could not choose.

## Consequences

- `samber/do` is imported by `ee/wiring` too, which easement allows.
- The `core` rule of depguard keeps `ee/` out of `internal/` and `e2e/`, tests included. The core's
  harness grants the `staff` feature and no part of an Edition, and `ee/eetest` is that harness with
  the Enterprise Edition. A test of what the Audit log stores or shows is the Edition's; a test of a
  core operation asserts the Audit entry it publishes.
