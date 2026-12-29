# Go test harness

`internal/testhelper.Setup(t)` is the standard fixture. Each test process gets a database of
its own, cloned from a template of the migrated schema with the committed YAML fixtures from
`fixtures/` loaded, built once per test run: `mise run test` (the `test-db` tasks) marks the start
of the run on the shared test database, and the fixtures' relative dates count from that instant,
`env.FixturesNow()`, in every process of the run and in the baseline `RealDB` clones too. A test
that expects the calendar day a fixture row fell on (a report's day, a series point) computes it
from `env.FixturesNow()`, or runs the report on that clock, never from `time.Now()`: a run that
passes midnight after the load would look a day off. Then each test runs inside
a transaction that rolls back on cleanup (`dbcleaner`'s `Transaction` strategy, go-txdb underneath:
full isolation, DB stays at fixture state). Tests drive the real server in-memory through **actors** (typed ogen clients, see
below) — no sockets. See `internal/api/site/contacts_test.go`.

`Setup` builds the Instance from the production container (`app.Container`), replacing only the seams it names (clock, database, Edition, senders, DNS, …) with `do.Override`. A module
or a surface gets no wiring of its own in the harness: add its provider to `internal/app/container.go`,
and a test reads it with `testhelper.Module[*automations.Module](env)`, not through a new `TestEnv`
field. A difference a test needs (no System sender, a volume floor) is configuration, set on the
test's config. A test builds a module with `New` only to hand it a seam of its own (a clock, a
sender, an HTTP client, batches of one row), never a value the configuration sets: a retention
window comes through `WithConfig`.

Code under test queues jobs through the real river client, and they wait in the test's transaction.
`env.PerformEnqueuedJobs(t, only...)` works them with their real workers through river's test
executor, ActiveJob's `perform_enqueued_jobs`. It works every job production registers
(`app.JobRegistrations`), an Edition's included (`WithEdition`): the harness holds no list of its
own, and river refuses a job of an unknown kind queued from within a job. A test builds a worker by
hand only to replace something in it (a clock, a DNS zone, a sender, a fence). `env.SystemMail.Messages()` works the queued Notices first (their event consumer and their
sends, ADR 0105), so a test reads them as sent. A test that runs a real river runtime on its
database passes that runtime a sender of its own. The harness registers a consumer of its own that
wants every live event, so `env.QueuedEnvelopes` shows every event a test published, one no
consumer of the application wants yet included. `testhelper.Queued[*events.AuditEntry](t, env,
events.NameAuditEntry)` reads them as one type and fails on any other, so a test never asserts the
type of a queued event itself.

**Ride the transaction unless the test cannot.** A transaction costs the same however much the
test writes, so `Setup` is the default, for a test of a hook, a refusal, a reader of the database,
a worker called directly. A test that needs a **real commit** (concurrent workers, a lock one
transaction holds against another, a statement that fails and must not abort the rest, a river
runtime, a reader of the database's clock) cannot ride one. It takes `Setup(t,
testhelper.Committed())`: the same Instance from the container, over a database of its own whose
writes commit, with everything else of the env as it is (the modules through `Module`, the actors,
`PerformEnqueuedJobs`, `Feed`). Such a test never builds a client or a bus of its own: the bus, its
subscribers and consumers are production's. A race runs on it:
`env.QueueBehindWorkspaceLock(t, s, writers...)` and `env.QueueBehindKey` queue the writers behind a
lock the env holds, `env.HoldOpen` holds a write in flight, and `env.QueueBehind(t, release,
writers...)` queues them behind any transaction the test holds open; each writer must wait for the
hold, as Postgres reports it (`pg_blocking_pids`), and each refuses a rolled-back env.
`env.RunBesideKey(t, key, run)` is the other side: it holds the key and fails the test unless `run`
finishes without waiting for it (a write that must take no such lock). A claim of an Outbound
message is written in a transaction of the bus (under its Destination locks, ADR 0178): a test that
hooks or intercepts it registers on `env.Bus` too (`Use`, `Intercept`), and a hook that writes
writes through the mutation's own client (`m.Client()`), since the env's pool has one connection. Its database
is a clone of a second database the process leases from the same template as `Setup`'s, so both
see the same rows with the same relative dates; the clone is dropped when the
test ends, so no test cleans up by hand or resets state at its start. It costs the clone, ten times
a rolled-back test. A test below the Instance takes a database alone: `testhelper.RealDB(t)` (a
`*sql.DB`, for a raw pool, a migration, river's own middleware), `RealDBURL(t)` (a URL, e.g.
`t.Setenv("SPHERICON_DATABASE_URL", ...)` for a whole `app.App`, or a listener's connection),
`EmptyDBURL(t)` (no schema, to migrate a fresh instance) or `AbsentDBURL(t, name)` (a database not
created yet, for code that creates one). A test whose only reason is `rivertest`, which hands a
worker a `*sql.Tx`, needs neither: the txdb connection serves it as long as the worker does not touch
the database through another handle while the `tx` is open (the pool has one connection). The test role is a superuser (the fixture loader
disables foreign-key triggers), as on the shared test database. A module that seals secrets takes
the server's cipher, `env.Cipher`; a test without `Setup` takes `testhelper.Cipher(t)`, the same key
the fixtures are sealed with, and never loads the configuration for it.

**A document is saved through the real render.** A save renders its document of Email blocks in Go
in the request (`emailrender.Build`, ADR 0218), so every test, `Setup`'s and a module's a test
builds itself, saves through it and stores the body it renders. A test writes a document as the
editor stores it: `testhelper.Blocks` (or `SiteBlocks`, `ExternalBlocks`) from its JSON, or
`ParagraphBlocks` and `ParagraphDocument` for one paragraph of text (`VariableBlocks` with variables,
`LinkBlocks` with a link: a text holds no Liquid). What the render makes of a
block is asserted in `libs/email-editor/emailblocksrender`, whose golden document holds every block.

**Build test scenarios on the committed fixtures (review rules 10 and 11).** Reference fixture rows through the catalog constants below
(`fixtures.BroadcastDraftID`, `fixtures.ContactAliceID`, `fixtures.SegmentActiveID`, …),
never bare id literals (a deliberately missing id such as `999999` is fine). Select the rows a
test expects by those constants (CODING_STANDARDS.md, "Tests select the entities they expect"), and
count only the rows of the test's own fixture scope (review rule 11). **A test starts from fixture
rows already in the state it needs** (review rule 10): a scenario the fixtures do not cover gets
fixture rows in that state, in a Workspace of its own when the state reaches other tests (an active
Hold, a suppression, a default bot, a suspension) or when the test counts rows; `fixtures/workspaces.yml`
says what each scenario Workspace is for, and a Workspace whose figures a test asserts takes no rows of
another scenario.

**A fixture Workspace sends unlimited by default.** The load gives every Workspace of `workspaces.yml` that holds no SMS Sending window
row, or no SMS Frequency cap row, of its own a window open all day and a cap with no maximum
(`fixtures.unlimitedByDefault`, `internal/fixtures/rules.go`): a new Workspace writes no row for them. A Workspace
with rules of its own holds a row for the whole Channel (a country's row does not count) in `sending_windows.yml` or `frequency_caps.yml`, which takes it out of the
default; one that must read the ADR 0134 and ADR 0137 defaults is listed in `fixtures.ReadsDefaultRules` (`DomNoSendingRules`).

A fixture Image's stored file is `fixtures/images/<key>`: `Setup` puts it in the test's
storage, so its address serves; a test that needs a stored picture takes one. Anchor rows flagged "DO NOT change" in the YAML are referenced across the suite —
leave them. The fixture Staff holds and the pending Outbound message are lapsed and stale; a test
that wants a Workspace frozen by those holds stands the clock in their window
(`testhelper.SetupInStaffHoldWindow`). A test of a sending Broadcast takes one of the `Dispatch` and
`Muted` Workspaces, whose recipients are placed, and reads a recipient with `env.RecipientOf`.
The fixtures hold the sign-up items in effect, as a real instance does: no client of the harness
answers for a test: a request that sets up an account carries its `signupItems` (the sign-up helpers
take them, `testhelper.RequiredSignupAnswers` is the required acceptance), a test of a refusal sends its own
answer, a test of a provider sign-in of a new person answers the pending screen with
`RedirectBrowser.AnswerPending`, and an item not in effect is the deleted `RetiredOffers`. A test
names the sign-up items it asserts, never the whole list of the instance.
A test of the Control group (ADR 0163) uses the `Controlled` Workspace, whose open period draws
`ContactControlledMember` into the group and leaves `ContactControlledOutsider` out. A test that needs
a suppressed or opted-out Contact takes one already in that state: Acme's `ContactBounced` and
`ContactComplained` (suppressed), `ContactUnsubscribedEverything` and `ContactOptedOutOfBroadcasts`;
a figure over reachable and unreachable Contacts reads the `Reach` Workspace, and a suppressed phone
an Erasure hashes is `Erased`'s `ContactErasedTexter`.
A test that meets a suspended or deleted Workspace starts from one: `Frozen` (suspended),
`FrozenDoomed` (suspended and deleted), `Doomed` and `DoomedHeld` (inside the deletion window),
`Razed` and `RazedSecond` (past it), `Thawing` (suspended, with lapsed Holds); `env.AfterDeletion`
stands the clock relative to a deletion. A test whose subject is the transition itself goes through
production: `env.DeleteFading` deletes the live `Fading`, and `env.RestoreDoomed` and
`env.RestoreFading` restore.
A test's API token is a fixture row (`fixtures/api_tokens.yml`, ids 905000-909999): `env.ScopedBearerFor`
and the other bearer helpers find the token of a Workspace with exactly the scopes asked, and a scope
set no row holds gets a row there.
A scenario Workspace that sends email takes a verified Sending domain on `codebasics.dev`, and a
fixture Telegram Integration takes its `integration_provider_state` row, and a fixture Connection its
`connection_provider_state` row (what the provider says of the account, ADR 0327).
A test that texts sends through any fixture SMS Integration, with nothing to set up: `env.SMS`
(`testhelper.FakeSMS`) answers for their Provider at the executor contract, so a test scripts a
`FailureKind` and never a Provider's own words, which the integrations module tests. `env.SMSSender`
is a fixture Integration's id and hook URL, `env.PostText` a text to that hook and `env.ReportText`
a delivery report. A test that sends through Telegram uses the fixture bots: `env.AcmeTelegram`
adds Acme's to the fake Bot API (it is Acme's default bot;
a test of a Workspace with no default bot uses `Nobot`), and `env.AcmeSecondTelegram` a second bot
of Acme for a test that needs two. A Telegram scenario test of `internal/jobs` starts from `JtTelegram`, whose Contacts hold fixture
Bindings on its bots (`env.JtTelegram` is bot A, its default; `env.JtTelegramB` the second bot): it does not bind a Contact itself. A test of an SMS or Telegram Broadcast sends one of Lacuna's
drafts, on Telegram through `env.LacunaTelegram`: a Broadcast reaches every eligible
Contact of its Workspace, and Lacuna's Contacts are no other test's. A test of connecting an SMS account connects one of its own
(`testhelper.SMSAccount`).
A test that reads a Webhook delivery's answer takes `testhelper.WithWebhookReceiver`, which bypasses the production allowlist and rewrites
the host of every request, so no test of the URL guard uses it.
The fake Bot API (`telegramtest`) answers in Telegram's own words, and the recorded tests of
`internal/infra/messaging/telegramtest` hold those words to the real Bot API: a change to the provider
or to a refusal of the fake is recorded again with `mise run record:telegram` (a bot of your own,
set up once by `dev/telegram-record-bot.sh`); the blocked-bot test is recorded on its own, with the
bot blocked (`mise run record:telegram -- '^TestRecordedBlocked'`). Recording replaces every identifier of the bot and
the person in the files and fails if one is left.
The `testwrites` analyzer reads the harness as it reads tests: a helper writes a row only when that
write is what its caller checks, and names it in a `// test writes:` comment; a test that calls a helper
that writes names its own reason too. The age of a claim
against the send lease comes from a fixture claim and the injected clock (Acme's
`OutboundMessageStaleClaim` and Bob's pending messages in `Dispatch` were claimed a day before
`FixturesNow`, `Inflight`'s at it), never from a write.

**`env.DB` refuses a change a hook records outside a transaction, as production's client does.**
It carries the Hooks of `internal/domain/identity/workspacefeed`,
`internal/domain/identity/organizationfeed`, `internal/domain/identity/usertombstones`, `internal/domain/sending/trackinghostchanges` and those of
the Edition it is built with (`internal/app/entclient` builds the client, the
harness's through the application's own `entclient.Clients`), which record a change only inside a
transaction, so a module that writes a Workspace's deletion, an owner change, an Organization or its Owners, a User, a Consent
record, the mailings mark, a Tracking host, or a Contact's creation with an email, its email or its
removal outside a transaction fails its tests. A test's own write of such a row, when that
write is what it checks (the write a test of a Hook makes), goes through `env.Feed(t, func(tx *ent.Client) error)`, which makes it as production
does, in a transaction of the bus whose Hooks run and whose work before the commit runs. A module under
test only ever gets `env.DB` or a scope built from it, never the client `Feed` hands its write.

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

## Use cases

A use case (`internal/usecase/<name>`, ADR 0102; the recipe is in
`docs/architecture/use-cases.md`) owns the tests of its operation, in its own `_test` package through its
exports: when a check moves out of a domain module into a use case, its test moves with it and keeps
its assertions (`internal/usecase/tagdeletion` holds the Tag deletion's race with the writes the
Removal check reads under the Workspace lock, `internal/usecase/customfieldretyping` a Custom field
edit's, `internal/usecase/integrationdeletion` the Integration's and
`internal/usecase/sendingdomaindeletion` the Sending domain's, while what the Removal check finds is
tested in `internal/domain/orchestration/removalcheck` against `Module[*removalcheck.Module](env)`,
`internal/usecase/unsubscriberecording` the refusals of an opt-out the API records,
`internal/usecase/visitoridentification` what Identify binds and stitches,
`internal/usecase/contacterasure` what an Erasure leaves behind, the queued work it leaves to its workers and that it is
all or nothing, and `internal/usecase/needsattentionreport` every Kind of the report as an item,
while each owner tests the rule of its own attention read (`broadcasts` which Broadcasts are held
or failed and the pacing of the scheduled ones against the Send cap and the Provider limit, `automations` which Automations
cannot send and their failed runs, `eventsources` which Event sources are quiet, `sendingdomains` which domains are not bulk-ready and which
envelopes are broken, `integrations` the provider standings and limits, `abusedetector` what the
freeze tier judges), `internal/usecase/orderrecording` the window an Order's credit is looked for
over, the Order it is stored on and what the reports make of it, while which click earns the credit
is tested in `internal/domain/sending/outboundmessages` (`LastClick`) and the window's start, the
Reporting currency the first Order sets, what each order Event moves and what the revenue of a
Workspace reads (its currencies, first Order and periods) in `internal/domain/contacts/orders`
(`WindowStart`, `Prepare`, `Record`, `WorkspaceRevenueOver`), and the surfaces keep who may call
them and how a refusal or an item reads). An operation that is
only a driver's work leaves the tier with its tests: `internal/commandline` holds the tests of
a re-encryption run of every stored secret and its report, and the Event history's reads and
replays of a Workspace an operator names by its id. An operation that moves
into the module that owns its subject (ADR 0112) takes its tests to that module's `_test` package:
`internal/domain/contacts/contacts` holds an import's rows (`UpsertBatch`) and
`internal/domain/sending/outboundmessages` the refusals of a Transactional send
(`SendTransactional`), `internal/domain/instance/instancestates` the Release check and the
Telemetry report, `internal/domain/contacts/eventrecording` what the Event recording refuses and
publishes, `internal/domain/sending/callbackinterpretation` what the Callback interpretation makes of
an Ingest hook's facts (built with `New` over `Module[*integrations.Ingest](env)`), `internal/domain/orchestration/automations` the steps of an Enrollment
(`StepExecution`), `internal/domain/identity/secondfactors` the Second factor reset (`Reset`,
`ResetByStaff`, on `Module[*secondfactors.Module](env)`, with the races of a reset against the factor's other
changes), and `internal/domain/sending/connections` what a stream's Reconciliation reads, records, repeats and puts
off (the surfaces keep how a stream and its runs read to a member). A check that needs nothing above its owner moves into the owner the same way
(ADR 0110): `internal/domain/sending/sendingdomains` holds the Sending domain checks (`Verify`,
`Recheck`). `internal/domain/identity/workspaces` holds the check of the typed name when
it deletes a Workspace (`Module.Delete`). The use case is built from the container like a
module, so the API tests reach it through the actors, and a direct test reads it with `Module` and
builds it with `New` as it does a module (above). A test that races the Workspace lock reads it
from a committed env (`Committed`) and runs its writers with `env.QueueBehindWorkspaceLock`.
The container's Step
execution is `Module[*automations.StepExecution](env)`, for a test of how the Instance builds it (its clock) and for a test
that hands it an Event (`OnEvent`), a Rule's enrollment (`EnrollOnRule`) or a step; a test that
drives an Automation over senders, a fence or a clock of its own builds one with
`automations.NewStepExecution`. The Release check and
the Telemetry report are the Instance state module's. A test builds them with
`instancestates.NewReleases` or `instancestates.NewTelemetry`, passing its stub of the release source
or the receiver's client. The server's roles are `Module[*instancestates.Releases](env)` and
`Module[*instancestates.Telemetry](env)`. The re-encryption is built over each owner's `SecretSweeps` on `env.Unscoped`
(`integrations.SecretSweeps(env.Unscoped)`, …) with the cipher under test. A use case of rows no Workspace
owns holds the raw client: the Workspace view's `Module[*workspaceview.UseCase](env)`
(`internal/usecase/workspaceview`, which creates and restores a Workspace; the id retry of a
creation is `workspaces.Creation.CreateIn`'s, tested with an id generator that collides), User deletion's `Module[*userdeletion.UseCase](env)`
(`internal/usecase/userdeletion`, with a proof that no longer fits the User and two co-Owners
deleting themselves at once, raced on a committed env), the Workspace deletion cycle's
erase (`internal/usecase/workspacedeletion`) is built with `New(env.DB, env.Bus, workspaces.New(env.DB, env.Bus, clock), testhelper.Module[*images.Module](env), clock)`,
while the deleted Workspaces an Owner may restore and a deletion with whether its Owner is the only one are
`memberships.Module`'s (`Deleted`, `DeleteWorkspace`), tested over `memberships.New` on a clock of the test's. The exchange
of an OAuth grant (`apitokens.Module`, which holds the raw client too) is driven through the
server's `/oauth` routes, which its driver `internal/api/oauth` serves and tests.
The Sign-up (`internal/domain/identity/signup`, a domain module of identity without a table that
holds the raw client, since neither a User nor its first Workspace belongs to a Workspace when a step starts) is
`Module[*signup.Registration](env)` for password Sign-up, with `Module[*signup.Verification](env)`
for verification and `Module[*signup.OwnerCreation](env)` for an Owner made from a shell. A test of
`SignUp` builds it with `NewRegistration` and a `signup.SignUpConfig`, and its
test of a race on a new address, on a database of its own, replaces the lookup of the address
with one whose first lookup misses (`SetLookup`, the one `export_test.go`, review rule 11).
A use case reads the time from the clock `New` takes (ADR 0104), so a test that needs a moment
builds it with a clock it controls: `testhelper.NewClock(at)`, moved with `Set` and `Advance`
and handed over as `clock.Now` (to `WithClock` for the Instance). A row's `created_at` is stamped
on the wall clock (`TimeMixin`), not on that clock: a test whose clock stands before rows it
created sets it to `time.Now()` before an action that must come after them.

## Fixture catalog

Anchor fixture rows have **named constants** in `internal/fixtures/catalog_gen.go`
(generated; never hand-edit). Reference `fixtures.AcmeID`, `fixtures.ContactAliceEmail`,
`fixtures.AcmeCollectKey`, … instead of bare id/email/key literals, so renaming or
removing an annotated row is a compile error and renumbering is absorbed by regeneration.

To add a name, put a line comment on the row's first line in `fixtures/*.yml` and run
`mise run generate`:

```yaml
- id: 1 # fixture: Acme
```

The generator (`tools/fixturegen`, package `internal/fixtures/fixturegen`) reads the raw
files, so every template expression in fixtures must stay quoted (`'{{daysAgo 1}}'`).
It emits `<Name>ID` plus one constant per catalogued column the row carries (the
list is `catalogColumns` in `internal/fixtures/fixturegen/fixturegen.go`); unannotated
rows get nothing. It fails on a duplicate name or an annotation that matches no row.

### Generated volume

A shape that needs many rows (traffic for a rate, a long list) is a template loop inside the
table's one file, written as comments so the file stays valid YAML for the formatter:

```yaml
# {{range $i := seq 30000 30039}}
- id: '{{$i}}'
  email: 'sent-{{$i}}@example.com'
# {{end}}
```

`seq from to` includes both ends. The loop renders before the file is parsed, so it loads in the
same `Load` as the other rows; loading a table a second time would wipe the first (the loader
deletes every table of its files first), so volume never comes from a second loader. The generator
reads a loop body once and refuses a `# fixture:` name inside one. Every row is one INSERT into the
template of every test run, so keep the volume small and scale the code under test's thresholds
down in the test, with scenarios at day offsets of their own in `events.yml`.

### Credentials and anchor identities

Anchor credentials state their plaintext in the fixture and are hashed at load time by
the `argonHash` (user passwords, PHC argon2id at minimum cost; production verify code reads
the cost from the stored hash) and `secretHash` (API token and Service credential secrets,
SHA-256) template funcs. The generator lifts the quoted literal into `<Name>Password` /
`<Name>Secret`, so `fixtures.OwnerJohnPassword`, `fixtures.AnchorTokenSecret` etc. can
authenticate as that identity; the full token is
`credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.AnchorTokenSecret)`. An
Invitation's link token (`secretHash` too, its `token_hash`) is lifted into `<Name>Token`, so a test
accepts a fixture Invitation with `fixtures.InvitationAcmeOscarToken` instead of inviting. Use them
only on annotated anchor rows, not dev tokens. The test values are plain constants in the
generated file; `.betterleaks.toml` exempts their throwaway passwords from the generic rules.

Anchor tenancy rows: Acme (owner `OwnerJohn`, member `MemberMary`), a second tenant
`Globex` (owner `OwnerJane`, membership `GlobexOwnerMembership`), and `OutsiderOscar`
with no membership. A test must not assume Acme has a single member or that only one
Workspace exists.

## Actors

An **actor** is a ready typed client for one API surface acting as one identity. Ask the
`TestEnv` for it; JWT signing, token generation and hashing (through the production token
code), security sources and the in-memory transport stay inside
`internal/testhelper/actor.go`. Tests never touch JWTs, headers or transports.

| Surface  | Identity                         | Call                                                        |
| -------- | -------------------------------- | ----------------------------------------------------------- |
| site     | fixture user                     | `env.SiteActor(t, fixtures.OwnerJohnEmail)`                 |
| site     | anonymous                        | `env.SiteAnonymous(t)`                                      |
| site     | a recipient's browser            | `env.SiteRecipient(t, "ru-RU")`                             |
| external | anchor token                     | `env.ExternalAnchor(t)`                                     |
| external | Acme token with exactly `scopes` | `env.ExternalScoped(t, "contacts:read")`                    |
| external | anonymous / raw bad credential   | `env.ExternalAnonymous(t)`, `env.ExternalWithToken(t, raw)` |
| collect  | Acme collect key                 | `env.CollectAcme(t)`                                        |
| collect  | Acme key, client at an address   | `env.CollectAcmeFrom(t, addr)`                              |
| collect  | anonymous / raw bad key          | `env.CollectAnonymous(t)`, `env.CollectWithKey(t, raw)`     |

Clients are the generated ogen clients (`siteapi.Client`, `externalapi.Client`,
`collectapi.Client`). JWT expiry comes from the helper's single `now()`, so a clock seam
can be injected there later. Do not mint JWTs, hash tokens, or build security sources or
clients in a test: ask the env for an actor. For a raw bearer (raw HTTP or MCP) use
`env.ScopedBearer(t, scopes...)`, or `env.ScopedBearerFor(t, fixtures.GlobexID, scopes...)`
for another tenant; `env.AgentConnectionBearer(t, email, scopes...)` and `env.PersonalBearer(t, email,
scopes...)` for an Agent connection and a Personal token of an Acme User, `env.MetadataClientBearer(t, email,
scopes...)` for an Agent connection of the client with a host ("Example Agent", agent.example). Such helpers may persist a token with explicit scopes, but only
through the production hash/generate functions.
`env.MCPClient(t, bearer)` connects an MCP session.
A test of the raw HTTP surface (a header, a redirect, a cookie) builds its request and sends it
with `env.Serve(req)`, which returns the recorded answer.

Tenant-isolation tests use the committed Globex rows by name (`fixtures.SegmentGlobexID`,
`fixtures.TemplateGlobexName`, …). Acme's three roles are `OwnerJohn`, `AdminAlice` and
`MemberMary`.
