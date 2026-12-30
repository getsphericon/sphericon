---
build: done
---

# A response carries every property it has, null when it has no value

A property a resource may have no value for was declared `name?: T | null` in the contract, the
shape a request needs (ADR 0119: absent keeps, `null` clears). In a response the two said the same
thing: the mappers left such a property out (`convert.Opt`, "absent, never null"), the contract also
allowed `null`, and a client had to handle both. ogen generated an `OptNil*` wrapper for it, and the
frontend's types made every such property optional.

## Decisions

- **A property a response reaches is never optional and nullable at once.** A property that may have
  no value is `name: T | null`: the response always carries it, `null` when there is no value. A
  property that applies only to some objects (a member of one variant, a field of a problem) stays
  `name?: T` and is left out where it does not apply.
- **A request keeps both.** An update's optional nullable property still means absent to keep and
  `null` to clear (ADR 0119); a model a request body reaches is not a response's (ADR 0148).
- **The contract refuses the mix at compile.** `tsp compile` reports `optional-null-in-response`
  (`typespec/lib`) on an optional nullable property any response of any surface reaches, once where
  it is written.
- **The mappers say null with `Nil`.** Such a property is an ogen `Nil*` in Go, mapped with the type's own
  `NewNil*FromPtr` (ogen's `schema/optional_pointers`), or `convert.NilVia`, `NilNonZero` or `NilObject`. A
  `Nil*` zero value is the type's zero, not null, so a forgotten field would reach the client as a value: the
  converter maps every field and leaves none to its handler
  ([[0239-a-resource-is-built-by-its-converter-alone]]). A required nullable list is a plain slice, `nil`
  encoded as `null`.

## Consequences

- Every resource of every surface now writes `null` where it used to leave a property out: a client
  reads one shape.
- The contact export document (ADR 0021) carries its members' empty properties as `null`.
- The frontend's generated types make these properties required; a test payload states them.
