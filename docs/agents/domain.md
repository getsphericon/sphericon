# Domain Docs

How the engineering skills should consume this repo's domain documentation when exploring the codebase.

## Before exploring, read these

- **`GLOSSARY.md`** at the repo root, or
- **`GLOSSARY-MAP.md`** at the repo root if it exists: it points at one `GLOSSARY.md` per context. Read each one relevant to the topic.
- **`docs/adr/`**: read ADRs that touch the area you're about to work in. In multi-context repos, also check `src/<context>/docs/adr/` for context-scoped decisions.

If any of these files don't exist, **proceed silently**. Don't flag their absence; don't suggest creating them upfront. The `/domain-modeling` skill (reached via `/grill-with-docs` and `/improve-codebase-architecture`) creates them lazily when terms or decisions actually get resolved.

## File structure

Single-context repo (most repos):

```
/
├── GLOSSARY.md
├── docs/adr/
│   ├── 0001-event-sourced-orders.md
│   └── 0002-postgres-for-write-model.md
└── src/
```

Multi-context repo (presence of `GLOSSARY-MAP.md` at the root):

```
/
├── GLOSSARY-MAP.md
├── docs/adr/                          ← system-wide decisions
└── src/
    ├── ordering/
    │   ├── GLOSSARY.md
    │   └── docs/adr/                  ← context-specific decisions
    └── billing/
        ├── GLOSSARY.md
        └── docs/adr/
```

## When to write an ADR, and what it says

Write one only when all three hold:

1. **It is hard to reverse.**
2. **It surprises without its context**: a reader would wonder why it was done this way.
3. **It was a real trade-off**: there were alternatives, and one was picked for a reason.

Otherwise there is no ADR. A rule goes where it is followed: `docs/standards/`, `docs/architecture/`, an `AGENTS.md`, or a
comment in the code. An ADR that turns out to fail the three is deleted, and what still holds of it moves there.

An ADR says what holds now and why, with the options that were rejected. What the code shows (names, columns, layouts,
lists of kinds) is left to the code.

- **A part that changes is rewritten in place**, with no "Amended by" note, in the change that changes it.
- **A decision that is reversed gets a new ADR**, which names the dropped approach in its Considered options ("We did this and
  dropped it: …"). The old one is deleted in the same change, and every reference to it is moved.
- **A number never changes and is never given to another decision**, since code cites ADRs by number. git keeps the history.
- **There is no `status:`.** An ADR that is here holds.

Older ADRs still carry a `status:` and "Amended by" notes. Fold them into the text of an ADR you change.

## An ADR says whether it is built

An ADR's front matter carries `build:`:

- `none`: not built, and no ticket builds it yet;
- `[1456, 1457]`: the tickets that build it;
- `done`: built in the change that records it, or it decides nothing to build.

An ADR whose listed tickets are all closed counts as built, so landing the last ticket changes
nothing here. A ticket closed as not planned (superseded, a duplicate) builds nothing: list the ticket
that replaces it. Filing the tickets of an ADR puts their numbers in its `build:`. `mise run check:adr`
requires the field from ADR 0178 on; an earlier ADR without it counts as built. A ticket that builds
on an ADR not built yet waits for it or waives it (`issue-tracker.md`, "Before `ready-for-agent`").

An ADR with `build: none` may also carry `terms:`, the glossary terms that name what it decides and
nothing on `main` does, such as `terms: [Set field, Enroll step, Notify]`. A ticket that uses one of
them, as written (the case counts) and outside a `Without ADR` line, names that ADR as if by its
number, so a ticket that asks for a Notify step no spec builds is held like one that names ADR 0125.
List only terms that mean nothing else in the app: `Enroll step`, not `Enroll`, which a Rule's
Action is too. Once tickets build the ADR, its terms no longer count.

## Use the glossary's vocabulary

When your output names a domain concept (in an issue title, a refactor proposal, a hypothesis, a test name), use the term as defined in `GLOSSARY.md`. Don't drift to synonyms the glossary explicitly avoids.

If the concept you need isn't in the glossary yet, that's a signal: either you're inventing language the project doesn't use (reconsider) or there's a real gap (note it for `/domain-modeling`).

## Flag ADR conflicts

If your output contradicts an existing ADR, surface it explicitly rather than silently overriding:

> _Contradicts ADR-0007 (event-sourced orders), but worth reopening because…_
