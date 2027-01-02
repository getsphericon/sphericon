# Module boundaries and ownership

[Architecture](../architecture.md) → Module boundaries and ownership

## Libraries

[ADR 0304](../adr/0304-libraries-live-beside-the-application-in-one-module.md) places libraries
below the application and says what may be one: code with a subject of its own, whose rules the product
does not decide. Each has its own easement component. Run `mise run test -- ./libs/...`
for the Go interfaces. The browser imports private workspace packages.

- `libs/calendar` owns local dates and sending windows.
- `libs/liquid` and `@sphericon/liquid` recognize tags in templates. `libs/liquid/liquidhtml` reads the
  markup of an HTML template before it renders.
- `libs/email-editor` and `@sphericon/email-editor` share document rules and use Liquid for tags.
- `libs/message-links` and `@sphericon/message-links` find and rewrite plain HTTP(S) links.
  They use Liquid to scan past tags in URLs. Telegram selects the text nodes and anchor addresses
  that can contain links. The application supplies tracked destinations.
- `libs/sms` and `@sphericon/sms` measure encoded text, check caller-supplied limits and use
  Message Links to count each shortened URL at its configured length. Go and TypeScript read
  the same test examples for URLs, character counts and segment boundaries.

## Package boundaries

**Package boundaries are checked by easement (`easement.yml`, `mise run check:arch`).** A surface
package (`internal/api/{site,external,collect,forms,staff}`) never imports another surface, the core (`internal/{kernel,infra,domain,usecase}`)
imports no surface, and only the wiring packages (`internal/app`,
`internal/server`, `internal/testhelper`, `internal/doctor`, `internal/healthcheck`) assemble them. The wiring names no Edition: a program hands it one ([Edition](edition.md), ADR 0393). The drivers (ADR 0102) are the API surfaces, their shared security
handlers and Problem mapping (`internal/api/auth`, `internal/api/problem`) and the modules `/ui`
and `/api` are both built from (`internal/api/surface`, component `api-surface`), the public endpoints
with no contract (ADR 0111: the tracked links `internal/api/tracking`, the Ingest hook
`internal/api/hooks`, the edge's TLS question `internal/api/tlsask` and the image route
`internal/api/media`, components `api-tracking`, `api-hooks`, `api-tlsask` and `api-media`, with the
surfaces' rules; `internal/server` keeps the router and the
middleware), the record of what an intake call became (`internal/api/intakerecord`, component
`api-intakerecord`, which only the wiring imports), MCP (`internal/mcpserver`,
component `mcp`, with the surfaces' rules), the job runner (`internal/jobs`, component `runner`) and the command line (the `sphericon` binary's
commands in `internal/commandline/commands` and their driver package `internal/commandline`, which holds what they
print, component `cli`, ADR 0111): each receives input, calls one operation of a domain module or
a use case and returns or records the result (review rule 5, analyzer `driverops`), and no core
tier imports one. A driver reads no table either: a job scopes to the Workspace its args name, and the
module it then calls reads the row in that scope (`driverops` fails any read). A domain module
or a use case writes to no `io.Writer` (ADR 0104, ADR 0111, analyzer `nowriter`): it returns a value or an iterator
(`iter.Seq2`), which a command prints and an HTTP handler streams (`internal/kernel/seqreader`
turns the chunks of an export into the response's body). A domain operation is called the way a use
case is (ADR 0167, analyzer `callshape`): it is a method of an exported type its constructor `New…`
builds from every dependency, the clients and the clock included (a module may have several such
types, one per role), it takes the context, the scope and at most two arguments, and it returns a value
and an `error`. A command takes the
modules and use cases it calls from the command app (`app.NewCommandApp`), whose accessors build
each from the container only when a command asks for it; the command line is the one driver that
imports the wiring, and it holds neither the raw client nor the container. Only the wiring imports MCP and the runner, and it hands an
Edition's jobs to the core's job client as `jobextension.Registration`s. A domain module or a use case does the work as a function
and may queue a job (its args, river's insert), but declares no worker and no periodic job: a
runner calls the function, and easement forbids river's `WorkerDefaults`,
`AddWorker` and `NewPeriodicJob` below them. A new wiring package of the core is added to the `wiring` component, never to a
baseline. The vocabulary (`internal/vocabulary`, component `vocabulary`, ADR 0253) is the bottom
application tier: the types a table stores and the packages they are built from, such as `channels`,
`providers`, `mailboxprovider`, `holdreason`, `skipreason`, `deferralcause`, `systemevent`,
`emailaddress`, `apiversion`, `timezone`, `closedset`, and the stored definition documents the ent
schema types its `jsonb` columns with (ADR 0169: `conditiontree`, `automationstep`, `ruleaction`,
`httpspec`). It imports only itself, libraries and the bounds (the packages of `internal/kernel/bounds`, one per owner, component
`kernel-bounds`: `emailaddress` imports its own and `ent` those of the columns it sizes), and the generated `ent` imports no other kernel package, so a new message, field
name or error code does not rebuild it. A vocabulary type refuses with its own error; the wrapper in
`validation` that reads it from input gives the refusal its code and message. The kernel
(`internal/kernel`, component `kernel`, ADR 0102) sits above it: the packages that import none of
ours but the kernel, the vocabulary and libraries, such as `tokenscope`, `jobkind`, `jobrun` and the helpers that
know no domain module (`i18n`, `validation`, `pagination`, `patch`, `secrets`, `credentials`,
`ratio`, `editorlength`, and the renderers `emailrender` and
`telegramrender`). Every component may import both, and easement fails their import of any other package
of ours, the generated `ent` and `gen` trees
included; a package that needs one is not kernel. The infrastructure (`internal/infra`, component
`infra`, ADR 0102) sits above it: the bus (`events`), the database connection and
migrations (`db`, `devdb`, `postgres`), the message providers (`messaging` and its providers, which sign
email with the verified Sending domain key the message carries), the
outbound HTTP calls (`httpcall`, `webhook`), the release host's adapter (`releasehost`, which the
Release check and `upgrade` read GitHub Releases through, ADR 0195), the request throttle (`ratelimit`), the Login throttle (`throttle`), `logging`,
OpenTelemetry (`telemetry`, served by `sidelistener`) and the process's configuration (`config`,
which stays at the root). Every component may import it, and easement fails its import of
anything of ours but the kernel and the generated ent client: the bus knows no consumer, and no rule of one: Order recording (the Workspace's order-facts lock, the `FOR SHARE` read of the source Event, the Contact copied for attribution) is `usecase/orderrecording`, which runs its transaction through `Bus.WithinScopedTx` and takes the lock with `Bus.LockIn`, and `OrderEvent` is `orders`' (the wiring registers the consumers; `suppressions` handles delivery notices on the publishing transaction, and the send-outcome
counter of a bounce or a complaint is `jobs.RecordSendOutcome`, registered with `Bus.OnStored`; the intake counters
of `intakemetrics` count a write through `db.AfterCommit`, once its transaction committed), and
the database package installs no ent hook (`internal/app/entclient` builds every client). No core
tier (kernel, infrastructure, domain) imports an API surface's generated package (component
`gen-surfaces`): what the core shares with a contract is generated into the kernel, as the scope
vocabulary is into `internal/kernel/tokenscope`. The one exception is the Telemetry contract's
client (`gen/telemetry`, component `gen-telemetry`), which the Telemetry report of the Instance
state (`internal/domain/instance/instancestates`) sends with. The drivers and the
wiring may import the surfaces' packages. A vocabulary one module owns is generated into that module, as
the API token scopes are into `apitokens`.
The check is strict: a new Go package under `internal/kernel/` is covered by the `kernel`
component, one under `internal/infra/` by `infra`, one under `internal/usecase/` by `usecase`,
one under `internal/domain/<context>/` by `domain-<context>` (see [Domain contexts](#domain-contexts)). There
is no catch-all for the rest of `internal/`: a new package elsewhere there fails the check until
it is put in a tier, a context or a component of its own (the drivers, the wiring, `tools` for
the packages of the repository's commands under `tools/`, `testsupport` for what the tests share
below the harness). `cmd/sphericon` is `program`, the one command of the application: a main that runs the command line with no Edition (ADR 0393); the
repository's own commands live under `tools/<name>` (`commands`: the generators, the CI checks, the
development database and the seeding), beside `tools/analyzers`, a Go module of its own. A new
top-level tree must be assigned a component or listed as `unowned` in `easement.yml`. Generated Go (`*_gen.go`) is `target_only`: a handler may import
its ogen package, whose own imports are not checked. The same file also holds the raw
`*ent.Client` list (the `allow` and `allow_in` of `ent.Client` in the top-level `forbid_symbol`,
see [Workspace scoping](workspace-scoping.md)) and the bans every file shares (the top-level
`forbid_external` of `samber/do` and `dayjs`, and the global i18next instance). Its `examples` pin the
boundaries above as decisions on dependencies no code writes yet (a surface importing another, a
driver or a domain module importing an unchecked operation, a route file
importing a page): a change to the rules that lets one through fails `check:arch` as `example`,
though no import breaks. Before writing an import across components, `easement propose <from>
<to>` gives the decision `check:arch` will make of it.

## Domain contexts

**Domain contexts (ADR 0102).** A domain module lives in `internal/domain/<context>/<module>`, and
the contexts are ordered from the bottom: identity → contacts → content → sending → orchestration →
insights → instance. A module imports the kernel, the infrastructure, ent, the modules of its own
context and those of the contexts below, never one above and never a use case; an operation that
needs a module above is a use case. easement holds a context as the glob of its directory,
`domain-<context>`, and a part a rule binds alone as a component of its own,
`domain-<context>-<part>` (the bottom of identity, the unchecked operations, the Removal check and
its readers). Its raw-client holders are named package by package in the `allow_in` of
`ent.Client` in the top-level `forbid_symbol`, with the other holders of the list. `layers` in
`easement.yml` states the order once, from the drivers through the use cases and the contexts
down to the infrastructure and the kernel (ADR 0111): a component imports those below it and
none above, so an import against the order fails `check:arch` with the
context's reason. A domain rule that decides from its inputs alone is a stateless package (ADR 0312, review rule 23), and its place is what
makes it one: `internal/domain/<context>/stateless/<rule>`, named for the rule with no suffix
(`identity/stateless/signinjoin`, `identity/stateless/consentanswers`, `identity/stateless/signupline`). easement holds every such package as the component `domain-stateless`,
below all the contexts in `layers`: it imports the vocabulary, the kernel, the libraries and other stateless
packages, and `check:arch` fails its import of `context`, the generated `ent`, `internal/infra`, the bus,
`gen` or river. A new rule package put in that directory is fenced with no change to `easement.yml`;
the clock is the `time.Now` rule of `.golangci.yml`. Every module of the core is in its context. Identity, the bottom context: the Workspaces and the
Memberships (`workspaces` and `memberships`, `domain-identity-base`, which imports no other domain module: every module may read a
Workspace, ask a Permission or tell the Owners something). Above them `organizations` owns the Organizations and their
roles (ADR 0411): the creation of a Workspace in one (`CreateWorkspaceIn`, where every surface's rules of creating
live: which Organization, and on `saas` none beside a suspended Workspace), an Organization Owner taking ownership of
one, and the step that places the Workspaces with none, run before the server serves and by a periodic job. The Organization of a Workspace is written only through `workspaces`, and an Organization is not
Workspace-owned. An operation of an Organization has `organizationId` in its path and declares the role it needs
(`@requiresOrganizationRole`); `Access` admits it by `organizations.Admit`, and the handler hands the `Caller` on. A
change of the Organization is recorded with `organizationaudit.Record` on its own transaction, by a typed `Entry` that
package constructs (ADR 0411). The log is read as a Workspace's Audit log is: the contract, the handlers and the page
are the core's, the reads an Edition's behind `auditlog.Reader`, and only an Organization Owner reaches them. `workspaces` owns the Workspace's own columns
and its creation defaults: the revenue settings, the engagement tracking default, the consent statement, the
verified address rule, the confirmation email and the arming settings. It owns no rule of another context: the Frequency caps are
`frequencycap`'s and the Sending windows `sendingwindow`'s (their rows, checks and defaults, `Default`: a new Workspace
writes none, so identity imports nothing of sending), the Control group's periods and their rule are `eligibility`'s
(`ControlGroups`), and the two settings that edit a Workspace's revision through `workspaces.Module.EditSettingsIn` are
`sendingrules` (the caps and windows as one setting, a domain module of sending with no table) and `eligibility.ControlGroups`.
The other raw-client holders of identity are `apitokens`, `consentrecords`,
`idempotencykeys` (the external API's Idempotency-Keys, ADR 0222),
`invitations`, `joindomains`, `noticedelivery` (Notice delivery, which has no table: the Notices
a domain event calls for, worded from what the event carries), `oauthclients`, `passkeys`, `secondfactors`, `botcheck` (the bot check of the requests anyone can trigger, ADR 0237, which has no table: the Guard asks a Verifier, one Turnstile adapter), `organizationaudit` (the Organization audit log, ADR 0411), `organizationpeople` (the people of an Organization over all its
Workspaces), `organizationtokens` (the Organization tokens, ADR 0412), `sessions` (the frontend session's policy: how a session began, which are strong, how one falls back when a proof is gone, the epoch a token must carry; the site driver only signs it into the cookie), `signup` (the Sign-up,
which has no table: every step that makes a User Verified, and the naming of a first Organization with its first Workspace), `signupitems`,
`signupsurveyresponses`, `signupswitch` (the sign-up switch, ADR 0237, which `instancestates` changes and audits and the Sign-up and `users` read in the transaction that creates a User), `staffmembers`, `suspension`, `users`, `usertombstones`, `workspacefeed` and `organizationfeed` (the Organizations' Service feed),
and `login`, `userlogin`, `admission`, `signinprovider`, `accountlink` and `downloadlinks` (the one-time
link to a file the app writes as it is read, ADR 0138) (all `domain-identity`).
An identity module imports no module of another context: not `providerlimit`, not `contacts`.
Contacts, above it, is one component (`domain-contacts`, the glob of
`internal/domain/contacts`): `contacts`, `segments`, `tags`, `topics` (the subjects a person can leave as a whole, ADR 0276), `condition` (the shared grammar and compiler of Segments, Rules and Branches, ADR 0153 and 0180; its Enrollment inputs, `automationstep.ID`-keyed truth values such as `SentMessage`, are computed by the caller, `automations`; its `EventMatching` is the query of an Event matcher, to which a caller adds the occurrences it counts, such as `reactions.LiveOccurrence`), `confirmations`,
`contactconsent` (a Contact's consent on every Channel, ADR 0141 and 0213, which has no table: the one read the Contact's page, the API and MCP answer), `engagementtracking` (the one place Engagement tracking consent is written, ADR 0120), `identitytokens` (the Workspace's Identity secret and the check of an Identity token, ADR 0171),
`unsubscribes`, `channelstop`, `suppressions`, `eligibility`, `bindings`, `visitors`, `orders` (which owns the Order's credit: a Broadcast's and an Automation's ids are opaque keys of columns it stores, and whether a message is tracked, and which click was the Contact's last (`vocabulary/lastclick`), is `outboundmessages`', ADR 0194) and
`eventsources` (a Workspace's Event sources and their Keys, ADR 0236; `Resolve` takes the raw client to name the Workspace of a presented Key), `eventsourceintake` (the intake of an Event source's request: its one operation `Receive` normalizes the body through the provider's adapter and applies the messages, so the driver `internal/api/sources` only reads and writes HTTP, ADR 0236), `eventrecording` (the Event recording, which has no table: the bus stores the Events), `contactsexport`
(the CSV export of a Segment's Contacts, which has no table, ADR 0138), `contactimports` (the CSV
import of Contacts, its file and its report, ADR 0138) and `bulkerasure` (the Bulk erasure, ADR 0283: the job
that erases the Contacts of a Segment or of a selection; the use case `contacterasure`, above it, works its
batches, each Contact by its own Erasure), with the Contact
row lock (`contactlock`) and the order of Consent observations (`consentstamps`, ADR 0154), which
`unsubscribes` and `confirmations` ask before they change a consent state; the Email case of every stored address is the kernel's
(`internal/vocabulary/emailaddress`, `Address`), which each owner of an address holds. Its raw-client holders are `bindings` (the Instance-wide Start token prune), `contactimports` (the expiry), `eventsources`, `contacts` (`users.go`) and `bulkerasure` (the recovery sweep). A contacts module imports no module of a
context above: not `broadcasts`, `automations` or `rules`, not `integrations` or
`emailtemplates`, and no use case.
Content, above contacts, is one component too (`domain-content`, the glob of
`internal/domain/content`): `emailtemplates`, `brandkits` and `images` (a Workspace's image library,
ADR 0078: the Image rows and the files in the storage the operator configures, read by key for the
image route). `emailtemplates` reads the brand its lint compares a message to from `brandkits`,
so the Brand kit's save, whose first save writes the starter Templates, is the use case
`brandkitsaving` (ADR 0195). The Template edit an Agent connection without `mcp:send` is refused once a Transactional send used the Template (ADR 0132), and that otherwise waits over MCP for a person's Approval (ADR 0365, `internal/kernel/approval`), is the use case `templateediting`, over the `templateuse` latch of sending. An upload's address is built on an origin the use case `imageupload`
chooses, since the Workspace's own picture hosts belong to sending, above content. Sending, above content, is `outboundmessages` (`Module` sends; `Messages` is the record of the messages after a send made them: finding them, what the Provider and the recipient reported of them, and the clicks that earn a credit), `holds`, `providerlimit`, `templateholds` (the sources held for their WhatsApp templates, ADR 0079), `frequencycap`, `sendingwindow` (the Sending windows, their rows, checks and defaults), `sendingrules`,
`connections` (a Workspace's authorizations for Provider accounts, with the import and the reconciliation of its streams of customers, orders and Events), `providercatalog` (what the installed adapters' manifests say a Workspace can set up), `handedover` (which Outbound messages were handed to a provider, the one list every cap and report counts, ADR 0245), `confirmationrequests` (the double opt-in confirmation email, ADR 0013), `preferencerequests` (fresh Preference page links, ADR 0121),
`integrations`, `providerhook` (sets, releases and reads a callback address at a Provider for `integrations`, and settles a change whose answer was lost; it has no table), `sendingdomains`, `trackingdomains`, `trackinghostchanges`, `messagetoken`,
`linkclick`, `reputation`, `capturedmessages`, `privaterelayranges` (the spec's list), `templateuse` (the Templates a Transactional send used, ADR 0132), `adspend` (what the advertising campaigns spent, a row for an origin, an ad account, a campaign and a day, with the entries by hand and the CSV file, read by the CSV reader of `contactimports` and undone whole by its load; ADR 0427), `adspendreadings` (above `adspend` and `connections`: when a Connection reads the ad spend of its account, how far it came and what is wrong with it, ADR 0427), `mailboxproviders` (the
Mailbox providers of the recipient domains, ADR 0185) and `knownhosts` (the Known hosts, ADR 0132), with six packages
placed by the same rule: `inbound`, the seam of the Inbound adapters that read an Integration's callbacks
(an adapter's settings, the request, and the `handler` that passes a callback to its Provider's
adapter and reads the facts back, with the `emailcallback` and `smscallback` readers; ADR 0254, ADR 0319), `businesseventdeliveries` (the verified deliveries of Business events a Connection keeps, below `connections`, which queues and counts them, ADR 0324), `connectionsubscribers` (whom a service said is subscribed through a Connection, the click of theirs it recorded, and the word an Owner or Admin gives for their addresses, below `connections` and `syncedrecords`, ADR 0428), `syncedrecords` (below `connections` and without a table: it applies the customers, orders and Events a page of an Import stream brought, through `contacts`, `channelstop` and `eventrecording`), `businesseventintake` (above `businesseventdeliveries` and `connections` and without a table: it verifies a delivery, keeps it and records its operations) and `callbackinterpretation` (the Callback
interpretation, which has no table: what the facts an adapter parsed mean, ADR 0112). The DKIM and DMARC primitives of a Sending
domain are `sendingdomains`' own. Its raw-client holders are `businesseventdeliveries`, `businesseventintake`, `callbackinterpretation`, `capturedmessages`, `connections` (its settings review, secrets, stream and quota sweeps, the pruning of its Sync runs and withdrawal), `frequencycap`, `holds`,
`integrations`, `mailboxproviders`, `outboundmessages/engagement`, `privaterelayranges`, `providerlimit`, `reputation`, `sendingdomains`, `trackingdomains` and `trackinghostchanges`,
and the context is `domain-sending`. A content module imports no Integration,
Outbound send or other sending module, and neither context imports `broadcasts`,
`automations`, `rules`, `webhookendpoints` or a use case.
Orchestration, above sending, is `broadcasts`, `automations`, `rules` and
`webhookendpoints` (the spec's list), with `onsiteforms` (the draft and publication lifecycle of On-site forms), `series` (the Broadcast series, ADR 0135: above `broadcasts`, which makes, arms and sends each issue) and `notifies` (the Notify, ADR 0125: the one place that mails chosen Members a Notice about a Contact, for a Rule's Action), and with eight packages placed by the same rule: `reactions`, the one
definition of the Events orchestration reacts to, a leaf below `automations` and `rules`, whose
event consumers' filters read it (`rules.Fires` adds the Rules' own limits), `versioneddefinition`, the
lifecycle every Versioned definition shares, which approves each Publish through the Known hosts
of sending (ADR 0207), `liveuse`, the one shape of a
refused removal (ADR 0049), a leaf below `broadcasts` and `automations`, which return it,
`messagesenders`, which reads the Automations a Rule's Actions name, a leaf `rules` builds,
`conditioncheck`, the check of a Condition and of an Event matcher a person saves (ADR 0133, ADR
0153): the condition module's own check, and then that the Broadcasts, Automations and On-site forms
the tests name are the Workspace's; `rules`, `automations`, `workspaceresults` and the use cases that
save and preview a Segment call it and answer the refusal in their own words, `workspaceresults`, the Workspace's Results list and the credits of its
Results (ADR 0404), and
`reachbackunchecked`, a refusal's reach-back (ADR 0120 and 0113: the unchecked operation that withdraws a Destination's tracking from its earlier messages across five owners, imported only by use cases, so it sits in `domain-orchestration-unchecked`), and
`removalcheck`, the Removal check at the top of the context, which reads the Segments below it and
the Broadcasts, Broadcast series, Automations and Rules beside it through their `<module>use` readers and is a
component of its own (`domain-orchestration-removalcheck`, imported only by the use cases and the
wiring). The ent aggregate functions and filtered counts of the reports
hold no domain rule (a filtered count takes its rule as a caller's predicate), so they are
infrastructure (`internal/infra/aggregates`). Its raw-client holders are `automations`, `rules`, `series` and `webhookendpoints` (`notifies` and `onsiteforms` take a scope), and the
rest of the context but the Removal check and its readers is `domain-orchestration`. Insights, above orchestration, is
one component (`domain-insights`): the read packages `setupchecklist` and `auditlog` (the spec's list), with `dataexport`, the Data export of one
Contact, which reads Outbound messages and Broadcast recipients and so sits above orchestration, and
`attentionobservation`, which owns the items the Needs attention webhooks diff (`AttentionItem`, `AttentionBaseline`;
ADR 0187) and publishes each opening and resolution. The `needsattentionreport` use case records an observation
through it and asks `webhookendpoints` who subscribes; `webhookendpoints` knows no observation. The
`webhookendpointediting` use case drops it, while nobody subscribes, in the transaction of a create or an
update (a `Guard` that `webhookendpoints` runs under the Workspace lock before the write and requires of
every caller), so a gap between two observations starts the next subscription from a silent baseline.
Instance, the top context (`domain-instance`), is `instancestates` and `instanceauditentries`,
which hold the raw client, `upgrade`, `upgradenote`, `orderofmagnitude` (the one place the Telemetry report drops an exact number: a count goes out as the band it falls in, ADR 0032) and `activityfacts` (which events tell the
Instance activity a fact, a pure mapping the consumer's filter and its use case both ask); its stateless rules
are `stateless/releasecheck` and `stateless/reportschedule` (when the Telemetry report is due). The Release check and the
Telemetry report are `instancestates`' own operations (ADR 0112). An
orchestration module imports no insights or instance package, and an insights package no
instance module.
The Analytics store (ADR 0347) is an Edition's: it fills the Condition compiler's Event set port. The core
keeps the log of removals it reads (`internal/domain/insights/analyticsstore`). A Warehouse feed (ADR 0417)
reads the same log and the same write stamp (`ent/schema.WrittenXIDMixin`). It is `internal/domain/insights/warehousefeeds`:
what a Member turned on, how far each table was loaded, and the job that makes one call at a time
(`Module.Load`). A Member's change (`operations.go`) and the recording of a call's answer both hold the Workspace
lock, so an answer moves only the position of a feed that still runs or was paused meanwhile. A table of the feed
is a constant of `warehousefeedstate.Table`, a method of the goverter converter `warehouserows` and a case of
`definitionOf`, which follows it by the write stamp or, a small table of names, sends it whole in each run; its
columns are the contract's (`warehouse.Tables` of the integrations module). A feed turned on before gains the table in the
sweep (`Module.takeUp`), which also has a table loaded anew when `definition.columnsGained` is raised with the contract's
columns. What changed beside a Contact, as its Sources, stamps it for the feed alone (`contacts.FeedStamp`). What a failed load leads to is the
rule `insights/stateless/feedretry`; the loads are Sync runs, which `connections` keeps (`Module.RecordFeedCall`), and a new authorization of the Connection gives a stopped
table another try (`connections.AuthorizedArgs`, the use case `connectionresuming`, `Module.GoOn`). When a table can no longer go on from its positions is
the rule `insights/stateless/feedstartover`: it is then loaded anew beside the present one and swapped in (`startover.go`), as
it is when a Member asks for it (`Module.StartOver`). It holds no raw client: `analyticsstore.Removals` reads the log, which belongs to no Workspace.
The views of the System events that the table of Events carries are described in the same module (`viewsOf`),
from the contract's catalogue (`systemevent.Actions`, `systemevent.PropertiesOf`), and so is the view that names the
campaigns of the ad spend, whose rule is `adcampaign`'s.
Besides the tiers, `internal/` holds the drivers, the wiring (with `internal/healthcheck`, the
image's HEALTHCHECK command), the packages of the repository's own commands (component `tools`:
`contractcopy`, `upgradecheck`, `scopegen`, `goverterenum`, `entgen` (the rules of
ent generation, which `ent/entc.go` runs) and `fixtures/fixturegen`, which nothing of the
application imports) and what the tests share below
the harness (component `testsupport`: `fixtures`, `dnstest` and `telemetryschema`, which only the
harness and `tools/seed` import).
To move a module into its context: `git mv` its directory, rewrite the import paths
(`github.com/getsphericon/sphericon/internal/<module>` to
`.../internal/domain/<context>/<module>`) and the module-relative paths that name it (the
`forbid_symbol` names in `easement.yml`, the ownership map of `entityaccess`, `.golangci.yml`,
the ast-grep rules, scopegen's outputs, the docs), put it in the context's component (and in the
`allow_in` of `ent.Client` if it holds the raw client), regenerate (`mise run generate:scopes`, goverter, `generate:mocks`).

**A port of the core has an outside party, the Edition or several implementations behind it (ADR
0195, analyzer `coreport`).** A module that needs another module of the core imports it, so its
dependencies show in its imports, where easement checks their direction; it never declares an
interface for another module of the core to fill (ADR 0112), and never one that turns a dependency
around (ADR 0102). A type of the domain or the use case tier, of the core or an Edition, is converted to an
interface of those tiers only when both are declared in one package (variants of one module, or an
outside party's adapter beside the port it fills), when the interface is in the core and the type
in an Edition (the edition boundary, ADR 0014), or when the interface is one several
modules implement, named with its reason in the analyzer's list (`shared` in
`tools/analyzers/coreport`). A sealed interface (one with an unexported
method) is a sum type, not a port. A port filled from the infrastructure, a driver, the wiring or
the harness has two real sides and stays: an outside party's adapter that fills the ports of
several modules lives in the infrastructure (`releasehost`). The fix of a port in front of a module
of the core is one of ADR 0102's moves: move the code into the module that needs it, move a shared
piece below both, or compose the two above in a use case.

**A domain package's API names no entity of a higher context (ADR 0194, analyzer `contextapi`).**
The order of the contexts holds for types as well as for imports: an exported function, method,
field, interface method, variable or type of a package of a context that names an `ent` entity
(as a parameter, a result, a field or an embedded type) whose table a higher context owns fails the
lint. The analyzer reads the tiers from `tools/analyzers/tier`, the owner of each entity from the
ownership map of `entityaccess` and the order of the contexts from `layers` in `easement.yml`, and
keeps no list of its own. A lower module takes the neutral values it needs, and the higher context
maps its row to them.

## Table ownership

**Only the owner writes a table (ADR 0102, analyzer `entityaccess`).** Each ent entity names the
package that owns its table in the ownership map (`owners` in `tools/analyzers/entityaccess`, which a
test holds to `ent/schema` and to the directories of the repository), and a write to it from any
other package fails the lint. The owner is the domain module of the entity (a module that owns
several is named after the one the others belong to: `contacts` owns the Contact, its Custom fields
and its join rows with Tags, so a Contact's Tags are applied there, `contacts.Module.ApplyTagIn`, over the
`tags` catalogue's `EnsureIn`); the infrastructure owns the tables of no domain (the bus the Events and external-fact receipts,
`internal/infra/events`, which stores, prunes, stitches (`StitchVisitor`) and erases them and lists
the Event log (`ListLog`, `DistinctActions`); `internal/infra/trackingattempts` the Tracking attempts,
which it records with their credentials redacted, stitches, lists and prunes; the Login
throttle its attempts; `internal/infra/db` the schema state the migrations keep); a hook package owns
the log it keeps (`usertombstones` the User tombstones, `organizationfeed` the Organizations' places in their
Service feed, `trackinghostchanges` the Tracking host changes); an
Edition owns the Audit entries, the Usage rows and the Service credentials. The one other writer of a
Workspace-owned table is the Workspace erase (`internal/usecase/workspacedeletion`, ADR 0110): it
deletes the rows of a Workspace past its deletion window itself, through the scoped client, since no
rule of an owner governs them any more; it only deletes, and only through the scoped wrappers. The
files of its Images, in the storage, are the image library's to delete (`images.Module.DeleteFiles`),
which the erase asks for before it deletes their rows. A caller changes a table through the owner's functions. Examples include the Workspace's
standing (`workspaces.Module.SuspendIn`, `SetSendCapIn`, the abuse notice markers, the feed position of `workspaces.Feed`)
for `suspension`, an Edition's abuse detector and `workspacefeed`; the User's survey marker and feed position
(`users.Module.ClearSurveyDueIn`, `users.Feed.SetPosition`) for `signupsurveyresponses` and `usertombstones`; a Membership an
Invitation or a Join domain admits (`memberships.Module.AddInvitedIn`, `AddByDomainIn`, `SetRoleIn`) for
`users`; a provider's refusal of an Integration (`integrations.Standing.RecordRefused`) for
`outboundmessages`. A write through a generic helper counts where
the helper is instantiated with an ent write builder. The owner also declares each unique
constraint of its tables beside those writes (ADR 0106): `var constraints = db.Declare(...)`, each
constraint by exact name a `db.Refusal` with the module's sentinel or a `db.Fault` with its reason,
and a write that may be refused runs through `constraints.Write`, under a savepoint of whatever
transaction it is in. A use case that answers a refusal differently matches the owner's sentinel
with `errors.Is`; it never reads the violation itself. The
owner's tests assert each refusal with `ErrorIs`. A refusal
that never leaves its owner, which records it as the row's state (`trackingdomains`' host held by
another Workspace), is unexported and caught there with `errors.Is` instead.

**Reads follow the order of the contexts (ADR 0194).** A domain package reads and joins tables of
its own context, lower contexts and infrastructure. The same order applies within the Edition.
Infrastructure reads its own tables. Every tier may read the Workspace row, including its lifecycle
moments and lock. A use case composes reads across domain contexts. An HTTP handler calls a module
or use case for its reads.
Workspace erase may name either edition's Workspace-owned tables to delete their rows.

**A read within a context can close a cycle no import shows.** ADR 0194 leaves reads within a
context free, so a module can read the table of a module that imports it. `mise run coupling --
-context <context>` lists these hidden cycles with the lines that read, and the modules that
change in the same commits. It is a report, not a check: a cycle it lists can be right as it is.

## Shapes under the call contract

A domain operation keeps the call contract (ADR 0167, analyzer `callshape`). What follows says
where its dependencies come from and the shapes that recur under it; the Tags path is their example.

- **Constructor or argument.** A constructor `New…` takes what lives as long as its type: the bus
  (`*events.Bus`), the clock, the modules it reads through, the adapter of a seam. An operation takes
  the context, the scope and values. A client that exists for one transaction or one job is no
  argument either: the type takes the long-lived client it comes from in its constructor, and what
  belongs to the call reaches that client through the call. What an adapter knew of one job (its
  Workspace) reaches a delivery through the arguments and the context of its method.
- **State of one call** (ADR 0338). A long operation can give its steps an unexported receiver
  holding the module and the facts they share. Outbound `Send` builds one after the gate with
  the request, Workspace, Channel, gate result, Destination and any existing claim. Steps pass
  the context and scope as arguments, including the transaction's own scope when one is open.
  Each step passes its result, such as a claim or rendered message, to the next step. The receiver
  holds no clock reading. Each step reads the clock when it needs it, keeping lease fences,
  hand-over and observations at the point of the write.
- **Use case roles.** A use case package may have several exported role types (ADR 0338). Each
  role has its own `New<Role>`, which takes the dependencies its methods use and returns the
  role as a pointer by itself. A package can still use `New` returning `*UseCase`.
  Every exported method of a role follows the use case call contract (ADR 0104).
- **Who builds it.** The wiring (`internal/app/container.go`), except a package easement fences to
  its importers (`<module>unchecked`, `<module>use`, ADR 0110): each importer builds its own in its
  constructor from what the wiring gave it, so the fence stays as it is. `tagdeletion.New` takes the
  `*tags.Module` and builds `tagsunchecked.New(catalogue)`; `removalcheck.New` builds
  `segmentsuse.New()`; `trackingwithdrawal.New` and `contacterasure.New` each build
  `reachbackunchecked.New(registry, owners, now)`, which builds
  `outboundmessagesunchecked.New(outbound, now)` and `eventsunchecked.New(registry)`. A type with no dependencies, no field at all, is built where it is used
  (`eligibility.New()`, `contactlock.New()`, `users.NewFeed()`, `outboundmessages.NewMessages()`): two of them have nothing to
  disagree on.
- **A `<module>unchecked` subpackage** exports one type, `Module`, built by `New`, and each of its
  unchecked operations is a method of it (`tagsunchecked.Module`).
- **A plan, then its apply** (ADR 0145). Opening is a method `<Plan>In` of that `Module`
  (`DeletionIn(ctx, l, id)`): it reads the row in the scope it is given and refuses what the row's
  own rules refuse. It returns the plan (`*Deletion`), a value whose unexported fields hold what was
  read and whose methods take no context (`Name`, `Done`): what the use case's check reads. Having
  no operation, the plan needs no constructor. Applying is a method `Apply<Plan>` of the same
  `Module`, which takes the scope of the transaction the plan was opened in and the plan
  (`ApplyDeletion(ctx, l, d)`). What applying needs besides comes from `New`: the clock for a time it
  writes, and the bus to publish an event or queue a job in the transaction its scope is bound to.
  `Bus.PublishIn(ctx, s, ev)` and `Bus.EnqueueIn(ctx, s, args, opts)` (beside it `EnqueueNewIn`,
  `EnqueueNowIn`, `EnqueueManyIn` and the question `UnfinishedIn`) do that in
  the bus transaction that scope (or a tx-bound `*ent.Client`, a `*scoped.WorkspaceLocked` or a `*scoped.DestinationLocked`) runs
  in, which the bus binds to the application's transaction (`db.Tx.Bind`), and refuse one outside
  a bus transaction, a plain `client.Tx` included (`events.ErrNotInBusTx`): they never open a
  transaction. A
  transaction's callback therefore gets the scope or the client and nothing else (the openers:
  [events and jobs](events-and-jobs.md#transactions-of-the-bus)), and an operation that records an explicit
  Audit entry calls `Bus.RecordAuditIn(ctx, s, entry)`.
- **A `<module>use` reader** exports one type, `Module`, built by `New`, whose methods are the
  questions another module asks of the owner's rows (`segmentsuse.Module.UsingTag` and
  `UnfitForCustomFieldType`). The module that asks holds it as a field its own constructor builds.
