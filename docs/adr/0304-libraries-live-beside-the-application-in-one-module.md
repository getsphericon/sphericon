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

**A library has a subject of its own.** Its rules come from an outside standard (Liquid, GSM 03.38,
daylight-saving time, Meta's API) or from a format the library itself defines (the email document).
The test: it can be explained in full to someone who has never heard of a Contact, a Workspace or a
Broadcast. What the product decides stays in the application, even where the code that decides it
imports nothing: whom a message goes to, a default, a set of blocks for one screen, a text that
names the product's terms. The library takes it as an argument. The import check cannot see such
a rule, so a review looks for it.

**A subject of its own is not enough to leave the kernel.** A package such as `phone` or `totp` stays
there until a reader the kernel cannot serve needs the same rule: the console, another library,
the vocabulary or the schema below the kernel, or another repository.

Each library has a named component in `easement.yml`. Libraries may use their own code and
third-party dependencies. An import of another library needs an explicit grant. Keep application
imports out of library code and tests, including the kernel, the vocabulary, generated clients,
Ent and the application test harness. Test a library through its public interface. Exercise
translation into application types and errors in the application.

- Liquid owns template execution, resource limits, the Go and TypeScript scanners and the reading of
  an HTML template's markup before it renders. No other Go code parses its tags.
- Calendar owns local dates, recurrences, spans and weekly windows. The application chooses
  the relevant time zones, reads Workspace settings and decides whether a message waits.
- Email Editor owns the BlockNote editor, document and style schemas, validation and HTML
  generation. It uses Liquid to recognize tags. The caller supplies labels, variables, image
  storage and the policy for unsubscribe links. The application owns message lint, personalization,
  tracking and delivery.

TypeSpec remains the source of contract bounds and enums. Generate a library's values into its
own tree: a bound of the contract is the one choice of the product a library may hold. A stored type
stays in a small package that imports no renderer or catalogue.

## Consequences

The application and its libraries have one dependency resolution and release cycle. The existing
architecture check enforces import direction. A change to a shared third-party dependency must
work for all callers. Consider a separate module when consumers need independent versions.

Two libraries hold rules of the product that are still to move out. In Email Editor they are the
texts of `AgentSchema` that name Contacts and Segments, and the editor's `footer` mode. In Calendar
it is the reading of a Custom field's value (`ValueDate`).
