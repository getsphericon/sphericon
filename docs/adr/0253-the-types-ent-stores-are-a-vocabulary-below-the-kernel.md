---
status: accepted
build: [2657, 2658, 2659, 2660, 2661, 2662, 2663]
---

# The types ent stores are a vocabulary below the kernel

> Extends [[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]]: a fifth tier
> under the kernel. Keeps [[0244-an-email-address-is-a-typed-value-in-its-email-case-its-domain-in-ascii]]'s
> typed values as they are.

## Context

A field of an ent schema is often one of our own types: an email address (`emailaddress.Address`,
ADR 0244), a closed set (`channels.Channel`, `sendingsource.Kind`, `skipreason.Reason`), a version
(`apiversion.Version`) or a JSON document (`automationstep`, `emailblocks`). The type makes a value
that skips its rule impossible to store, and a `switch` over a closed set complete. These types live in
the kernel, which ADR 0102 defines as the packages that import none of ours but each other; `ent`
imports 25 kernel packages through its schema.

The kernel is flat, so these packages import the catalogues beside them: `validation`, `i18n` and
`fieldname`, generated from the contract and the message files of the whole app. `apiversion` does so
for one error, `sendingsource` for one refusal of a field, `localcalendar`, `automationstep`,
`emailblocks` and `telegramrender` because they check and render their documents. In the week to
2026-12-13 the three catalogues changed in 10, 13 and 14 commits. Each change rebuilds `ent` (a
307 MB archive) and the 186 packages above it, on every branch and in every worktree, though no table
changed: about a quarter of `ent`'s rebuilds on `main`, and more while a feature adds its messages one
by one.

## Decisions

- **A fifth tier, `internal/vocabulary`, sits under the kernel.** It holds the types a table stores,
  their constructors and methods, and the packages they are built from (`closedset`, `timezone`,
  `conditiontree`), and nothing else: a kernel package that imports no catalogue but that no table
  stores stays in the kernel. The packages move to `internal/vocabulary/<name>`, so the tier is seen in
  the tree and not only in `easement.yml`. A vocabulary package imports only other vocabulary packages, the standard library
  and third-party modules; the kernel may import it, it imports nothing of the kernel. The one
  exception is `bounds`, below.
- **A vocabulary package refuses with its own errors.** A constructor such as `apiversion.Parse` or
  `emailaddress.Parse` returns a plain exported error with no code and no message, as `emailaddress`
  already does (`ErrRequired`, `ErrInvalid`). A type read from input has a wrapper in `validation`
  that takes the field, as `validation.ParseEmail(field, raw)` does: it turns each error of the type
  into a refusal of that field with its code and message, and an error it does not know into the
  field's refusal as an invalid value, never into an internal error.
- **A package is split by what it does, and the halves have different names.** The stored types keep
  the concept's name in the vocabulary (`vocabulary/emailblocks`, `vocabulary/localcalendar`); what
  checks a document against the catalogues or renders it stays in the kernel under a name for what it
  does, so no file imports two packages of one name. `telegramrender` is already named for what it does:
  only `Button`, which a table stores, moves, to `vocabulary/telegram`. A function that takes a field's
  name is reading input and goes to the wrappers of `validation` (above).
- **Helpers that know no catalogue move down with the types built on them.** `validation.Index`, which
  only formats a field's path (`steps[3]`), moves to `vocabulary/fieldpath`; `validation` keeps a
  forwarding declaration while its callers move.
- **`bounds` stays where it is, and the vocabulary may import it.** A stored value's length is part of
  its rule (`emailaddress.Parse`), and the schema's `MaxLen` reads the same bounds. `bounds` changed in
  7 commits that week, half as often as the other catalogues. Whether the bounds of stored fields get a
  package of their own is decided by the cache's measurements after this lands.
- **easement checks it.** `vocabulary` is a component of `easement.yml` that must not depend on
  `kernel` except `bounds`, and `ent` must not depend on the kernel except `bounds`, so a new stored type
  cannot bring a catalogue back.

- **The order of the work.** One change moves the packages and adds the rule to `easement.yml`, with an
  allowance for each package that still imports a catalogue (`apiversion`, `sendingsource`,
  `automationstep`, `localcalendar`, `emailblocks`, `telegramrender`). One change per package then
  removes its import and its allowance; `check:arch` refuses an allowance that is no longer used. The
  rule guards new stored types from the first change on.

## Considered options

- **One package for all stored types.** `ent` depends on all of them either way, so it gains nothing,
  and a package that needs only an email address would be rebuilt by a change to a channel or a step.
  A package is named for what it provides, one concept each.
- **Two tiers of the kernel by a list of paths, no move.** The cheapest, but the boundary is visible
  only in `easement.yml`; a reader of `internal/kernel` cannot tell which package `ent` stores.
- **Every kernel package that imports no catalogue.** No rule then says what belongs, and the tier
  grows into a second kernel.
- **One table in `validation` giving every vocabulary error its code.** It does not know the field,
  which a refusal names.
- **Moving the catalogues out of the kernel instead.** It touches fewer files (249 import `validation`
  or `i18n`, 631 a stored type), but leaves the stored types in a tier with helpers that may import the
  catalogues again. The catalogues summarise the app above; the stored types are what it stands on.
- **Storing plain strings.** Loses what ADR 0244 gained: a value that skipped its rule could be stored
  again.

## Consequences

A new message, field name or error code no longer rebuilds `ent`; a schema change and a change of a
stored type still do. The move renames the import paths of 28 packages in hundreds of files,
mechanically. A client that receives a refusal sees the same code and message as before.
