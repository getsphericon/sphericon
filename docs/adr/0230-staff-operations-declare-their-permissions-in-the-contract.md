---
status: accepted
build: [2422]
---

# Staff operations declare their permissions in the contract

> Amends [[0069-contract-extensions-are-declared-with-typed-decorators]]: `@everyOperationDeclares`
> covers the Staff surfaces too.

ADR 0061 declares the Permissions an operation requires in the contract, and ADR 0069 makes
`@everyOperationDeclares` refuse a surface whose operation declares none, on `/api`, `/service` and
`/site`. The Staff surfaces of ADR 0226 (`typespec/staff` and `typespec/staffee`) instead map their
operations to Staff permissions by hand in Go, and exempt the self-service operations in a switch of
the handler. An operation missing from a map is refused at run time, not when the contract compiles.

## Decision

- Every operation of `typespec/staff` and `typespec/staffee` declares its Staff permission with
  `@requiresPermissions`, and `@everyOperationDeclares` covers both surfaces.
- The self-service operations ADR 0226 lets any signed-in Staff member call (changing their own
  password, replacing their own authenticator) declare that explicitly, with a declaration of
  their own, not by declaring nothing.
- The operation-to-permission maps of the Staff surfaces are generated, as those of `/api` and
  `/site` are. The hand-written maps and the handler's switch go.
- The embedded River UI's routes are not operations of the contract. The server keeps their
  permission checks, the only Staff checks written outside the contract.
