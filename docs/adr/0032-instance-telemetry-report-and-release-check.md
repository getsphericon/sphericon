# An Instance sends an anonymous Telemetry report, opt-out, and checks for releases on a separate channel

A self-hosted Instance sends the project one **Telemetry report** a day, on by default, so the
project can see which versions, deploy shapes and features are in use. The report is anonymous and
exactly documented: its schema is a TypeSpec contract (`typespec/telemetry`, compiled to an OpenAPI
file published in `docs/`, with an ogen-generated client), so the documentation is the contract and a
test compares every built report against it. It carries the app version and edition, OS, arch,
deploy shape, Postgres major, locale, the Instance's age, order-of-magnitude counts (Workspaces,
Contacts, emails sent in 30 days) and "used in the last 30 days" flags. It never carries a name,
domain, address, host, error text, licence key or an exact number. The **Instance id** is a random
value stored in the database, derived from nothing.

The **Release check** is a separate channel: a daily GET of the public GitHub Releases `latest`
(prereleases excluded) that sends nothing about the Instance, feeding an admin-only banner. It has its
own switch, so a self-hoster who refuses telemetry still learns about a security release.

## Decisions

- **The Mode sets both** ([[0060-an-instance-runs-in-one-mode]]). In `saas` the report and the Release check are
  off, and the setting shows as locked. In `selfhosted` the Release check is on, and the report is on until a
  Staff member switches it off. `SPHERICON_DO_NOT_TRACK=1` turns both off and locks them, and can never switch
  one on. `dev` builds and the test environment never send.
- **The report belongs to the Staff console** ([[0063-every-instance-has-a-staff-console-and-sign-up-is-always-open]]):
  its switch with the lock, the one-time notice and its acknowledgement, the preview of the report as it would
  be sent (available even when sending is off), the link to its schema and the expiry of the License key. Any
  signed-in Staff member opens them, and no `/ui` operation exposes them.
- **The first report waits for the notice.** It is sent only after a Staff member acknowledged the notice in the
  console, so an Instance without a Staff member sends no report.
- **The release banner reaches Workspace Owners as well as the console**, so an Instance without a Staff member
  still learns of a security release. The result of the check is public, so one read-only `/ui` operation returns
  the newer release to a User who holds `release:read` (an owner) in any live Workspace. In `selfhosted` it also
  returns the running version ([[0352-the-sidebar-reads-from-the-workspace-to-the-person]]).
- **The expiry of the License key** ([[0035-an-expired-license-key-falls-back-to-the-core]]) is shown only in the
  console: in `saas` the Instance holds a key too, and its expiry is no business of the Workspaces.
- **A send is fire-and-forget**: a five-second timeout, no retry queue (the next cycle is the retry), a
  debug-level log line, no effect on boot, readiness or health. The receiving service lives outside this
  repository and stores no source address.

## Considered Options

- **Opt-in.** Rejected: opt-in installs report in single-digit percentages, which makes the data
  useless; the notice, the preview and the published schema carry the honesty instead.
- **One channel and one switch for version check and report (the first ROADMAP draft).** Rejected:
  refusing telemetry would also hide the "a release exists" banner, a security cost the self-hoster should
  not pay for privacy.
- **PostHog SDK in the binary.** Rejected: a third-party SDK and a third party seeing every address for
  a single daily POST; our own endpoint decides what is kept.
- **A variable for each of the two** (`SPHERICON_TELEMETRY`, `SPHERICON_RELEASE_CHECK`). We did this and dropped
  it for the Mode: a deployment set by independent switches could be half one and half the other.
- **The Owners of the oldest Workspace decide in the app.** We did this and dropped it: the rule depended on who
  happened to create a Workspace first.

## Consequences

A new field in the report is a schema change with its documentation in the same commit; a field that
could identify a Workspace or a person is not added. A database cloned from another Instance (a staging
copy) shares its Instance id; that noise is accepted and there is no way to regenerate the id in the
app. The Release check depends on GitHub's API and rate limits; a static manifest on our own domain
replaces it if that becomes a problem.
