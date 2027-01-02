# Use cases

[Architecture](../architecture.md) → Use cases

## Operation placement and call contract

`workspaces` owns the Workspace's columns and its creation defaults, and identity writes no row of another context. A setting of the Workspace that another context's rows stand for is edited by the module that owns the rule, which moves the Workspace's revision through `workspaces.Module.EditSettingsIn`: the sending rules (`sendingrules`, over `frequencycap` and `sendingwindow`) and the Control group (`eligibility.ControlGroups`).

**Use cases (ADR 0102, ADR 0112, component `usecase`).** An operation belongs to the domain module
that owns its subject, which may compose the modules of its own context and of the contexts below.
It is a use case only when that owner would have to call a module above it (a base module knows no
module that uses it) or when no single module can own it (it composes modules of several contexts
none of which owns it, or an Edition's License with a core module's rows):
`internal/usecase/<subject><action>` in glossary words (`tagdeletion`). An operation whose
modules its owner may import is the owner's, with its tests: the Contact intake of an import is
`contacts.Module.UpsertBatch`, which records a row's SMS Confirmation through `confirmations` in
the row's transaction; the Transactional send is `outboundmessages.Module.SendTransactional`,
which reads the Template it references, resolves the Contact through `contacts` and sends through
the module's own `Send`; and the Release check and the Telemetry report of the whole Instance are
`instancestates.Releases`'s (`CheckRelease`, `ReleaseFor`) and `instancestates.Telemetry`'s
(`TelemetryReport`, `SendTelemetryReport`). The wiring passes the release source to `NewReleases`
and the receiver's client to `NewTelemetry`. The Step execution of an
Enrollment is `automations.StepExecution` (`NewStepExecution`, beside the Automation's lifecycle as
the Broadcast's delivery is `broadcasts.Delivery`), which applies a tag step's Tag through
`contacts` and sends a send step through the Outbound send. An operation whose subject
no domain module owns, and which needs only one context, is a domain module of that context
without a table: the Event recording (`internal/domain/contacts/eventrecording`) resolves each
Event's Contact through `contacts`, checks an order Event through `orders` and publishes the
batch on the bus, which owns the Events and the Event log's reads; the Callback interpretation
(`internal/domain/sending/callbackinterpretation`) opens the Ingest hook request's transactions,
stamps Outbound messages and changes Bindings through their modules, and publishes the rest as
System events; Notice delivery (`internal/domain/identity/noticedelivery`, which holds the raw
client, since an account's event belongs to no Workspace) answers the Notices a domain event calls
for through identity's modules alone, wording what happened in another context from the facts its
event carries; the Sign-up (`internal/domain/identity/signup`, which holds the raw client, since
neither the User nor its first Workspace belongs to a Workspace when a step starts) creates the User's first
Workspace through `memberships.Module.CreateWorkspaceIn` when they name their Organization and when an Owner is made
from a shell, and makes a User Verified on its own transaction: the verification and reset
links, a Sign-up and an Owner made where verification is off, the provider sign-in and the
completion of a pending sign-up, calling the `users` functions for the User's part
(`MarkVerifiedIn`, `CreateVerifiedIn`, `CreateProviderUserIn`, `TakeOverIn`,
`Module.CompletePendingSignupIn`, `ApplyDomainJoinIn`; the completion of a pending sign-up also
resolves its signed reference through `users.Links`, checks the answers and records `user.login`), the sign-in through a Sign-in provider
being its `SignInWithProvider` whole (ADR 0111: the provider's answer, the Invitation, the Sign-up
items, the decision, the link of a link flow, the Second factor and `user.login`; it returns what
happened, signed in, a Second factor due, a Pending sign-up or an identity linked, and the callback
turns that into a cookie or a redirect).
A use case package can expose [several role types](modules.md#shapes-under-the-call-contract),
each with its own constructor. The wiring in `internal/app/container.go` builds each type from
what it needs (the bus, the Instance clock) and hands it to drivers through their `Deps`
(the job runner's included: the Workspace erase job calls `workspacedeletion`). A use case takes the
`*scoped.Scoped` its driver built, opens the transaction the domain modules it calls join (taking the
Workspace lock where ADR 0099 requires it, so a removal that runs the Removal check opens it with
`WithinWorkspaceLockTx`, as `tagdeletion` and `customfieldretyping` do; `contacterasure` opens `WithinScopedTx`, takes no Workspace lock and locks the unsettled Business event deliveries that name the subject (`businesseventdeliveriesunchecked.Module.Hold`, ADR 0337), then the Contact through `contactlock` (it changes the rows and leaves the job queue alone: a job queued or running when it commits runs, and its worker loads the Contact first and sends nothing about one that is gone, ADR 0021); `unsubscriberecording` opens one `WithinScopedTx` for the opt-out, any Telegram link exit and anonymous attribution work), reads them, and changes their rows only through their functions
(Erasure calls an erase function of each owner, from its `<module>unchecked` subpackage: `eventsunchecked.Module.EraseSubject`, `trackingattemptsunchecked.Module.EraseSubject`, `visitorsunchecked.Module.EraseSubject`, `outboundmessagesunchecked.Module.AnonymizeContact`, `confirmationsunchecked.Module.EraseNumber`, `unsubscribesunchecked.Module.EraseSMS` and the rest, then `contactsunchecked.Module.DeleteIn`, whose foreign keys delete or detach the Contact's other rows; an unsubscribe records the opt-out with its contacts effects through `channelstop`, `StopEmail` or `StopEmailByHand` then `PublishEmailStop` on email and `StopTelegramByLink` then `PublishTelegramStop` on Telegram, calls `automations.Module.Exit` for an Automation-scoped Telegram link and publishes anonymous attribution for the Broadcast consumer; the grammar of its sending source is `eligibility.CheckSource`, and whether the Automation it names exists is asked of `automations`).
Work that starts before any scope exists, such as a job given only a row's id, has its driver read
the row's Workspace and build the scope the use case takes (a sealed unsubscribe link's comes from
`workspaces.Module.LinkScope`). easement
isolates the use cases (`isolated`: none imports another; a piece two of them need moves down into
the domain module that owns it, or into an unchecked package when it composes unchecked operations,
below), lets only the drivers and the wiring import one (`allow_importers`)
and forbids it the raw client. The exception is a use case whose rows belong to no Workspace
when it starts, so there is no `*scoped.Scoped` to take. Such a use case holds the
raw client, opens the raw transaction its modules' `...In(ctx, tx, ...)` functions join and is
in the closed list of [Workspace scoping](workspace-scoping.md); easement names it in the `allow_in`
of `ent.Client` (`internal/usecase/workspacedeletion/*.go`), and it stays an isolated `usecase`
like the others.
Such use cases are the deletion cycle of a Workspace
(`internal/usecase/workspacedeletion`), which erases the Workspaces past their window, which have no scope yet, one
table at a time, each batch of listed ids deleted by itself through `*scoped.Scoped`, an Edition's tables included (ADR 0110: the one writer of a Workspace-owned table besides its owner,
[Table ownership](modules.md#table-ownership)), and moves the
Workspace row on through
`TombstoneIn` (the table of the cycle's moves is `workspaces.DeletionCycle`), with every
job of the Workspace left in the queue by the bus (`events.Bus.WithinWorkspacePurgeTx`, [Async jobs](events-and-jobs.md#async-jobs)) in the tombstone's transaction; the
resuming of a Connection's uses (`internal/usecase/connectionresuming`), which gives a failing Warehouse feed and a failing reading of ad spend another try once the Connection was authorized again; the
deliverability warning (`internal/usecase/deliverabilitywarning`), which once an hour judges each Workspace's Sending domains against the warning's limits over 7 days (`reputation.Module.Warnings`) and publishes one warning to the Owners per episode, the episode's marker written in the same bus transaction; the
Workspace view (`internal/usecase/workspaceview`), the operations of the Workspace screens, each answering with the Workspace summary as the caller sees it (ADR 0111): it creates a Workspace for a Verified User
through `memberships.Module.CreateWorkspaceIn`, which writes it with its Owner Membership, the Send cap it
starts with (which the use case reads in the same transaction, `suspension.DefaultSendCap.StartingIn`,
ADR 0067, ADR 0146) and its `workspace.create` Audit entry, discards one through `workspacesunchecked.Module.DeletionIn` and
`ApplyDeletion`, first clearing the Instance activity destination when it is this Workspace, under the
Workspace row lock, and recording that in the Instance audit log with no Staff member (ADR 0231), and answering with whether its Owner is the only one, moves a deleted one back through
`workspacesunchecked.Module.RestoreIn`, which records its `workspace.restore` Audit entry, and renames one or changes its postal address through
`workspacesunchecked.Module.EditIn`, which it applies (`ApplyEdit`) after the Removal check under the Workspace lock when
the edit takes away an address that marketing email still to send needs (ADR 0156), and turns the verified address rule on through
`workspacesunchecked.Module.SetVerifiedAddressRule` once `onsiteforms.Module.CheckVerifiedAddressRule` finds, under the Workspace lock,
no live form that needs a confirmation email the Workspace has not set up (ADR 0428); and User deletion
(`internal/usecase/userdeletion`), which proves who asks (the password through `login`'s `Prove`,
or the Login throttle and the deletion link, then the Second factor code through
`secondfactors.Module.DeletionCode` in its transaction, a wrong one counted on the Login throttle),
opens the deletion on the locked User row (`usersunchecked.Module.DeletionIn`, which refuses a proof made
before a password was set or removed), takes the Organization Owners' lock of each Organization the User
owns (`organizations.Module.SoleOwnedIn`), locks the Owner rows of its Workspaces
(`memberships.Module.SoleOwnershipIn`), refuses the only Owner of a live Workspace and the last Organization
Owner of an Organization, ends the User's Organization Owner roles (`LeaveIn`), leaves each Workspace
(`memberships.Module.LeaveIn`, or `membershipsunchecked.Module.LeaveDoomedWorkspaceIn` for one in its deletion
window), ends the Invitations they had sent, all locked first by their ids
(`invitations.Module.LockSentIn`), and applies the deletion last (`ApplyDeletion`), which deletes the row and publishes `UserDeleted`;
the ends of access to an Organization (`internal/usecase/organizationaccess`), which take an
Organization Owner's role, or revoke an Organization token or an agent connection, and in the same
transaction end what stood only as long as it: the Invitations sent with it and the agent
connections of the lost Owner (ADR 0412),
the OAuth token endpoint's exchange of a grant (`internal/usecase/grantexchange`), which finds whether
a code or a refresh token is of a Workspace's Agent connection or of one to an Organization,
and Organization deletion (`internal/usecase/organizationdeletion`), which under the Organization Owners' lock
claims the Organization's row (`organizations.Module.ClaimIn`, the point a creation or a restore of its
Workspaces holds shared), refuses a live Workspace or a deletion block, ends the deletion window of its
deleted Workspaces (`workspacesunchecked.Module.EndWindowsIn`), removes its pending Invitations and Staff
holds and leaves the tombstone (`organizations.Module.DeleteWith`).
What stays unchecked lives in `<module>unchecked` (ADR 0110). A write is left unchecked only
when its check needs a module its owner may not call: one in a higher context, or several at
once; otherwise the check moves into the owner. It still checks its own input (ADR 0107); what it
leaves to the use case is the rule across modules, and it keeps every rule of its owner's rows
(ADR 0145): where the use case's rule reads the row, the write is an operation opened on the row,
checked, then applied, otherwise a single call. Either is a method of the `Module` of a subpackage
of its owner named `<module>unchecked`
(`internal/domain/contacts/tags/tagsunchecked`, built by the use case in its `New`, see
[Shapes under the call contract](modules.md#shapes-under-the-call-contract)), which may import its owner and which the owner
does not import; the owner exports for it only what writes nothing (a state table such as
`workspaces.DeletionCycle`, a compare-and-swap condition, an Audit
entry, a read under a lock), and the write itself is the subpackage's, which `entityaccess` takes as
its owner's. easement holds the subpackages of each context in a component of its own,
`domain-<context>-unchecked` (`internal/domain/<context>/**/*unchecked`, and `infra-unchecked` for
the bus's), each with `allow_importers: [usecase]`, so only a use case imports one: no
handler, job, MCP tool, command, other domain module nor the owner bypasses the
check. Each sits in `layers` right above its context, so a subpackage reaches its owner and what
its owner's context may, never a context above. An unchecked operation that composes the writes of owners in several contexts, none of which
may call the others, and that more than one use case runs, is one package of the highest context it
touches, named for the operation with no owner of its own: a refusal's reach-back (ADR 0120) is
`internal/domain/orchestration/reachbackunchecked`, which withdraws a batch of a Destination's
messages through `outboundmessagesunchecked` (the withdrawal of tracking, which the withdrawal by
the default runs too), deletes their opens and clicks through the bus's
`eventsunchecked`, the kept copies of those through `automations` and their credits through
`orders` and `workspaceresults`, and which the refusal's use case (`trackingwithdrawal`, a transaction per batch) and an
Erasure that comes first (`contacterasure`, in its one transaction) both run, so their outcome is
one definition's (ADR 0113). Its run alone deletes what was lawfully recorded, so it is fenced like
the others; whether the refusal stands is the use case's to know. One unchecked operation that
calls another is named in that one's component's `allow_importers` (`infra-unchecked` and
`domain-sending-unchecked` name `domain-orchestration-unchecked`): a use case is still the only caller that reaches either, so the
fence holds, and the first does the check the second leaves to its caller (the reach-back deletes
only the Events of the messages it withdrew in the same transaction). User deletion (`internal/usecase/userdeletion`) and the prune of Unverified Users
(`internal/usecase/unverifieduserprune`) erase the User's Contacts (ADR 0231) before they delete
the User, each in one transaction opened with `events.Bus.WithinTx`: they call
`contacterasure.UseCase.EraseOfUsersIn`, which lists the Contacts that refer to the User, in every
Workspace that holds one, and runs an ordinary Contact Erasure on each, of a new identifier kind (the
User's id), and then the User's module deletes the User (`users.Module.StaleUnverifiedIn` and
`DeleteUnverifiedIn` for the prune). The users module knows nothing of Contacts, and no wiring supplies
a port: the two use cases import `contacterasure` directly, the one exception to the isolation of the use
cases, named in `easement.yml` (`usecase-userremoval`). The Events of the User's activity go
with their Contact, as any Contact's Events do, and the foreign key from the Contact to the User
refuses the opposite order.
**Instance activity (ADR 0231, `internal/usecase/instanceactivity`)** is one ordinary consumer of the
domain events (ADR 0101), as the Notices are, and a use case because it composes the Instance setting
(`instancestates`, the top context), the User and their Contact (`users`, `contacts`) and the Event
intake (`eventrecording`), none of which owns it. The modules that own the facts publish them as ordinary
events in the transaction of the change: `identityevents.WorkspaceCreated` (`memberships`),
`events.SendingDomainVerified` (`sendingdomains`), `events.AutomationCreated` and
`events.AutomationPublished` (`automations`), `events.BroadcastCreated` and
`events.BroadcastSendingStarted` (`broadcasts`, from the entry action of the lifecycle table on `sending`),
`events.UserEmailConfirmed` (`signup`, the proof of an address by a link or a Sign-in provider) and
`events.UserSignUpStarted` (`users`, in the transaction that creates the Unverified User of a Sign-up). The consumer's job
(`jobs.InstanceActivityEventArgs`) calls `instanceactivity.UseCase.Record`, which in one transaction holds the
selection of the Activity Workspace (`instancestates.Activity.HoldActivityDestinationIn`) and reads it then, so
a selection takes effect for the facts handled after it and none selected records nothing, holds the User,
writes their ordinary Contact from the User as they stand (`contacts.Module.UpsertUserIn`: a write the
customer's server vouches for, with the address only once the User proved it; a Sign-up not completed has
none) and records the Event through the intake Collect uses (`eventrecording.Module.RecordFor`). Its client event id
names the occurrence (a User's Sign-up started and Email confirmed once each, any other fact by its
event), so a delivery repeated adds no copy. A fact the system caused has no User and its Event no
Contact. Which events tell a fact, and what each tells, is the pure mapping of `internal/domain/instance/activityfacts`, which the consumer's filter (`jobs`) and the use case both ask. The bus, the intake and Erasure know no Instance activity kind: the Events are customers' kind of
Event, deleted with their Contact. Deleting the Activity Workspace clears the selection (above).

A change of a User's name, address or answer to an optional consent is no fact and records no Event. `users` publishes `identityevents.UserNameChanged`
and `identityevents.UserAddressProven` (the first proof after the account stood, and a former address restored),
`consentrecords` publishes `identityevents.OptionalConsentChanged`, and the confirmed change of address is
`identityevents.EmailChanged`. The job `jobs.InstanceActivityContactArgs` calls
`instanceactivity.UseCase.Follow`, which holds the User, lists the Contacts that refer to them in every Workspace
(`contacts.Module.OfUserIn`) and writes each from the User as they stand (`contacts.Module.UpdateUserIn`, which locks
the Contact first and creates none). The selection is not read. The hold locks the User's row as an update does, so
writes of their Contacts run one after another, and events handled out of order leave the current name and address.

After each write of a User's Contact, in `Follow` and before the Event in `Record`, `UseCase.recordConsentIn` gives the
Contact what the User answers on the Sign-up item marked as consent to the operator's mailings, through
`confirmations`, `channelstop` and `unsubscribes.Returns`. An answer waits until the User proved the address, and an
acceptance until the Contact holds it. A withdrawal reaches the proved address whoever holds it. Once an answer reached an
address the Contact holds, `contacts.Module.UserConsentAppliedIn` keeps its time on the Contact, and it is not applied
again. Which Contact a User's write goes to is the rule `contacts/stateless/usertarget`, asked again once the Contact is
locked: a Contact that no longer fits fails the job (`contacts.ErrUserTargetChanged`), and its retry chooses anew.
The User's row is locked before their Contacts, here, in a User's deletion and in a Contact merge that moves the reference.

No `forbid_symbol` names an unchecked operation: that list holds only what the program's builders use (the raw
client, the ent hooks and guards, the upgrade boundaries, river's workers). They are the Live
use writes behind the Removal check (`tagsunchecked.Deletion`, the edit
`contactsunchecked.CustomFieldUpdate`, `integrationsunchecked.Deletion` and
`sendingdomainsunchecked.Deletion`, each opened on its row, then checked by the use case and
applied, ADR 0145), User deletion's removals
(`membershipsunchecked.Module.LeaveDoomedWorkspaceIn`, which lets the only Owner of a Workspace in its
deletion window leave, and the User row, `usersunchecked.Deletion`, opened on its row like the
Removal writes), the restore and the tombstone of a Workspace's deletion cycle
(`workspacesunchecked.Module.RestoreIn` and `TombstoneIn`; the erase deletes a Workspace's rows itself, ADR
0110, so no owner's removal of them has a name) and each owner's step of a Contact's Erasure (`visitorsunchecked.Module.EraseSubject`, `eventsunchecked.Module.EraseSubject` of
the bus, `trackingattemptsunchecked.Module.EraseSubject`, `suppressionsunchecked.Module.EraseContact` and the others
`internal/usecase/contacterasure`
sequences, with the Contact row last, `contactsunchecked.Module.DeleteIn`; no step touches the job queue, whose work for the Contact is left to its workers, ADR 0021), the deletion of the Visitors nobody
identified (`visitorsunchecked.Module.TakeUnidentifiedIn` and `DeleteIn` around the same
`eventsunchecked.Module.EraseSubject`, run by `internal/usecase/visitorretention`, ADR 0215), and a refusal's reach-back (`reachbackunchecked.Module.Withdraw`, with the bus's `eventsunchecked.Module.DeleteEngagementOf` it calls). A new fence for any other caller has the same form: a
subpackage and one component whose `allow_importers` names who may import it, as the readers of
the Removal check are (`<module>use`). The tests of the operation live in the use case's own `_test` package
(`internal/usecase/tagdeletion`, `internal/usecase/unsubscriberecording`; a retype's refusal is tested through the API's Custom field update, an Erasure through the APIs' Contact deletion and Privacy request), through its exports; the domain module keeps the tests of its own
rows, and an unchecked operation's own tests of its rows are its subpackage's (`suppressionsunchecked`, and the reach-back's batch in `reachbackunchecked`). What the Removal check finds is tested in its own package
(`internal/domain/orchestration/removalcheck`). The Secret re-encryption (`sphericon encryption-key reencrypt`) spans
every Workspace and the Users and Staff members besides, and is no use case (#1361): it holds no
rule of its own. Each module that owns a table with stored secrets (`integrations`,
`webhookendpoints`, `sendingdomains`, `secondfactors`, `staffmembers`, `automations`, `rules`, and
an Edition's) hands over its columns as `secrets.Sweep` values (`SecretSweeps`), which
the wiring builds on the raw client in a fixed order and binds to the cipher
(`app.SecretReencryption`), and the cipher sweeps them by id (`secrets.Cipher.Reencrypt`): a
compare-and-swap of the text, or for a version of a Rule or an Automation a write on its owner's
revision under the Workspace's lock, which reads the version again when an edit took it and leaves it to the next run while an edit holds the lock (`secrets.Guarded`, ADR 0169); the command prints the report (`internal/commandline`, whose tests run
the owners' sweeps under a rotated key). A sweep only stores the value it read again under the primary key, so no check guards it
and it is no unchecked operation.
A use case need not guard a removal: an operation whose subject's owner would have to call a
module above it is one too, and so is one that reads modules of several contexts. A Visitor
identification (`internal/usecase/visitoridentification`, built in the container like every
use case and handed to the collect surface) upserts the Contact through `contacts`, binds the
Visitor and stitches its Events onto the Contact through `visitors` (`BindIn`, which reads the
Visitor id by its own rule, `visitors.VisitorID`) and hands over its Bindings through `bindings`, in
one transaction; whether a key sent beside an Identity token is the token's is
`contacts.AliasKeys.AgreeWith`'s to say. The Analytics reports (`analyticsreport`) and what Needs
attention (`needsattentionreport`) serve live reads. Needs attention asks each owner what of its own needs attention,
in the owner's terms: `sendingdomains` the domains that lost their verification, the broken SES envelopes and the domains
not bulk-ready, `integrations` each enabled Integration's provider standing and spent Provider limit, `broadcasts` the
held and failed Broadcasts and the scheduled ones the Send cap or a Provider limit will not let out in full (`ScheduledOverLimits`, which
judges them by the rule the send path follows), `series` the active Broadcast series whose feed cannot be read (`UnreadableFeeds`), `automations` the active Automations that cannot send and their
failed runs, `webhookendpoints` the disabled endpoints and the enabled ones with a delivery that waited too long (`Late`), `warehousefeeds` the feeds that stopped or keep failing (`ListFailing`), `adspendreadings` the readings of ad spend that fail or wait for a choice (`ListTroubled`), `eventsources` the Quiet Event sources and `outboundmessages` the Send cap that applies and a missing
postal address. The use case keeps only what is the report's: the Kinds, their severity, the merge and the order. It
also compares blocked items for subscribed Webhook endpoints (ADR 0187), running only the reads whose Kinds can be
blocked. The Event log (`eventlog`) serves a page of the feed with what each row names (the
subject of its email, its Tag, Custom field, Automation and Broadcast), read once per page from their owners.
The Workspace view (`workspaceview`) reads the Workspace summary, and
makes the changes of a Workspace a member answers with it, its creation and its restore included:
a change in identity, then the read of sending.
The consent of a Destination (`internal/domain/contacts/confirmations`,
`internal/domain/contacts/unsubscribes` and `internal/domain/contacts/channelstop`, the stops read in
the Channel) sits in the contacts context, below the Broadcasts and Automations an unsubscribe
touches: easement fails its import of `broadcasts`, `automations` or a use case as an import
against the order of the contexts (`domain-contacts`), so `unsubscriberecording` handles an
Automation-scoped Telegram link exit in the opt-out's transaction. Email exits follow the ordinary
Automation Event evaluation. An email opt-out's contacts effects (the opt-out, the Confirmation
withdrawn on `everything`, `contact.consent_superseded` when a later return stands and
`email.unsubscribed`) are `channelstop`'s email hand stop: the use case runs it in the transaction it
opens for a link or an opt-out by hand. A Telegram link's are the stop a Telegram button makes, from
the same core as `channelstop.StopTelegram` (`StopTelegramByLink`, then `PublishTelegramStop`): the
opt-out of the link's source and `telegram.unsubscribed` for every Contact the user is Bound to, keyed
by the opt-out, so a click after a `/start` is a new Event. A return is the owners' too: a lift's
`email.resubscribed` (with the `unsubscribe.lift` Audit entry of an API token's lift) is
`unsubscribes.PublishEmailReturn`, called by `LiftOptOut`, the page's return and the Confirmation's
return from `everything`, and a Telegram return's `telegram.resubscribed` is
`channelstop.PublishTelegramReturn`, which the use case and the `/start` resumption call. The consent
rules of the Preference page sit with the rows they read: whether a link proves its Destination
(a fresh link, or a message sent there within `RecentPreferenceWindow`) is
`outboundmessages.PreferenceProof`, and which Channels return to one source is
`unsubscribes.SupportsSourceReturn`; the use case only composes them. Every opt-out's Destination is
normalized by `unsubscribes.Destination`. A link of an erased Workspace records
nothing (`workspaces.Erasures`, the one rule of every write a link reached through
`workspaces.Module.LinkScope` makes), and the Contact import (`contactimports`) records each opt-out
of its refusal columns through `channelstop` on every Channel. No opt-out writes a Broadcast row: the recipient row is the
`broadcasts` module's (ADR 0102). Every new opt-out made on a received message, by a link on any
Channel or a Telegram button, publishes the internal `message.unsubscribed` in its transaction
(`unsubscriberecording`, or `channelstop` for an SMS link and a Telegram button), and the broadcasts
consumer (`event_broadcast_unsubscribe`, a job per ADR 0101) is the one caller of
`broadcasts.Module.RecordUnsubscribe`, after the opt-out commits (ADR 0115). The public
`email.unsubscribed`, `telegram.unsubscribed` and `sms.unsubscribed` name the Broadcast on the
Contact's Event only and count nothing. Nothing is lost: the job is inserted in the opt-out's
transaction, and the count is set once.
`unsubscribes` is the lowest of the three: `confirmations` imports it (a START lifts the opt-out),
and `channelstop` composes both (a stop drops the Confirmation).
