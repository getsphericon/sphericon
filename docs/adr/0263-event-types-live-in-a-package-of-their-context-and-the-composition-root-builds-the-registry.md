---
build: [2760, 2761, 2762, 2763, 2764, 2765, 2766, 2767, 2769]
---

# Event types live in a package of their context, and the composition root builds the registry

[[0101-a-domain-event-is-a-river-job-for-each-consumer-that-wants-it]] names a registry of event types; this
says that it is built from the contexts' packages, not written in the bus.

## Context

`internal/infra/events` held the bus and every domain event type in one package, with one hand-written registry
of them. Measured at `1a0e3a0f5` (450 packages):

- 146 packages depended on it, and it changed in 40 commits in two weeks, 23 of them in both types and
  machinery.
- Of its 102 importers, 67 used only the machinery (bus, publisher, envelope, store, journal, replay), 26 read
  the types of one context and 9 those of several, mostly contacts with sending. A new event in one context
  rebuilt all 102 and everything above them.
- The bus imported the catalogues `i18n` and `validation`, so a new message rebuilt the bus and its 146
  dependents.

An event type is read by the context that publishes it and the few that consume it. Nothing about the
bus's machinery needs them.

## Decisions

- **The bus keeps the machinery and names no type but two.** Bus, publisher, envelope, store, journal, replay,
  purge, consumer jobs and subscribers stay in `internal/infra/events`, with the `Registry`, `Decode` and
  `AuditEntry`, which every context publishes and the bus itself names (`CollectedEvent`'s bus name is the
  other). It imports no catalogue: `events.ErrRejected` is a plain exported error with no code or message, and a
  wrapper turns it into a refusal, as `validation.ParseEmail` does for `emailaddress`
  ([[0253-the-types-ent-stores-are-a-vocabulary-below-the-kernel]]). The wrapper lives in
  `internal/infra/eventintake`, not in `validation`: `validation` is kernel and cannot import the bus. easement
  holds that `internal/infra/events` does not depend on `i18n`, `validation` or `fieldname`.
- **One `<context>events` package per context holds its types**, their `Name...` constants, webhook samples and
  methods: `contactevents`, `identityevents`, `orchestrationevents` and `sendingevents` under
  `internal/infra/events`. An Edition keeps its own.
- **A bus name is local to its context and has no public meaning.** The public action an event projects is one
  of the System event catalogue, which the contract defines, and several bus names may project the same one
  ([[0301-the-contract-defines-each-system-event-and-where-it-can-be-used]]).
- **A type published from two contexts belongs to the one that observes it.** `EmailEngagement` and
  `SmsStopObserved` belong to sending; where contacts publishes a fact of its own under such a type, it
  gets an event of its own.
- **The registry is built at the composition root.** The bus exposes a `Registry`: names to constructors. Each
  context package exports `Register(*events.Registry)`. One function of `internal/app` calls every context's
  `Register`; the composition root and the test harness both build their registry from it, so the tests and the
  app cannot register different events. An Edition registers its own events itself. There is no process-wide
  registry: the composition root builds one `*events.Registry` and injects it into the bus (`events.New` takes
  it, `Bus.Registry()` hands it out) and into every place that decodes an envelope or lists names, as it injects
  the bus. In `Decode` an unknown name is an error.
- **A renamed event changes every producer and consumer in place.** The registry keeps no old name, so a job or
  journal entry written under a retired name does not decode
  ([[0302-public-events-describe-changes-and-their-outcomes]]).
- **A type's policy stays on the type.** The bus declares interfaces for a webhook shape and an erasure policy,
  and checks them where it serializes a webhook payload or erases a Contact. A Projected event, the one with an
  Event row, declares its erasure policy explicitly, kept or deleted (`ErasurePolicy`), so an erasure never
  guesses. `Registry.Validate` fails when a registered name repeats, a type does not answer to the name it is
  registered under, a type a Webhook endpoint receives has no webhook shape, or a Projected event declares no
  erasure policy; `events.New` panics on such a registry, and one test of the registry the app builds holds it.
- **easement holds what it can see.** A package may import another context's events only to read them, and the
  bus imports no event package. Two rules are held by review, since easement sees imports and not declarations,
  and a component of sibling packages needs a placeholder that its `isolated` takes only for a whole path
  segment: that the bus declares no event type but `AuditEntry` and `CollectedEvent`, and that a context's event
  package imports no other's.

## Considered options

- **One client of ent per context.** It would split `ent`'s rebuilds by context, but the ent features and the
  scoped client's templates weigh under 5% of the archive and its rebuilds come from schema changes. This
  decision reduces how often `ent` rebuilds, not what it costs.
- **Registration in `init()`.** A blank import in each binary would register the types and the
  composition root would need no list, but which events a binary knows would depend on what some
  package happens to import, and the tests could register a different set than the app. An explicit
  call is one list, read in one place.
- **A generated registry.** It saves a line per context and costs a generator and a stale-file check; there are
  a few packages.
- **Types stay in the bus, split into files.** The package is the unit of rebuilding, so files change
  nothing.
- **A package of shared event types.** It would be a hub again, rebuilt by every context's event.

## Consequences

A new event rebuilds its context's package and what reads it, not the 67 importers that use only the machinery.
A change to the machinery does not rebuild the readers of the types, and a new message or error code leaves the
bus untouched. An agent adding an event puts it in the package of the context that publishes it and registers it
there.
