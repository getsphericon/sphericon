---
status: accepted
build: done
---

# The Versioned definition lifecycle is orchestration's and approves its Publish

> Applies [[0195-a-core-port-has-an-outside-party-the-edition-or-several-implementations-behind-it]]
> to the approval of [[0132-what-an-injected-agent-could-do-is-bounded-by-origin-marks-an-egress-lock-and-review]].

## Context

`versioneddefinition`, the lifecycle every Versioned definition shares, sat in content. Its Publish
approves what it makes live and its Revert disowns the draft's Authors (ADR 0132). The approval
lived in `orchestration/approval`, since it confirms hosts through the Known hosts of sending,
a context above content. The lifecycle could not import it, so `Definition` carried `Approve` and
`Disown`, and each kind filled them with a method that only forwarded to its `approval.Approval`.

Making the approval a port of its own would be the needless port ADR 0195 removes: one
implementation, declared by a module below the one that fills it. The approval is no variant of a
kind either: every kind approves the same way, and only its Authors store and the hosts its
versions reach differ.

The only importers of the lifecycle are the Automations, the Rules and their readers, all in
orchestration.

## Decisions

- **`versioneddefinition` moves to `internal/domain/orchestration`**, the context of every kind it
  serves, where it may import the Known hosts.
- **The approval is the lifecycle's own**: `Approval` and `NewApproval` move into
  `versioneddefinition`, `New` takes a kind's `*Approval`, and Publish and Revert call it
  directly. `Definition` loses `Approve` and `Disown`; a kind reads the review of its draft through
  `Lifecycle.Review`.
- `Definition` keeps what each kind does its own way: its store, merge, comparison, write and the
  checks before Publish and Archive.

## Consequences

- No forwarding methods in the kinds, and no port between the lifecycle and the approval.
- A new kind of Versioned definition passes an `Approval` built from its Authors store and its
  hosts; it cannot leave the approval out.
- Content holds the Templates and the Brand kit only.
