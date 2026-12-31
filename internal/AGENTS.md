# Go backend

## Tests

**Read `docs/agents/go-tests.md` before you write or change a Go test, a fixture row or
`internal/testhelper`**: the harness, the fixture catalog, where a use case's tests live and the
actors. What every test there holds to:

- It starts from `testhelper.Setup(t)`, which rides a transaction rolled back at the end.
  `testhelper.Committed()` is for the test that needs a real commit.
- It names fixture rows by the constants of `internal/fixtures`. A state the fixtures lack becomes a new
  row in `fixtures/*.yml`, then `mise run generate` (review rule 10).
- It calls an API surface through an actor of the env (`env.SiteActor`, `env.ExternalScoped`, …).
- It reads a module from the container with `testhelper.Module[*automations.Module](env)`.

## Domain contexts

A domain module lives in `internal/domain/<context>/<module>` (ADR 0102; the order of the contexts
and their easement components are "Domain contexts" in `docs/architecture/modules.md`): identity,
contacts, content, sending, orchestration, insights and instance
(`internal/domain/identity/{workspaces,memberships,users,...}`,
`internal/domain/contacts/{contacts,segments,tags,...}`, `internal/domain/content/{emailtemplates,...}`,
`internal/domain/sending/{outboundmessages,integrations,...}`,
`internal/domain/orchestration/{broadcasts,automations,rules,...}`,
`internal/domain/insights/{setupchecklist,auditlog,...}`,
`internal/domain/instance/{instancestates,upgrade,...}`). Nothing of the core is left flat under
`internal/`: what is there besides the tiers is a driver, the wiring, a tool of `tools/` or test
support (`fixtures`, `dnstest`, `telemetryschema`). A module imports only modules of its own context and
of the contexts below; its tests are not checked, so a test may build what it needs from the harness.
A module moves with its tests, in the same `_test` package and with the same assertions.
Only paths change: a relative path a test reads (`signinprovider`'s `../../../../openapi`) gets the new
depth. The move recipe is at the end of that section of `docs/architecture/modules.md`.
