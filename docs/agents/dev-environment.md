# Dev environment

Running the stack, Postgres, ports, the heavy-task queue and the toolchain.

Every task runs natively with the toolchain pinned in `.mise.toml` / `mise.lock` (Go and Node
are pinned to the exact versions the `Dockerfile` builds with, Go also to the `go` line of
`go.mod`: bump them together); CI installs the same toolchain with `jdx/mise-action` and runs
the same tasks.
There are no dev containers and no Makefile: tasks live in `mise/tasks.toml`, and a
longer script in a file of its own under `mise/tasks/` (`mise/tasks/db/up` is `db:up`), which `check:shell` reads. The
file has no extension: a worktree also reads the primary checkout's tasks, and with one its name would become
`db:up.sh`. `mise tasks` lists them. The dev stack (Postgres, Mailpit, backend, Vite,
Caddy) is a set of **mise daemons** (`[daemons]` in `.mise.toml`, experimental). Tasks that need
Postgres depend on `db:up` (below) instead of a `db` daemon of their own.

**Git hooks are [hk](https://hk.jdx.dev)'s** (`hk.pkl`, installed by `mise install`'s postinstall hook): each commit
runs the steps over the staged files, and a step's full output is in `.git/hk/output.log` (a linked
worktree's under `.git/worktrees/<name>/hk/`). When a step fails on what `main` itself holds rather
than on the change (two ADRs that took one number), commit with that one step skipped,
`HK_SKIP_STEPS=<step> git commit`, and let the fix to `main` land on its own.

**One Postgres for every checkout.** The `db` daemon (mise `postgres` preset, fixed port 15432)
is declared in `.mise.toml` with `main_checkout = true`: in every worktree it is the **primary
checkout's** daemon (a stable project root that `mise daemons prune` never sees as
deleted); `mise run db:up` starts it from any checkout and nothing else starts a `db` daemon.
A postmaster per worktree takes one of macOS's 32 SysV shared-memory segments
(`kern.sysv.shmmni`), so ~30 worktrees exhaust them and Postgres fails with `shmget ... No space
left on device`. `db:up` is idempotent: a server already answering at `PGHOST:PGPORT` is a no-op
(so two checkouts calling it at once are safe: at most one start, the other waits for the port),
otherwise it runs `mise daemons start db`, then creates this checkout's databases
if missing under an advisory lock. Every task that needs Postgres (`test`, `test:e2e`, `db:*`)
depends on `db:up`, and so does `dev`; `dev:down` leaves the server running
(`mise daemons stop db`, or a bare `mise daemons stop`, stops it for everyone from any checkout). The primary checkout must be on a
commit that has this setup.

`PGHOST`, `PGPORT`, `PGUSER`, `PGDATABASE` and `SPHERICON_DATABASE_URL` are set in `[env]`, so they are
there in every checkout without a daemon, and they override what the shared `db` daemon exports, which is
one database name for all of them. The database is `sphericon_main` in the
primary checkout, whatever its directory is called, and `sphericon_<dir>` in a linked worktree: the
worktree's directory name lowercased to `[a-z0-9_]`, cut to 31 characters plus a hash of the path
when it exceeds 40, so with the `_test`, `_e2e` and `_diff` twins (`SPHERICON_TEST_DATABASE_URL`, `SPHERICON_E2E_DATABASE_URL`,
`SPHERICON_DIFF_DATABASE_URL`; `SPHERICON_DB_NAMES` lists all four) every name stays under Postgres's 63-byte identifier
limit and nothing is truncated or collides. The twins are derived like `SPHERICON_DATABASE_URL`, never
read from the environment: a value inherited from a shell or from the shared pitchfork supervisor
that another worktree started names that worktree's database. Never set `SPHERICON_DATABASE_URL` in `.mise.local.toml`:
an explicit value overrides it. `SPHERICON_PG_HOST` / `SPHERICON_PG_PORT` point every checkout at another server (an
external Postgres): one that answers is used as is and never started. CI runs the same path: its
single checkout is its own primary.

Postgres refuses to run as root, so the `db` daemon does not start in a container that runs as root
and `db:up` fails with that error. Run mise as a regular user there, or start a Postgres 18 of your
own on `PGHOST:PGPORT` (as another user, or via `SPHERICON_PG_HOST` / `SPHERICON_PG_PORT`):
`db:up` uses a server that already answers.

Never hand-name a scratch database. `mise run worktrees:rm <path>` removes a worktree with its
databases (the four of `SPHERICON_DB_NAMES`, the test workers' `_w<i>` clones and `_tpl_<hash>` templates) and
its daemons, from the primary checkout. `mise run worktrees:gc` (also run by `setup` and
`worktrees:prune`, and by `db:up` of the primary checkout in the background at most once a day, never on CI or with
`SPHERICON_PG_HOST` set; its log is `<git dir>/sphericon-gc.log`) is the net under it for a worktree
deleted any other way; `--apply` to act, a dry run otherwise. It drops the shared server's databases that
no live worktree's `SPHERICON_DB_NAMES` covers and runs `mise daemons prune --yes` for dead state; it
refuses to drop anything when it cannot enumerate or read a live worktree, including one on a
commit from before `SPHERICON_DB_NAMES` (rebase it onto main), and never touches the primary's daemon.
The `testdb_tpl_*` databases are what pgtestdb left behind: `testhelper.RealDB` no longer uses it,
but the server still holds its leftovers, owned by no checkout. gc drops an instance after a day (a
plain `DROP DATABASE`, refused while anything is connected) and a template after a week. Delete
that step of the gc task once none is left.
`mise run worktrees:prune -- --apply` first removes the worktrees whose branch is already in
`origin/main`. A worktree from before this setup still runs its own `db` daemon: it retires with
its next rebase onto main plus `mise daemons stop`. Several tasks in one command need `:::` between
them (`mise run check:frontend ::: check:deps`); otherwise the extra names become arguments.

The Go build cache is the machine's, so every `db:up` of any checkout, and with it every test run,
runs `mise run gocache:trim` in the background, never on CI (its log is
`<git dir>/sphericon-gocache.log`). Under `SPHERICON_GO_CACHE_LIMIT_GB` (40 by default) it does
nothing; past it, it deletes the least recently used entries until the cache is down to three
quarters of the limit, never one used within two hours, which a running build may still read. With
a dozen worktrees the cache grows by gigabytes an hour, so a daily sweep of the entries unused for a
day let it fill the disk. Never `go clean -cache` while builds run: it pulls their files from under
them. `GOFLAGS=-trimpath` in `.mise.toml` keeps each worktree's path out of the cache keys, so a
worktree builds the code it shares with another from the cache.

That holds only where `.mise.toml`'s environment applies: `mise run`, or a shell with
`mise activate`. Claude Code's Bash tool is a non-interactive shell without it, where a bare `go`
built with the checkout's path and cgo in its keys: a second copy of everything, which once made up
over a third of the cache. So `.claude/hooks/mise-go-shims.sh`, a `SessionStart` hook, puts mise's
wrappers of `go` and `gofmt` first in the tool's `PATH`: outside a mise task a wrapper runs mise's
shim, which applies the environment of the directory it is called from. Inside a task it runs the
`go` the task's `PATH` holds, since the shim would apply `.mise.toml` again over the task's own
variables (`mise run test`'s test database).

Test packages run in parallel, each process on a database of its own, through
dbcleaner's `postgres.WithTemplate` (wired in `internal/testhelper`): it leases `<test db>_w<i>` (an advisory
lock on the shared test database, released when the process ends), cloned from
`<test db>_tpl_<hash>`, a schema-only template built once per hash of the schema and the bus. The
fixtures are loaded into the worker at the start of every process, because they use relative
dates. `SPHERICON_DATABASE_URL` is rewritten to that database for the process, so a test that loads the
config reaches it too. `worktrees:gc` keeps these with their checkout. The end-to-end suite keeps
one database and `-p 1`.

A test that needs a real commit (`testhelper.Setup` with `Committed`, `RealDB`, `RealDBURL`) takes a clone, not the worker's
transaction: the process leases a second worker from the same template (`<test db>_w<j>`), loads the
fixtures into it at the same moment as into the first, and never connects to it again, so each
test is `CREATE DATABASE <test db>_w<j>_c<n> TEMPLATE <test db>_w<j>` (tens to a few hundred
milliseconds) and a drop when it ends. Both databases hold the fixtures with the same relative
dates. The clones a killed run left are dropped by the next process that leases that worker, and gc
keeps them with their checkout. `EmptyDBURL` is a scratch database with no schema, and
`AbsentDBURL` the name of one that is not there yet, dropped with the test whatever it made of it.

**Heavy tasks queue machine-wide.** The CPU-heavy commands (`go test`, `golangci-lint`, `tsc`,
`knip`, vitest, ent/ogen/goverter generation) run through [`heavy`](https://github.com/mokevnin/heavy)
(`"github:mokevnin/heavy"` in `.mise.toml`; also `brew install mokevnin/tap/heavy`), which holds one
of a few slots for the command's duration. A slot is an exclusive `flock` on a file in
`${TMPDIR}/heavy/default` (`HEAVY_DIR`, `HEAVY_POOL`), shared by every checkout and agent on the
machine, and the kernel frees it when the holder dies however it dies. A run that finds all slots
busy prints `heavy: all N slots of pool 'default' are busy, waiting for one` and waits, so ten agents
starting `mise run check` together take turns instead of starving each other. `HEAVY_SLOTS` sets how
many run at once (default: a quarter of the cores, at least one); `heavy --status` shows who holds
them. In CI a heavy command runs at once with no queue, and so does one started inside a held slot
(`HEAVY_HELD`). Wrap a new heavy command the same way: `heavy -- <command>`.

A timing of a Go tool on this machine includes whatever the shared build cache lacks at that moment:
the first of two runs pays for both. An A/B of a Go tool runs in CI, each variant on its own runner.

`mise run test` leaves shuffling off, on a pull request and on `main` too: any `-shuffle` flag
disables Go's test result cache, and without it an unchanged package is `(cached)` on the next run,
in CI from the build cache `main` saves (`-count=1` forces a run). Go keys a file a test reads by
its size and modification time, not its content, so CI dates the checkout by content first
([go-cache-action](https://github.com/getsphericon/go-cache-action)). The nightly `test:race:shard` runs with `-shuffle=on` (the seed is printed; reproduce an order with
`mise run test -- -shuffle=<seed>`), so a test must not depend on another's side effects.

**Nightly, not per PR.** `.github/workflows/nightly.yml` runs `mise run test:race:shard` (the Go suite once, under the race detector and with coverage, over three runners) with `mise run check:coverage` over their profiles,
`mise run test:frontend` and `mise run check:vulns` (govulncheck) once a night and on demand
(`workflow_dispatch`). A scheduled run skips the jobs that depend only on our code when `main` has not moved since the last successful scheduled run (its `gate` job); the dependency scan and the external links run every night. A pull request runs the tests without coverage. The coverage floors in
`.testcoverage.yml` (Go) and `vite.config.ts` (frontend) are raised when coverage rises, never
lowered. A new advisory can fail
`check:vulns` with no change on our side, so it is deliberately not part of `check`: put a check
there when its result does not depend on the diff under review. Its summary also has where CI's time goes
(`mise run ci:timing`, which runs locally too): each CI job's median and max over the last
successful pull request runs, with its longest steps.

**Dependency versions.** No bot opens update pull requests for them: a maintainer moves the dependencies by
hand. `mise run update` moves the npm and Go ones; the pinned Actions in `.github/workflows/`
(`mise run update:actions`) and the base images of the `Dockerfile`s are bumped in a commit of their own.
A dependency under a license that `mise run check:licenses` does not list is refused in CI (`mise/tasks/check/licenses`
says what to do with it).

**Tool versions.** `.mise.toml` declares most tools as `latest`; `mise.lock` pins them, and nothing
moves the lock but a commit. `.github/workflows/tools.yml` runs weekly and keeps one pull request open
(`mise/upgrade-tools`, `[upgrade_prs]` in `.mise.toml`) with every tool whose newer release is at least a week
old; a closed one stays closed until a newer release comes. CI tests it, and the maintainer merges it. By hand:
`mise upgrade <tool>`, committed as `build(deps):`. A tool marked `lazy` is installed
when one of its commands first runs. The agent skills (`[skills]`) are locked and moved the same way:
`mise install` links them into `.agents/skills` and `.claude/skills`, and `mise skills upgrade <name>` moves one.

## Dev environment

`mise run dev` starts the mise daemons (`.mise.toml`) behind Caddy with HTTPS at
**https://sphericon.localhost** (run `caddy trust` once). The external API is also exposed at
**https://api.sphericon.localhost** — Caddy rewrites `/*` → `/api/*` to the same backend, so
the subdomain root mirrors the binary's `/api` path (RudderStack-style edge; the binary
stays path-based). In prod the ingress in front of the binary does the same rewrite for
`api.sphericon.app`. Daemons: `db`, `dns` (CoreDNS for Sending domain and Join domain verification: `dev/Corefile`, zones in `dev/dns/`, UDP and TCP on :16353, offset in a linked worktree; the backend reads it through `SPHERICON_DNS_ADDR`), `mailpit` (web UI at :8025, behind Caddy at **https://mailpit.localhost** (`SPHERICON_MAIL_HOST`); SMTP :1025),
`backend` (real Go server under air on `:3300`, hot reload), `frontend` (Vite on `:5173`),
`spotlight` (Sentry's local dev server, `sentry local`, on `:18969`: the dev app's Sentry SDK sends it
every browser error, see "Reading the stack's errors"),
`demo` (Vite on `:5373`: the Brightpath site, `demo/brightpath`, a customer site on its
own origin `brightpath.localhost` that sends events through `@sphericon/analytics` and the
`@sphericon/node` SDK; it is not part of the release image), `caddy` (:443). Inspect with `mise daemons ls|logs|status`. Migrations run via goose
(`mise run db:migrate`); the backend does not self-migrate. After a pull with new migrations it
starts anyway and every page shows the error page with a "Run pending migrations" button, which runs
them (ADR 0033). Dev defaults (JWT secret, dev
`SPHERICON_ENCRYPTION_KEY`, SMTP) live in the `[env]` table of `.mise.toml`, the app's only source
besides the shell (it reads no `.env`); personal overrides go in the gitignored `.mise.local.toml`.

The stack runs in the `saas` Mode (ADR 0060): Sign-up is open and asks to verify the address, and the mail is in
Mailpit. To run it as `selfhosted`, set `SPHERICON_MODE = "selfhosted"` under `[env]` in `.mise.local.toml` and
run `mise run dev:restart`. The tests and the contract server do not read the stack's Mode.

**Panes in Rex.** Run inside the [Rex](https://www.superlogical.com/rex) terminal, `mise run dev` also
splits the pane it ran in (`mise/scripts/dev-panes.sh`): the backend's log above it across the full
width, `pitchfork tui --compact` with this checkout's daemons to its right, and under the dashboard
every daemon's warnings and errors (`dev-panes.sh errors`). A second `dev` keeps them, or reopens
all three when one was closed; `dev:down` and `worktrees:rm` close them. Anywhere else, CI
included, nothing changes. `SPHERICON_DEV_PANES=0` turns it off inside Rex.

An agent that needs a stack for its own work (a live preview, a check of a change) runs
`SPHERICON_DEV_PANES=0 mise run dev`, so the user's terminal stays as they left it, and
`mise run dev:down` once the work is done.

**Reading the stack's errors.** `dev` empties the logs of a stack that is not running, so they hold
the current run only. An agent reads the warnings and errors of every daemon with
`sh mise/scripts/dev-panes.sh errors --once` (it prints and exits; the pane's own command follows
them and never exits). A browser error comes with its context from the `spotlight` daemon: in development
the app's Sentry SDK sends it every uncaught error and unhandled rejection, its log gets one line
per error (`mise daemons logs spotlight`), and the full events, each with its stack and the
requests (URL and status, an aborted one included), navigations and console lines before it, are
read from the server's stream: `curl -sN -m 2 "$SENTRY_SPOTLIGHT"` prints the events it keeps as
`data:` lines of JSON (`breadcrumbs` holds that context), and the viewer whose link `dev` prints
shows them to a person. `dev` returns once Vite transforms `/src/main.tsx` (`ready_cmd`), so the
first page opened after `dev` or `dev:restart` renders.

**Metrics and traces.** `mise run dev:telemetry` starts VictoriaMetrics, VictoriaTraces and Grafana in
Docker, as container daemons of the primary checkout (the `telemetry` group in `.mise.toml`), one set per
machine for every checkout: `mise daemons logs grafana` reads their logs. `dev:telemetry:down` stops
them and keeps what they stored, a week of it. They do not come back by themselves after a restart of
Docker or the machine. A checkout's backend exports to them when its
`.mise.local.toml` sets `SPHERICON_DEV_TELEMETRY = "1"` under `[env]`, from its next start
(`mise daemons restart backend`): the tests and the other daemons never export. Grafana at
http://localhost:3000 opens on the Sphericon dashboard, whose Checkout filter tells the worktrees apart;
its Explore searches the traces. The dashboard and the data sources are files (`dev/telemetry/grafana/`), so a
change made in Grafana is kept by exporting the dashboard's JSON over
`dev/telemetry/grafana/dashboards/sphericon.json`. Metric names read as on the Prometheus listener
(`docs/metrics.md`). Logs are not there: they stay on stdout (ADR 0224), each line with its `trace_id`.

**Which stack wrote a line.** Log lines name no checkout, and every worktree has its own database in
the one Postgres (`sphericon_<worktree>`). A job id from a pasted line is found with
`for d in $(psql -Atc "select datname from pg_database where datname ~ '^sphericon' and datname !~ '_(test|e2e|diff)$'"); do psql -d "$d" -Atc "select current_database(), kind, state from river_job where id = <id>"; done`;
the one database that answers is the stack.

**Signing in.** Every seeded user's password is `password`; the demo Workspace (`/workspaces/20`) is
`maya@brightpath.example`'s. Maya is also the admin of Lakeside (`/workspaces/21`), a member of
Orbit (`/workspaces/22`) and the owner of Sandbox (`/workspaces/23`), a Workspace as its creation
leaves it. `mise run db:seed` reloads `fixtures/` into the running stack; a new worktree's database
holds no users until it runs (`dev` migrates only), and sign-in answers 401.

A screen the user names is looked at in the browser before its code is searched. An agent signs in
with `agent-browser` on this checkout's origin (`SPHERICON_APP_URL`, from inside the checkout). The
console is a single-page app: `open` returns before it renders, so a `wait` follows every `open`, or
the snapshot is blank and the fields are not found. The session stays signed in across later calls.
On `/sign-in` the page starts a Passkey autofill ceremony, and in agent-browser's Chrome a mouse click
on the page does nothing there (not on "Sign in", nor on any other control): the form is submitted
with the Enter key in the password field.

```sh
agent-browser open "$SPHERICON_APP_URL/sign-in" && agent-browser wait --load networkidle
agent-browser find label Email fill maya@brightpath.example
agent-browser find label Password fill password
agent-browser press Enter
agent-browser wait --url "**/workspaces/**"
agent-browser open "$SPHERICON_APP_URL/workspaces/23/settings/sending-providers" && agent-browser wait --load networkidle
agent-browser screenshot
```

**A public URL for the running stack.** `mise run dev:tunnel` opens a Cloudflare Quick Tunnel
(`cloudflared`, no account) to this checkout's Caddy and prints a random
`https://<name>.trycloudflare.com`, alive until Ctrl+C: enough to open the app on a phone. The
tunnel sends `SPHERICON_APP_HOST` as Host and SNI, so Caddy, Vite and the backend see the usual origin, but
`SPHERICON_APP_URL` stays local: sign in with a password (a Passkey is bound to the local host),
links in sent mail point at the local origin, and HMR does not reach the phone (reload by hand).
The dev stack's secrets and seeded passwords are public, so close the tunnel when you are done.

**Ports and origins per checkout.** Every daemon declares `port = { auto = true, base = <port> }`:
the primary checkout gets exactly the ports above (caddy 443, vite 5173, backend 3300, mailpit
8025/1025, metrics 9090); a linked worktree gets one slot offset (`base + N`, the same `N` for all
of its daemons), so many stacks run at once. The slot comes from a hash of the checkout's path,
not a registry: two worktrees can land on the same one (two of 14 here did), and then the second
stack fails to start with an error naming the daemon and the other project. Pin the later one
in its `.mise.local.toml` (`[daemons.backend]` ... `port = 3601`, the same for `frontend`,
`mailpit` and `caddy`, and their second ports, such as `ports.smtp = 1700`). mise
resolves the ports at config load, so
`[env]` templates them (`PORT`, `SPHERICON_MAILPIT_SMTP_PORT`, `SPHERICON_METRICS_ADDR`, `SPHERICON_APP_URL`, `SPHERICON_APP_HOST`, `SPHERICON_API_HOST`), and
the Caddyfile (`{$BACKEND_PORT}`, `{$SPHERICON_APP_HOST}`, ...), `vite.config.ts` and the `ready_cmd`s read the
exported `<NAME>_PORT` (`ready_port` cannot be templated). A daemon's second port (SMTP, metrics,
Caddy's admin API: `CADDY_ADMIN`, what `caddy trust --address "$CADDY_ADMIN"` reads) is a named port of
its declaration (`ports.<name>`) with that same offset; Caddy's HTTP redirect listener (`SPHERICON_CADDY_HTTP_PORT`: 80 in
the primary checkout, 4000 + offset elsewhere) is per instance too. A linked worktree's origin is
`https://<dir-name>.sphericon.localhost:<caddy port>` (API: `https://api.<dir-name>.sphericon.localhost:<caddy port>`):
browser cookies are shared across the ports of one host, so a per-worktree host keeps the session
cookies apart; `*.localhost` resolves to loopback and Caddy's internal CA signs each name.
`mise env | grep SPHERICON_APP_URL` prints it. Caddy stays the edge instead of pitchfork's own proxy
(`proxy = "<label>"`, stable per-worktree hostnames) because that proxy needs per-machine setup
(`pitchfork proxy setup`: DNS, trust store, ports), would still leave the primary on Caddy's :443,
and Caddy already does the `/api` rewrite and the path routing in one file.
