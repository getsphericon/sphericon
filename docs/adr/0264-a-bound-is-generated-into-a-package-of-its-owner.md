---
status: accepted
build: [2759, 2769]
---

# A bound is generated into a package of its owner

> Extends [[0107-a-domain-module-checks-every-input-to-its-writes]]: its bounds, generated into Go
> constants, are generated into the package of the owner that writes the field. Extends
> [[0253-the-types-ent-stores-are-a-vocabulary-below-the-kernel]] and settles the question it left
> open: whether the bounds of stored fields get a package of their own.

## Context

`internal/kernel/bounds` is one generated file of 81 groups of bounds. Measured at `1a0e3a0f5`:

- 233 packages depend on it, `ent` among them, while the median group is read by one package.
- Over two weeks it changed in 24 commits, 15 of them with no change to `ent`: about 15 of `ent`'s 85
  rebuilds in that window came from `bounds` alone, and `bounds` alone caused 8.7% of all package
  rebuilds.
- Replaying its past changes: 233 packages rebuilt per change now, about 108 when split by owner.

ADR 0253 kept `bounds` in place because a stored value's length is part of its rule and `ent`'s
`MaxLen` reads the same bounds, and left the split to the cache's measurements. They say it is worth
doing.

## Decisions

- **`boundgen` writes each group into `internal/kernel/bounds/<owner>bounds`**, named after the
  entity or the package of the group's first owner, the one that writes the field. A group of several
  owners goes into the first one's, so where a bound lives is one rule.
- **A constant drops the group prefix** (`CityMaxLength` in the Contact's package), so a call reads as
  the owner's field.
- **No package of shared bounds.** It would be a hub again, rebuilt by every change and imported by
  every owner.
- **The shared file is no longer written.** Every import moves to the owner's package. The TypeScript
  output of `boundgen` does not change.
- **`ent` and the vocabulary import only the bounds packages of the kernel**, and those of their
  owners only: `ent/schema`, `vocabulary/emailaddress` and `vocabulary/localcalendar` read the bounds
  of the columns they size. easement lets the vocabulary and `ent` import the bounds packages and
  nothing else of the kernel, as ADR 0253 allows `bounds` today; `check:arch` refuses any other kernel
  import from either.
- **An owner has one package, and only an owner imports it.** An owner given by its entity and by
  the package that writes the entity's table is one owner: the group is named by the entity, so
  `visitorbounds` and not also `visitorsbounds`. `kernel-bounds` is one easement component, which
  cannot say whose each package is, so two Go tests of `tools/analyzers/entityaccess`, which
  already maps every owner, hold what easement cannot: that no owner has two packages, and that a
  non-test file imports a package of bounds only if it is in the package of one of its owners or is
  `ent/schema` or the vocabulary. The imports that already crossed an owner are listed in the test
  and refused to grow; each names what removes it.
- **`boundgen`'s golden tests** cover a group in its owner's package, a group of several owners in the
  first one's, constants without the prefix, and the unchanged TypeScript output.

## Considered options

- **One package of shared bounds for the fields `ent` sizes.** It is the cheaper split, but it
  collects every stored field's bound in one package that every owner and `ent` import, so a change to
  one rebuilds all of them: the hub `bounds` is now.
- **One client of ent per context.** It does not reduce the rebuilds `bounds` causes, and ent's
  features and the scoped client's templates weigh under 5% of its archive.
- **Leave `bounds` and rely on the toolchain.** The Go toolchain after go1.27 stops recompiling an
  importer whose dependency changed only below its export data. A bound is a constant in the export
  data, and so are the positions of exported names, so it does not help.
- **Bounds written by hand beside each owner.** `check:copies` refuses a Go constant equal to a
  contract bound (ADR 0107): the contract stays the one source.

## Consequences

A change to one owner's bounds rebuilds that owner and what imports it, not `ent` and 233 packages;
`ent` rebuilds for a bound only when it sizes a column of that owner. Every import of a bound changes
path and name, mechanically. Every refusal keeps its code and message, and `mise run generate`
changes nothing after the move.
