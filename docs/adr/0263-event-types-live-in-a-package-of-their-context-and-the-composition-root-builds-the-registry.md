---
status: accepted
build: [2760, 2761, 2762, 2763, 2764, 2765, 2766, 2767]
---

# Event types live in a package of their context, and the composition root builds the registry

> Extends [[0101-a-domain-event-is-a-river-job-for-each-consumer-that-wants-it]]: the registry it
> names is built from the contexts' packages, not written in the bus. Amends
> [[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]] where it places the event
> types: they live in a package of their context, beside the bus and not in it.

## Context

`internal/infra/events` holds the bus and every domain event type in one package, with one
hand-written registry of them. Measured at `1a0e3a0f5` (450 packages):

- 146 packages depend on it, and it changed in 40 commits in two weeks, 23 of them in both types and
  machinery.
- Of its 102 importers, 67 use only the machinery (bus, publisher, envelope, store, journal, replay),
  26 read the types of one context and 9 those of several, mostly contacts with sending. A new event
  in one context rebuilds all 102 and everything above them.
- The bus imports the catalogues `i18n` and `validation` (`ErrRejected` carries a code and a message;
  two calls of `validation.SendingSourceOf` sit on the event log's and the consent facts' paths), so a
  new message rebuilds the bus and its 146 dependents.
- Over the two weeks the repository saw 27,231 package rebuilds in 668 commits.

An event type is read by the context that publishes it and the few that consume it. Nothing about the
bus's machinery needs them.

## Decisions

- **The bus keeps the machinery and names no type but two.** Bus, publisher, envelope, store,
  journal, replay, purge, consumer jobs and subscribers stay in `internal/infra/events`, with the
  `Registry`, `Decode` and `AuditEntry`, which every context publishes and the bus itself names
  (`CollectedEvent`'s bus name is the other). It imports no catalogue: `events.ErrRejected` becomes a
  plain exported error with no code or message, and a wrapper in `validation` turns it into the refusal
  it is today, as `validation.ParseEmail` does for `emailaddress` (ADR 0253). The two calls of
  `validation.SendingSourceOf` leave the bus: it works on the vocabulary's `sendingsource`, and a
  caller outside it turns a refusal into a field's. easement: `internal/infra/events` must not depend
  on `i18n`, `validation` or `fieldname`.
- **One `<context>events` package per context holds its types.** The types, their `Name...`
  constants, webhook samples and methods move to `contactevents`, `identityevents`,
  `orchestrationevents` and `sendingevents` under `internal/infra/events`, and to `insightevents`
  under `ee` for the Abuse warning. The names of projected events stay in `vocabulary/systemevent`.
- **A type published from two contexts belongs to the one that observes it.** `EmailEngagement` and
  `SmsStopObserved` belong to sending; where contacts publishes a fact of its own under such a type, it
  gets an event of its own.
- **The registry is built at the composition root.** The bus exposes a `Registry`: names to
  constructors, plus aliases of renamed names. Each context package exports
  `Register(*events.Registry)`. One function of `internal/app` calls every context's `Register`; the
  composition root and the test harness both call it, so the tests and the app cannot register
  different events. The Enterprise Edition's composition adds `insightevents`. `Decode` behaves as
  today: an unknown name is an error.
- **A renamed event keeps its old name as an alias**, so jobs and journal entries written under it
  still decode.
- **A type's policy stays on the type.** The bus declares optional interfaces for a webhook shape and
  an erasure policy, and checks them where it serializes a webhook payload or erases a Contact, as it
  reaches the methods today. One test of the registry the app builds fails when a registered name
  repeats (aliases included) or a type lacks what the bus requires.
- **easement holds it.** A package may import another context's events only to read them, and the
  bus imports no event package. Each move lands one context at a time behind an allowance that the
  next slice removes; `check:arch` refuses an allowance no longer used.

## Considered options

- **One client of ent per context.** It would split `ent`'s rebuilds by context, but the ent
  features and the scoped client's templates weigh under 5% of the archive and its rebuilds come
  from schema changes. This work reduces how often `ent` rebuilds, not what it costs.
- **Registration in `init()`.** A blank import in each binary would register the types and the
  composition root would need no list, but which events a binary knows would depend on what some
  package happens to import, and the tests could register a different set than the app. An explicit
  call is one list, read in one place.
- **A generated registry.** It saves a line per context and costs a generator and a stale-file check;
  there are five packages.
- **Types stay in the bus, split into files.** The package is the unit of rebuilding, so files change
  nothing.
- **A package of shared event types.** It would be a hub again, rebuilt by every context's event.

## Consequences

A new event rebuilds its context's package and what reads it, not the 67 importers that use only the
machinery. A change to the machinery does not rebuild the readers of the types, and a new message or
error code leaves the bus untouched. The import path of every moved type changes, mechanically. An
agent adding an event puts it in the package of the context that publishes it and registers it there.
Every refusal, event, webhook payload and stored row stays as it is. The rebuild replay is measured
again after the last slice, and its numbers go into that ticket's closing comment.
