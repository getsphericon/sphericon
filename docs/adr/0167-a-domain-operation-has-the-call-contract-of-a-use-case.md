# A domain operation has the call contract of a use case

This extends [[0104-a-use-case-has-one-call-contract]] to the domain modules.

## Context

ADR 0104 gives every use case one call shape. The domain modules, then about four hundred operations, followed
no rule: most were methods of a `Module`, some of other types with a role of their own, and about two hundred
were package functions. Some forty took `now time.Time`, some twenty returned three values or more, about a
hundred took more than two arguments after the scope, and a few took their clients through functional options.
As operations moved from the use case tier to the modules that own their subject, they left the analyzer's
reach.

## Decisions

- **A domain operation follows ADR 0104's call contract**: an exported operation that takes a context is a
  method of an exported type made by a constructor `New…` that receives its dependencies, the clock and clients
  included; after the context and the scope (`*scoped.Scoped`, or `*scoped.Unscoped` or `*ent.Client` where the
  operation is not scoped, [[0242-the-workspace-scope-stays-an-argument-and-its-holes-close-statically]]) it
  takes at most two arguments, else an input struct; it returns at most a value and an `error`, with no named
  results; it takes no `now` and no client as an argument, and no functional options.
- **A module may have more than one such type.** A role with dependencies of its own, such as executing
  a Step or detecting abuse, stays a type of its own rather than being folded into `Module`; what the
  contract fixes is the call, not the count of types. An exported package function that takes a context
  is not allowed; a pure helper without one is.
- **One analyzer checks both tiers.** The shared rules of `callshape` apply to the use case and domain tiers,
  and the rules of the use case tier alone (a package exports only its roles) stay there.
- **Every function has a parameter limit, unexported ones and constructors included**
  ([[0338-a-long-operation-keeps-its-state-in-a-per-call-type-and-a-constructor-is-split-by-role]]). The linter
  holds it at six (revive's `argument-limit`).
- **The rule has no exemptions.** It came in with a list of packages exempt while they were moved, which could
  only shrink and went when it was empty.

## Rejected

- **A second analyzer for the domain tier**: two copies of the same rules that would drift.
- **One `Module` type per package**: it would bundle unrelated dependencies into every constructor to
  satisfy a count.
- **Turning the rule on only for new code**: the old shapes would stay the examples new code copies.
