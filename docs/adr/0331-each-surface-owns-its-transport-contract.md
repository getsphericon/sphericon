---
status: accepted
build: [3414, 3415, 3416, 3417, 3420, 3421, 3422, 3423, 3424, 3425, 3426]
---

# Each surface owns its transport contract

> Amends [[0111-every-entry-point-is-a-driver-that-calls-one-operation-of-the-core]] on shared
> TypeSpec models and [[0103-every-error-is-the-default-problem-response]] on shared error bodies.
> The rule that a driver calls one operation of the core stands.

A Topic has one rule for when it can be archived. Its external API needs a stable representation
for integrations, its console table shows related senders, and a picker needs only enough to
identify a choice. A shared transport model makes a change for any one of these consumers a
decision for the others. Today even rendering an external error depends on a generated site type.

## Decision

Each surface owns its TypeSpec operations, request and response models, validation, pagination,
error format and codes. Its Go handlers and mappings use its own generated types. Two surfaces
may declare the same fields today and change them independently tomorrow. Do not import or
derive one surface's transport models from another's, or place those models in a common package.
The resource routing conventions of [[0330-every-url-follows-resource-routing]] still apply.

- The external API (`/api`) serves integrators. It keeps its SDKs, conditional writes and Problem
  Details under [[0222-the-external-api-follows-http-standards-then-stripes-practice]].
- The web console (`/site`) answers the tasks of the web client under
  [[0332-the-site-contract-follows-the-task]].
- The Staff console owns its contracts even where its UI uses the same libraries as the web
  console. Each contract can use the same design principles without importing web console DTOs.
- A future mobile client gets its own API. Its tasks will determine the operations, authentication,
  validation and errors when that client is designed.

Share the Go domain model, business operations and storage. The core decides whether a Topic
can be archived and returns the reason for a refusal. Each driver translates the result for
its caller. A driver must never need another driver's generated package to do that. Domain
invariants and authorization remain server responsibilities.

## Consequences

One package is no surface's driver and reads more than one contract: the intake record
(`internal/api/intakerecord`, [[0260-intake-is-counted-where-it-is-written-with-no-tenant-label]]),
which decides what is recorded of a call that takes Events, for both surfaces that take them. It
imports their generated packages and no driver, and only the wiring imports it.

The architecture check rejects every other dependency across these boundaries. Test each surface's wire contract
independently. A test can establish that two callers encounter the same business rule without
requiring byte-for-byte equivalent answers. This trades some duplicate declarations for the
ability to change one client without regenerating an unrelated contract.

`mise run check:surface-boundaries` runs as part of `check:arch`. It checks resolved TypeSpec
references and the Go imports and symbols used by driver and mapping packages.
