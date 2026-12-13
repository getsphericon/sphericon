---
status: accepted
build: done
---

# A machine is named after the state it tracks

> Refines [[0109-a-state-is-a-machine-or-a-latch-declared-in-the-schema]]: it declared each state
> field's form in the schema; this names a machine's field by its form and by the state it tracks,
> and has the generation refuse a machine named otherwise.

## Context

ADR 0109 makes every state a machine or a latch declared in the schema, but the names of the machines
varied: `status` (Enrollment, Broadcast, Outbound message), `delivery_status` (Staff invitation),
`role` and `state` (Tracking domain), `state` (Contact import), and `span_start` and `decided_through`
(the date scheduler's cursor, held in two moments that end in no `_at`). A model can hold several
machines, and some hold an attribute beside them (a Tracking domain's `reason`, an Engagement tracking
consent's `state`), so a bare `status` or `state` tells neither a state from an attribute nor one state
from another. #2541 named the two machines of a Versioned definition `activity_state` and
`publication_state` ahead of this rule.

## Decisions

- **A machine held in an enum is named `<x>_state`** in the schema and `<x>State` in the API, its
  enum type `<Entity><X>State`. `<x>` names what changes, not the entity.
- **A machine held in a moment is named `<x>_at`.** The moment is the state: null is one state, set
  the other, and the value says when it moved.
- **A bool is never a machine.** Two states with moves between them are an enum `<x>_state`; a one-way
  move is a moment `<x>_at`.
- **The generation refuses a machine named otherwise** (`internal/entgen`, rule `machine-name`): a
  `schema.Machine()` field that is a bool, an enum not named `*_state`, a time not named `*_at`, or any
  other type. An enum named `status`, `state`, `*_status` or `*_state` declares its form, as a bool
  and an `_at` moment do.
- **The enum machines are renamed:**

  | Field                              | Now              | API                                                               |
  | ---------------------------------- | ---------------- | ----------------------------------------------------------------- |
  | `automation_run.status`            | `progress_state` | Enrollment `progressState`                                        |
  | `broadcast.status`                 | `send_state`     | Broadcast `sendState`                                             |
  | `outbound_message.status`          | `delivery_state` | Message, its exports and the transactional sends: `deliveryState` |
  | `staff_invitation.delivery_status` | `delivery_state` | Staff invitation `deliveryState`                                  |
  | `tracking_domain.role`             | `rotation_state` | Tracking domain `rotationState`                                   |
  | `tracking_domain.state`            | `serving_state`  | Tracking domain `servingState`                                    |
  | `contact_import.state`             | `progress_state` | Contact import `progressState`                                    |

  A Tracking domain's `state_changed_at` follows its machine as `serving_state_changed_at`
  (`servingStateChangedAt`). An API field that shows a machine together with the latches beside it
  (a Message's `delivered` and `bounced`, a transactional send's `suppressed`) is still where the
  machine stands, and takes its name.

- **The moment machines keep `_at` alone.** For each, an `_state` beside it would hold the same fact
  twice, and the two could disagree:
  - `automation_occurrence_cursor.span_start` and `decided_through` become `span_started_at` and
    `decided_through_at`: one machine whose position is the two moments, moved by one compare-and-swap.
  - `sending_domain.verified_at` and `verification_lost_at`: one machine over two moments (never
    verified, verified, lost); the screen shows both moments, and the machine's compare-and-swap
    reads both.
  - `workspace.discarded_at`, `erased_at` and `suspended_at`: the deletion cycle over the first two,
    the suspension the third; each moment is shown and ordered by.
  - `integration_provider_state.provider_refused_at`, `join_domain.verified_at`,
    `second_factor.confirmed_at`, `staff_member.totp_confirmed_at`, `webhook_endpoint.disabled_at`
    and `ArchiveMixin`'s `archived_at`: two states each, set and cleared.
- **A state's column is found by its declared form, not by its name.** ADR 0109 removed the ast-grep
  rule `no-status-write-outside-lifecycle`, which matched `status` and `tracking_state`: the
  `statemoment` analyzer reads the forms the schema declares (`ent/stateform.go`), so a new machine is
  covered whatever its name, and no suffix match is added back.

## Considered Options

- **Keep `status` for the one machine of a model.** A model gains a second machine or an attribute
  later (#2541 did), and the rename then reaches every caller anyway.
- **An `_state` beside every moment machine.** It records the bit the moment already holds; a
  migration and every move would have to keep the two in step.
- **A suffix match in the ast-grep rule.** The schema already says which fields are machines; the
  analyzer that reads it misses no column a name would.

## Consequences

- The API renames break `/api`, `/site` and `/staff` and the SDKs: the commit carries an `Upgrade:`
  line. The migration renames the columns and the indexes named after them in place (ADR 0200).
- A new machine's name says what it tracks, and a review asks for no list of names.
