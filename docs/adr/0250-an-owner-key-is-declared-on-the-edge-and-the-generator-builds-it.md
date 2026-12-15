---
status: accepted
build: [2609, 2628, 2629, 2630, 2683]
---

# An owner key is declared on the edge, and the generator builds it

> Amends [[0017-workspace-scoping-generated-scoped-client]] ("References agree about their owner"):
> which references the database checks against their owner, and how a key is declared.

## Context

ADR 0017 promises owner-qualified foreign keys, so that an Enrollment's version belongs to its
Automation and a message's recipient to its Broadcast. None exists: every composite key is
`(workspace_id, x_id)`, and the agreement is kept by one writer per pair in Go, which the fixtures
already broke once. An ent edge names one column, and the migration generator
(`internal/infra/devdb/tenantkeys.go`) writes the composite Workspace keys from the ent schema; it has
no way to declare another key. The generator stays the way migrations are made (ADR 0047), so a hook
added to it is not thrown away. The analysis of 2026-12-12 preferred a test of each pair to a key; a
test says what the writers did, a key what any writer can store.

## Decisions

- **An edge declares its owner, and the generator writes the key.** An edge to a child of another
  entity of the same row carries an annotation naming that owner field. The generator writes
  `(workspace_id, owner_id, child_id)` referencing the child's `(workspace_id, owner_id, id)`, and the
  unique key it needs on the child, beside the Workspace key, which stays. A schema test refuses an
  entity whose edges name a parent and one of that parent's children with no annotation, so the next
  pair cannot be forgotten.
- **Where it applies.** The Enrollment's and the Firing's version (`automation_runs`, `rule_firings`,
  both required), and on an Outbound message its Broadcast recipient against its Broadcast and its
  Enrollment against its Automation. A nullable key clears only its own column (`ON DELETE SET NULL
  (x_id)`), so deleting a recipient keeps the message's Broadcast. The message's Enrollment key keeps
  `RESTRICT`: `automation_run_id` is an exported column (ADR 0246), so deleting an Enrollment a
  message names is refused until its owner has cleared the column. The Enrollment's Firing is keyed
  against its Contact too (#2683), `ON DELETE SET NULL (firing_id)` and `ON UPDATE CASCADE`: a Contact
  merge (ADR 0128) moves a Firing to the survivor, and its Enrollments' Contact moves with it.
- **What stays in Go.** That a message naming a recipient also names its Broadcast is a rule about
  values, not a key (review rules, 8); the owning operation checks it. An Event's and an Order's
  version references stay checked by their single writer and a fixture test: the events table is the
  largest, and those references are history that a key would not make truer. A skipped entry's Firing
  against its Contact is checked by its one writer the same way, with a test: the table grows with every
  skip and holds only history. A refresh token keeps no client of its own: its client is its API
  token's, so there is no pair to agree.
