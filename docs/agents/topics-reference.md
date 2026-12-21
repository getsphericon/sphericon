# Reviewing the Site Topics reference

The Topics page demonstrates the Site contract in [ADR 0332](../adr/0332-the-site-contract-follows-the-task.md).
The surface boundary applies even when different clients use the same Go operation. See
[ADR 0331](../adr/0331-each-surface-owns-its-transport-contract.md).

## Reproduce the checks

Use the CI run for the revision under review. The architecture job runs
`mise run check:arch` and verifies the transport boundary. The checks job runs
`mise run generate:check` on a clean checkout and `mise run test:typespec`. Frontend checks run
strict TypeScript over the generated clients and the mocks consumed by the tests. The frontend
test jobs run the routed browser cases in Chromium through Vite with MSW. The Go test jobs
exercise the real HTTP actors, and the end-to-end job runs the Workspace and Mailpit harness.

To locate the relevant browser cases, look at:

- `src/pages/topics/navigation.test.tsx` for a saved filtered page, search and pagination, switching
  to archived Topics, first-load retry and retained rows on failed refresh.
- `src/pages/topics/list.test.tsx` for the empty state, accessible controls, create and rename,
  dirty edits, blocked repeat submission, duplicate names, archive and restore, refusals and refresh.
- `src/components/TopicSelect.test.tsx`, `src/pages/broadcasts/email/EmailBroadcastForm.test.tsx`,
  `src/pages/automations/edit.test.tsx` and `src/pages/contacts/detail.email.test.tsx` for search,
  saved choices, Workspace changes and selecting an archived Topic when recording opt-outs.
- `src/pages/broadcasts/list.test.tsx` for a separate Hey API list and `src/router.test.ts` for
  recovery, including independent Staff and Site sessions.

Review cross-Workspace read and write isolation with the Topic API actor tests
(`internal/api/site/topic*_test.go`). In the end-to-end job, look for
`TestAnOptOutOfATopicStillStopsDeliveryAfterRestoration`. The scenario uses the Site API to
record a Contact's email opt-out, archive the Topic and restore it. It sends a Broadcast under that
Topic and observes the delivered message and the blocked delivery in Mailpit. External API and
Staff actor tests cover their own responses and the headers their callers depend on.

After generation, compare every operation tagged `Site Topics` in `openapi/site.openapi.json`
with `src/generated/site-orval/site-topics/site-topics.ts`. The generated tag has seven operations
covering list, create, read, rename, archive, restore and choice search. The Hey API SDK at
`src/generated/site/sdk.gen.ts` covers the other Site tags. `orval-tags.ts` is the shared include
and exclude list. The editor generation keeps its separate type selection.

## Applying the reference

Model what each task consumes. The table needs related sender links. A choice needs only its ID,
name and archive state. Filter the choices on the server before paging and read a saved ID
independently of the current results. The selector uses Mantine's Combobox so keyboard navigation
also reaches server paging and retry actions. While the saved-ID request loads, the selector can
show the choice just picked in this Workspace.

Keep create and rename separate so each request can evolve on its own. Use the generated schema
for the corresponding write and submit the values through its mutation hook. The server still
validates names and enforces Workspace scope and transition eligibility. Archive and restore
need no input model and use bodyless operations.

Pass canonical route parameters to the same generated query options in the loader and table.
The QueryClient owns invalidation after a write and refreshes visible data after a refusal.
TanStack Form owns submission errors. The submit validator places matching errors on mounted
fields and uses one persistent fallback for general or unmatched errors, since no field can show
those messages. Archive and restore report a failed action once. Two-factor enrollment follows
the shared recovery path.

Orval's Fetch settings return the successful body and expose the parsed error and HTTP status
through `info` and `status`. The shared Site error reader understands this shape and Hey API's
shape throughout the transition. Generated MSW handlers accept deterministic per-test responses
and match requests under `/site`.

Record maintainer acceptance of the demonstrated Topics reference in issue #3426 before
closing it or expanding the rollout.
