---
status: accepted
build: [3577, 3578, 3579, 3580, 3581]
---

# An adapter reads older settings, and a fault stops one Connection

Amends [[0293-one-provider-implementation-runs-embedded-or-over-grpc]] (the check of every affected
version before a switch) and [[0335-one-catalog-for-all-external-providers]] (the app and the executors
deployed together, from 1.0). Applies [[0033-upgrades-add-within-a-major-and-never-stop-a-running-instance]]
to a Provider's settings.

## Context

The app stores the settings of every Connection and its senders with the settings version they were
written in. An adapter accepts one version only, the manifest's. When a manifest changes, and at every
start, the app checks and translates all Connections of the Provider in one transaction of at most 30
seconds. This has three faults:

- One Connection whose settings do not open, or that the new manifest refuses, makes the Provider
  unavailable to every Workspace.
- A replica on the new release writes the new version at once. A replica still on the old release then
  treats the account as missing, and holds its sends until it is replaced.
- The app and a remote executor accept only the same protocol version, so they are upgraded together.

## Decisions

- **A fault stops one Connection.** Settings that do not open, cannot be translated or fail the new
  schema stop that Connection: its sends are held, and Needs attention names it. A whole Provider
  stops only when its executor is unreachable or speaks an incompatible protocol, or when the operator
  restricts it.
- **A removed topic or Import stream stops alone.** When a new manifest no longer offers one that a
  Connection uses, only that subscription or stream stops, with an item in Needs attention. The
  Connection's other uses go on, sending included. A manifest removes one only in a Major. A Member can
  remove the subscription of a removed topic, so that the Connection can be deleted or disconnected;
  the adapter cannot be asked to unregister it, so the service may keep calling.
- **The adapter reads older settings.** Each call carries the stored settings and their version, as
  today, and the adapter accepts every version it supports. It translates each one straight to the
  current version, not step by step. A send needs no extra call. `MigrateSettings` stays for rewriting
  a stored row and for opening an edit form.
- **Reading a version comes a Major before writing it.** The manifest names the versions the adapter
  reads and the one version the app writes. A release adds the new version to those it reads; the next
  Major makes it the one written, and a background job then rewrites the rows one by one. The job runs
  every hour, and as soon as a replica finds that an executor runs a new manifest. A new
  optional field raises no version.
- **An adapter reads the versions of its current and previous Major.** An older account is asked to
  authorize again. The contract tests keep an example of each supported version, and read it embedded
  and over gRPC.
- **From 1.0 the app speaks the current and the previous protocol version.** The operator upgrades the
  app first and the executors after it. A new optional field raises no protocol version. Until 1.0 the
  two are still upgraded together (ADR 0335).

These hold the same for an embedded and a remote adapter. The duty to read older settings starts at
1.0: until then a change of settings may ask for a new authorization
([[0200-until-1-0-a-migration-keeps-no-data-of-earlier-releases]]).

## Considered options

- **The app translates before each call.** Every send through a remote adapter would cost a second
  network call.
- **The app decides which version to write.** It has no code for a particular Provider (ADR 0319), and
  a remote executor is released on its own.
- **Write the new version once no old replica runs.** The app would have to keep track of its
  replicas, and a rollback would still meet rows it cannot read.

## Consequences

- An Upgrade crosses a Major through the last release before it (ADR 0033), so the replicas running
  side by side, and a rollback of one release, can read every stored row.
- An app release that bundles adapters writing a new settings version is a Major of the app.
- A Provider that forces a new format at once needs a Major, or a new authorization of its accounts.
