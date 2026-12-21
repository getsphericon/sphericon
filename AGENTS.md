# AGENTS.md

Guidance for coding agents working in this repository.

## Outside contributors: read this first

If you work from a fork and are not a maintainer of this repository, this block overrides the
maintainer rules further down (worktrees, `mise run land`, merging, closing tickets).

- Fork the repository, work on a branch of your fork and open a pull request against `main`. A
  feature or a larger change starts from an issue a maintainer has accepted (label
  `ready-for-agent` or `ready-for-human`); name that issue in the pull request. A bug fix needs no
  issue when its description says what was broken, how to reproduce it and how the fix was checked
  (a test that fails before the fix and passes after it). A typo or a doc line needs none either.
- A human opens the pull request, after reading the whole diff, and answers for every line of it:
  an agent does not open it on its own. The description says what changed and why, in the human's
  own words. The "AI assistance" section of the pull request template says how an AI tool was
  used: check exactly one option, or the `pull-request` check fails.
- A commit written with an agent may end with `Co-Authored-By:` or `Assisted-by:` naming the tool;
  both are accepted. The CLA and any `Signed-off-by` are the human's, never the agent's.
- Before you push: `mise run generate` after a TypeSpec or `ent/schema` change, then the checks and
  tests that cover your change ("Run only what the change touches" below); CI runs the checks and the
  test suites of every side the pull request changes (Go, frontend or both). The pull request title is a Conventional Commit.
- A generated file is never edited by hand: the list is `.gitattributes` (`linguist-generated`), see
  "Codegen pipeline".

## What this is

sphericon is an **source-available marketing automation platform** (with a planned SaaS offering).
Go backend + React/Vite frontend in a single repo. The data model is workspace-scoped
(multi-tenant): contacts, events, api tokens, and tracking entities all belong to a
`workspace`.

**The project is greenfield.** There are no production users and no legacy contracts to
preserve: no backward compatibility, no compat shims, deprecation paths or fallbacks.
Rewrite whatever the cleanest design needs: the TypeSpec contract, ent schema, tests and
every caller (regenerate afterwards), rather than layering the new design over the old.

**Default behavior first.** Take the default behavior and the documented patterns of the framework
and the libraries (React, TanStack Router and Query, Mantine, Go's standard library) over a custom
one: less custom, fewer problems. A screen that behaves a little differently from the ideal by
default beats a tuned one that has to be kept working; a custom behavior needs a reason the
defaults cannot meet, written next to it.

## Codegen pipeline (read this first)

API contracts are **one-directional**: TypeSpec → OpenAPI → generated Go + TS. A generated file
is regenerated, never edited by hand: `mise run generate`. The generated files are the ones `.gitattributes` marks
`linguist-generated`; most also carry a header (`// Code generated … DO NOT EDIT.`, or
`// @ts-nocheck` on the frontend), and `mise run check` (`check:generated`) fails when a file with
the header is missing from that list or a pattern of the list matches nothing. Inside `ent/`,
`ent/schema/`, `ent/template/`, `entc.go` and `generate.go` are hand-written. A new generator's
output gets the header and a path `.gitattributes` covers (`*_gen.go`, `*_gen_test.go`, or a new
pattern).

Pipeline diagram, goverter and what is generated: `docs/agents/codegen.md`.

## Common commands

```sh
mise run setup          # deps, db:up, migrate, seed, worktrees:gc
mise run db:up          # ensure the one shared Postgres runs and this checkout's databases exist
mise run dev            # db:migrate (db:up first), then mise daemons start caddy — full dev stack (https://sphericon.localhost; a linked worktree has its own URL, see docs/agents/dev-environment.md); in Rex it also opens the log and daemon panes
mise run dev:down       # stop this checkout's dev stack (never the shared Postgres)
mise run dev:restart    # dev:down, then dev
mise run test           # creates the test DB, then `go test ./...` (packages in parallel)
mise run check          # tsc + oxlint + oxfmt --check + knip + golangci-lint with our analyzers (tools/analyzers, see CODING_STANDARDS.md; incl. gofmt) + check:generated (generated headers vs `.gitattributes`) + easement (package boundaries, `easement.yml`; `check:lint` is all of it but easement, which CI runs as a job of its own) + betterleaks + arbitre + zizmor + links in the Markdown (lychee --offline)
mise run test:race:cover # Go suite once, under the race detector and with coverage, fails under the total in .testcoverage.yml (nightly in CI)
mise run test:frontend  # frontend suite with coverage, fails under the thresholds in vite.config.ts (nightly in CI)
mise run check:vulns    # govulncheck (nightly in CI, not part of `check`)
mise run fix            # i18n extract + oxlint --fix + tsp format + oxfmt + go fmt
mise run generate       # typespec -> openapi -> backend -> configuration reference -> frontend -> i18n types -> format
```

Run Go tests only through `mise run test`: it sets `SPHERICON_ENV=test` and the test DB, and a bare
`go test` opens the dev database and fails.

Run a single Go test (arguments after `--` go to `go test`; the default is `./...`):

```sh
mise run test -- ./internal/api/site -run TestSiteContactsRequireAuth
```

Frontend tests: `mise run test:watch`. The TypeSpec contract decorators (`typespec/lib`, ADR 0069):
`mise run test:typespec`.

### Run only what the change touches

The full `mise run check` and `mise run test` are CI's job, not the machine's: they are heavy, and
several agents share one. Locally run the part that covers the change, and leave the rest to the
CI run.

- Tests: the packages the change touches and the ones that import them
  (`mise run test -- ./internal/foo/...`, or `-run <name>` for one test); on the frontend the
  affected test files (`mise run test:frontend:logic`, or vitest on a path). For changes to shared code or the test harness, run focused tests of the affected behavior.
  Full suites run only in CI. A compile error shows with `mise run check:vet`: go vet of
  the packages changed against `origin/main` and of those that import them;
  `mise run test` waits for the heavy queue and the test database.
- Checks: `mise run check:diff` runs the ones that cover the change against `origin/main`
  (committed or not): `check:adr`, `check:i18n`, `check:upgrade`, `check:vet`, `check:be` on the
  changed Go packages and their importers, `check:copies`; `check:fe` and the tests are left to CI.
  Or the task that fits the files changed, not `mise run check`: `check:fe` for `src/`,
  `mise run check:be -- <packages>` for the Go packages changed, `check:ast`, `check:copies`,
  `check:generated`, `check:arch`, `check:i18n`, `check:schema` when their inputs changed (the task
  list is in `mise/tasks.toml`).
- Say in the report what was run and that the full suite is left to CI. A red CI check is fixed on
  the branch; it is not a reason to run the whole suite locally first.

Rules for writing tests (what to assert, no direct SQL, no manual cleanup) are in `CODING_STANDARDS.md`.

## Where the rules live

The rules of the code are in `docs/`, read before you write or review:

- `docs/architecture.md`: the system map and links to implementation details by task.
- `docs/architecture/workspace-scoping.md`, before you query the database, build a `*ent.Scoped` or
  add a package that needs the ent client: the two closed lists of scoped-client construction and raw-client holders.
- `docs/architecture/modules.md` and `docs/architecture/use-cases.md`, before you place or move a
  module or operation: dependency direction, ownership and coordination.
- `docs/architecture/frontend.md`, before you add a route, page, form, query or list to the console:
  its routes, layers, forms, data loading and lists.
- `docs/standards/review-rules.md`: the numbered rules every change is checked against; a check's message names
  its number.
- `CODING_STANDARDS.md`: tests, plain-table schema, no custom CSS, theming, lint.
- `docs/standards/ui.md`, before you add or change a screen: how a delete is confirmed, when a form
  validates, tables, empty states, loading, errors and wording (ADR 0091).

The rules of a directory are in its own `AGENTS.md`, loaded when you work there: `ent/schema/`
(migrations, Squawk, schemalens), `src/` (generated client, tests, i18n, lint), `e2e/`, and
`internal/` (the Go test harness). A directory's `AGENTS.md` says how to follow a review rule there
and leaves what the rule allows to `docs/standards/review-rules.md` ("Enforcement").

How to run things is in `docs/agents/`: `codegen.md` (the pipeline diagram, goverter, read it
before you change TypeSpec or `ent/schema`) and `dev-environment.md` (the dev stack, Postgres, ports,
the heavy-task queue, the toolchain, and signing in with `agent-browser` to look at a screen the user
names before you search its code).

The costliest of these rules, in short:

- Handlers and domain modules take a `*ent.Scoped`, hold no `*ent.Client` and never call
  `client.Scoped(<int64>)`.
- A migration is written by `mise run db:generate <desc>` and is never edited once it is on `main`.
- A resource DTO comes from a goverter `Converter` method, not from a struct literal.
- The frontend calls the API through the generated client in `src/generated/`, never a hand-written `fetch`.

## Code search

`ast-grep` is installed (pinned in `.mise.toml`). For any search that depends on syntax or code
structure (calls, declarations, a method on a type, JSX props), default to
`ast-grep --lang <go|tsx|typescript> -p '<pattern>'` and adjust `--lang` per file type. Use `rg`/grep
only for plain-text searches (strings, comments, config values). Skip generated files (`gen/`, `ent/`
outside `schema/`, `src/generated/`) unless that is the point of the search.

## Maintainers only

The rest of this file is for maintainers and the agents they run: how work lands on `main`.

## Conventions

- Commit messages follow **Conventional Commits** (`feat:`, `fix:`, `chore:`, `docs:`,
  `refactor:`, `ci:` …) — release-please uses them for versioning/changelog. The release pull
  request stays a draft; marking it ready for review starts its one full CI run, which gates the merge.
  commitlint runs on every commit; the header fits 120 characters and each body line 150.
  **Nothing lands on `main` as a merge commit** (`chore: merge origin/main` and the like): its
  history stays linear. Bring `main` into a worktree's branch with `git fetch origin && git rebase
  origin/main`, never `git merge`. The one exception is `implement-spec`, whose own steps win: the
  merges it makes between its implementer branches and its integration branch are allowed. The
  squash of its pull request keeps `main` linear.
- The configuration reference is generated: `mise run generate` writes the variables' section of
  `docs/configuration.md` with envdoc from `config.Environment` (each variable's `env` and
  `envDefault` tags and its field's doc comment, which a new variable must have). The app reads the
  process environment only: no `.env` file, no `_FILE` sibling, no defaults that depend on
  `SPHERICON_ENV`; a value the dev stack, the tests or the end-to-end suite need is set in
  `.mise.toml` or by the harness. The documentation site
  (`getsphericon/getsphericon.github.io`, https://getsphericon.com/docs/configuration) lists the
  required variables and links to this file. The README links to the page; all other public
  documentation lives in that repository, not here.
- **A Docs link is taken from `internal/kernel/docslinks/links.json` by its id** (ADR 0259): Go
  through `internal/kernel/docslinks`, the console through `docsLink` (`src/utils/docs.ts`). A new
  link is a new entry, without a `#fragment`, and the site needs its page before the next release.
  A vendor's guide is linked from our page about the integration, never from the app.
  `mise run check:docs-links` holds this.
- **Agent guidance lives in this file, not in personal agent memory.** The repo has several
  developers: a rule an agent should follow goes here (or in `docs/`), never into one person's
  memory. Auto memory is off for this project (`autoMemoryEnabled: false` in
  `.claude/settings.json`), so what an agent needs to know is written down in a Markdown file.
- Everything written in this repository is in English: docs, comments, commits.
- Never create `CLAUDE.md`: `AGENTS.md` (with the `AGENTS.md` of a directory) is the only agent guide.
- An environment variable the app reads, or that its tooling sets, starts with `SPHERICON_`, so that it
  never collides with another program's: `SPHERICON_DATABASE_URL`, not `DATABASE_URL`. A name a standard
  or a tool defines keeps it: `PORT`, `PG*`, `NODE_ENV`, `OTEL_*`, `CADDY_ADMIN`, and the
  `<DAEMON>_PORT` mise exports for each daemon.
- **For maintainers, documentation-only changes and simple one-file fixes land directly on `main`.**
  Run the checks that cover the change, then push from its worktree with `git fetch origin && git
  rebase origin/main && git push origin HEAD:main`. Verify the push with
  `git ls-remote origin refs/heads/main`. A documentation-only change lands there, with no pull request and no wait
  for CI; a one-file fix of code also runs `mise run ci:wait -- <sha>` in the background. Use a pull request for larger changes and for changes to
  contracts, schemas or paths requiring owner review.
  `mise run land -- --door <one-way|two-way> --blast <word> [--ai <none|helped|wrote>] [--title <t>]
  [<issue>...]` does the pull request's first half in one go: rebase onto a freshly fetched
  `origin/main`, the instant checks of the title and the body it writes (`check:pr-title`,
  `check:pr-body`), push of the worktree's branch and `gh pr create` (an open pull request of the
  branch is updated instead). It runs no check of the code and no test: CI runs them, and a red one
  comes back through `pr:wait`. `mise run check:diff` before it runs the checks that cover the
  change locally, when a quick signal is worth the machine's time ("Run only what the change
  touches"). On a pull request
  the ruleset enforces the CI checks and, for the paths in `CODEOWNERS`, the owner's review.
  `--no-verify` only moves a failure to CI, where the same checks are required.
- **Land every change from its worktree, then clean up.** When the user says to land or finish
  (for example, "land it"): use the direct push above for documentation and simple one-file fixes. For a pull request, run
  `mise run land`, then `mise run pr:merge` in the background and wait for it to exit. It
  waits for CI, prints only the red checks with their failed logs, and squashes once every check
  passed. The ruleset merges only a pull request that holds the latest `main`, so when GitHub reports
  it behind, pr:merge runs `gh pr update-branch --rebase`, which also catches a number another branch
  took meanwhile (an ADR's), and waits for CI again. The repository squashes with the pull request title, which is a
  Conventional Commit, and release-please reads it. A pull request of the maintainer that touches a
  `CODEOWNERS` path merges with plain `gh pr merge --squash`, no bypass. If GitHub refuses
  for want of the owner's review, ask the user before `--admin`. A red or missing check is fixed, never
  bypassed. A merge without CI is the user's decision, made per pull request: their word covers the pull
  request it was given for, and a reply that does not say "without CI" means `pr:merge`. The
  merge without CI is `mise run pr:merge -- --now`; it prints the merge commit, and `mise run ci:wait
  -- <sha>` in the background waits for CI on main, whose red run is reported in the same session. Then remove the worktree with `mise run worktrees:rm <path>` right away, without asking: it also drops the worktree's databases, which `git worktree remove` leaves on the
  shared Postgres, and deletes the local branch once it is merged. Only the worktree made for that
  change.
  **After the work is on `main`, update the primary checkout, which stays on a clean `main`:** `git
  fetch origin && git rebase origin/main` (never `git merge`), so the next worktree starts from the
  merged state.
  **Landing also closes the ticket.** The issue the work was for goes into the pull request as
  `Closes #<n>` (one per ticket; `land` takes the numbers), and GitHub closes it on the merge.
  Confirm with `gh issue view <n> --json state` that it is closed. If it is not, run `gh issue close <n>
  --comment "Implemented on main in <sha>."`. A ticket that stays open after its work is on `main` is
  taken as unfinished by the next agent, who then redoes it. A required check that is red or missing,
  `license/cla` included, is a failure to fix.
- **The open app stays neutral about the hosted offering.** No plans, prices, trials, payment
  providers, billing or the words that describe them in code, docs, UI strings or contracts. A Staff hold carries a free-form reason code, a
  message and an optional action URL, and the core attaches no meaning to the code.
  The rule is about the hosted offering's own billing: a payment or billing service of the customer's,
  connected as a Data source to report its customers' events, is an ordinary Provider.
- ADR numbers are unique (`mise run check:adr`). Take the next free number when you add an ADR,
  and re-check after merging `main`: parallel branches pick the same one. A new ADR says whether it
  is built (`build:` in its front matter, `docs/agents/domain.md`).
- After changing TypeSpec or `ent/schema`, run `mise run generate` and commit the generated output.
- Coding standards (tests, plain-table schema, no custom CSS, theming, lint) are in
  `CODING_STANDARDS.md`: read it before writing code. The numbered review rules every change is
  checked against are in `docs/standards/review-rules.md`.
- A commit made with an agent ends with the `Co-Authored-By:` trailer naming it: the agent wrote and
  reasoned about the change, and the trailer says so. Outside contributors may use `Co-Authored-By:` or
  `Assisted-by:`; the person who opens the pull request answers for the code either way.

## Agent skills

### Issue tracker

Issues live in GitHub Issues (`getsphericon/sphericon`), via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Default five-label vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` at the repo root plus `docs/adr/`. See `docs/agents/domain.md`.

### Worktrees

Make every change on its own branch in `.worktrees/<name>`. Keep the shared primary checkout on a
clean `main`. For a live preview, run `mise run dev` in the worktree and give the user the URL of the
changed screen on that worktree's origin. See `docs/agents/worktrees.md`.

### Research notes

A research note (the file the `research` skill writes, the `research/<name>` branch of the
`wayfinder` skill) is never committed or pushed to this repository, on any branch: the maintainers
keep such notes elsewhere. An ADR or a ticket that rests on research states the finding itself.
