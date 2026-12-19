---
status: accepted
build: done
---

> **Amended by [[0310-a-library-another-repository-uses-is-a-module-of-its-own-under-libs]]:** a library
> that another repository uses is its own Go module under `libs/<name>`.

# Libraries live beside the application in one module

Amends ADR 0102, ADR 0253 and ADR 0264. A kernel package may read application vocabulary and
catalogues. A library needs a narrower set of dependencies. For example, changing an API error
message should have no effect on how the editor checks a document.

## Decision

Keep libraries under `libs/<name>` in the application repository. Use the root Go module and
private pnpm workspace packages with explicit exports. One change can update a library, its tests
and all its callers. Go implementation packages shared within a library belong under that
library's `internal/`. Keep unexported details in their package where possible.

Each library has a named component in `easement.yml`. Libraries may use their own code and
third-party dependencies. An import of another library needs an explicit grant. Keep application
imports out of library code and tests, including the kernel, the vocabulary, generated clients,
Ent and the application test harness. Test a library through its public interface. Exercise
translation into application types and errors in the application.

- Liquid owns template execution, resource limits and the Go and TypeScript scanners.
- Calendar owns local dates, recurrences, spans and weekly windows. The application chooses
  the relevant time zones, reads Workspace settings and decides whether a message waits.
- Email Editor owns the BlockNote editor, document and style schemas, validation and HTML
  generation. It uses Liquid to recognize tags. The caller supplies labels, variables, image
  storage and the policy for unsubscribe links. The application owns message lint, personalization,
  tracking and delivery.

TypeSpec remains the source of contract bounds and enums. Generate a library's values into its
own tree. A stored type stays in a small package that imports no renderer or catalogue.

## Consequences

The application and its libraries have one dependency resolution and release cycle. The existing
architecture check enforces import direction. A change to a shared third-party dependency must
work for all callers. Consider a separate module when consumers need independent versions.
