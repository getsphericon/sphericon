---
status: accepted
build: [3242, 3243, 3244, 3245, 3246]
---

# Every enum column is a vocabulary type

> Extends [[0253-the-types-ent-stores-are-a-vocabulary-below-the-kernel]]: the closed sets a table stores
> join the vocabulary too. [[0312-a-domain-rule-lives-in-a-stateless-package-and-the-operation-around-it-is-the-shell]]
> builds on it.

## Context

ADR 0253 put the types a table stores in `internal/vocabulary`, and 41 of the schema's 104
`field.Enum` take one through `GoType` (`channels.Channel`, `skipreason.Reason`,
`automationstep.SkipReason`). The other 63 are generated into the entity's package:
`outboundmessage.Kind`, `outboundmessage.DeliveryState`, `unsubscribe.Via`,
`automationversion.EntryPolicy`, `automationskippedentry.Reason`.

Code that decides over such a value outside ent has to import the generated `ent` package or copy
the set. A copy is a second statement of one closed set (rule 6): it needs a mapping at the boundary,
and a member added to the schema reaches neither the copy nor the `switch` over it (rule 19).
`automations` already maps `automationskippedentry.Reason` onto `automationstep.SkipReason` for this
reason. ADR 0312 puts domain rules in packages that cannot import `ent` at all, so each of the 63
would be copied again.

## Decisions

- **Every `field.Enum` takes a `GoType` from `internal/vocabulary`**, a type of the package that owns
  the meaning of the set: an existing one where the set is already stated there, a new one otherwise.
  The ent-generated enum types go, and every caller names the vocabulary type.
- **The generation refuses an enum without one.** `internal/entgen` reports a `field.Enum` whose Go
  type is not declared under `internal/vocabulary`, so `mise run generate` fails before any check or
  CI run.
- **No migration**: the column, its values and its database type stay as they are; only the Go type
  changes.

## Considered options

- **Keep the generated enums and let rule packages import `ent`.** Rejected: it ties every rule to
  the generated client and to the rebuilds ADR 0253 took the stored types away from.
- **Copy a set where a rule needs it.** Rejected: one closed set stated twice, with a mapping to keep.
