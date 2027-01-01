# Journeys

A journey is a person's path through the running app: a real browser on the real frontend, backend, database and
mail. It holds what the other suites cannot see, that the parts fit together: the frontend tests answer from MSW, and
`e2e/` calls the API and opens no page.

## When a journey is added

All three hold:

1. A break stops people from getting the product's main value, or sends something that cannot be undone.
2. The path crosses several screens, or leaves the app and comes back (a mail, a redirect, a second browser).
3. No cheaper test can fail for it. A rule, a form's errors or one screen's states are a frontend test's
   ([`docs/agents/frontend-tests.md`](../docs/agents/frontend-tests.md)), an outcome of the API a Go test's or `e2e/`'s.

There are few, about five: signing up, importing Contacts, sending a Broadcast and the like. Before a sixth, look for
one to drop. A bug found in production gets a journey only when it passes the same three.

## How it is written

- One file per journey, one test on the path that succeeds, a `test.step` per thing the person does, so that a red
  run names the step. Variants and refusals belong to the cheaper tests.
- The person does everything through the page. Nothing calls the API or the database to prepare or to check; the one
  other source is their mailbox (`mailedLink`, `mail.ts`), and a link is opened as it was mailed.
- A run makes people and data of its own, with a random part in the name (`faker.string`, not
  a word of its lists, which repeat), and deletes nothing: it may run again on
  the same database. An address is at a name under `localhost`, since a sign-up refuses a domain without mail
  (ADR 0117). This is an exception to review rule 10, as `e2e/` is (ADR 0024).
- Elements are found by role and accessible name, in English. Waits are Playwright's own (`expect(locator)`,
  `expect.poll`), never a fixed pause.
- It ends on what the person came for, seen on the page.
- Before it lands, break the product at one of its steps and see the journey fail there.

## Running it

`SPHERICON_DEV_PANES=0 mise run dev`, then `mise run test:journeys` (`-- sign-up` for one file, `-- --headed` to watch).
In CI, `.github/workflows/journeys.yml` runs them on `main` after a change to the app, and on a pull request that changes
`journeys/`. The workflow is not required and `ci:wait` does not read it.

## When it is red

- A failure before the step "Run the journeys" is of the environment and has no trace: read the job's log.
- A failed journey keeps a trace for 7 days: `gh run download <run> -n journeys-traces`, then
  `pnpm exec playwright show-trace <trace.zip>`. The page at the failure is in `error-context.md`, the servers' logs in
  the step "Print the stack's logs".
- A break of the product is fixed in the product. The journey changes only when the path was changed on purpose.
- One that passes on a second run of the same commit is a defect of the journey or its environment: find the cause.
  No retries, no longer timeout without a reason, no `test.skip`.
