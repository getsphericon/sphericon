---
status: accepted
build: done
---

# A test runs over the program the wiring builds

## Context

`internal/testhelper.Setup` builds the Instance from the production container (`app.Container`) and
overrides only the seams it names: the clock, the database, the License, the senders, the DNS
(`internal/AGENTS.md`). A domain module's test takes the module from the container. It gets no
wiring of its own.

The harness is therefore wiring, and its closure is the program. At `ef985ccfb` it closes over 343 of
the module's packages, drivers and use cases included. Every domain module's test closure is 343–344
packages, against a non-test closure of 136–200. Go's layered design (Jeremy Bowers, "Go Layered
Design", 2025) proposes the opposite: a test shim for each import, composed upward, so that a
package's tests need only what the package imports.

## Decisions

- **The harness stays wiring.** A test of a domain module or a use case runs over the program the
  production container builds. The only seams it overrides are those with an outside side.
- **Per-package shims and interaction mocks are declined.**
  - A shim per import would duplicate the container in every test, and the wiring a test runs would
    no longer be the one that ships.
  - The modules' rules live in Postgres as much as in Go (constraints, locks, the scoped client), so a
    shim of a module's dependencies would stand in for what most needs testing.
  - A suite that asserts interactions passes on code that is wrong: it tests what the test author
    expected the code to emit, not what it does.
  - `moq` stays limited to the outside senders (`generate:mocks`).
- **A package's isolation is a property of its non-test code.** easement checks imports, and the
  analyzers check writes, reads (ADR 0194) and ports (ADR 0195). All of them skip test files. A test
  may reach the whole program because it exercises it.

## Consequences

- Every test binary links nearly the whole program. A change to any package invalidates the cached
  result of every test that uses the harness. This is accepted: the local rule is to run only the
  packages a change touches, and CI runs the suite.
- A domain module that is hard to test without its neighbours shows it in its non-test imports,
  where the rules above apply, not in its tests.
