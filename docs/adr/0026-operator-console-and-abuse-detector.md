# The Staff console's sections across Workspaces and the abuse detector: one licensed feature on the suspension mechanism

[[0007-workspace-suspension-in-core]] left what works across Workspaces, and the automated detector, to an
Edition, and [[0008-operator-separate-identity]] fixed the Staff member as a separate identity. This
ADR settles how both are built. It adds no new freeze path: both only set and clear the core
`suspended` state.

The Staff member, its sign-in and the console itself are the core's, on every Instance and without a License key,
and hold the Instance's own settings
([[0063-every-instance-has-a-staff-console-and-sign-up-is-always-open]]). The sections across Workspaces, the
service endpoints and the detector are in the Edition's module
([[0400-an-edition-is-a-module-outside-this-repository]]).

## Decisions

### One licensed feature

The console's sections across Workspaces, the Service credentials and the detector ship under a single
license feature, `staff`. They are meaningful only together, for the SaaS.

### Staff member identity and surface

- A store of its own. No self-signup: `sphericon staff create <email>` makes the first Staff member, and Staff
  invite the others from the console ([[0226-staff-access-is-granted-by-resource-and-action]]).
- Password plus mandatory TOTP (two-step login of [[0020-session-expiry-epoch-and-two-step-login]]),
  a separate cookie and JWT secret, a shorter session than a customer's with no "remember me",
  attempts limited by [[0025-rate-limiting-hybrid-store-workspace-key]]. A lost password or TOTP is reset
  only through the CLI.
- The Staff sign-in is the second adapter of the login module (ADR 0020): it supplies the Staff member store,
  challenge and TOTP check, the module owns the order of steps.
- Login hardening reuses the ADR 0025 machinery: failed password and TOTP attempts feed one
  `auth_attempt` counter per address under its own kind, `staff_login`, so a Staff member and a
  User of the same address never share a counter. The delay answers the standard 429 even for a
  correct password or code, a started session resets the counter (the password step does not),
  and the per-IP login cap covers both `/ui-staff` login steps. `sphericon staff reset-totp
  <email>` clears the TOTP and ends the Staff member's sessions; the Staff member re-enrols at next
  login. Signed-in Staff members can change their own password or replace their authenticator in
  their account settings. Both changes require the current password and a fresh code. A replacement
  also requires a code from the new authenticator before it replaces the current key. Both changes
  end every session for that Staff member.
- An API surface of its own, `/ui-staff/*` ([[0390-the-consoles-own-apis-are-under-ui-and-ui-staff]]): its own
  TypeSpec spec, server and handlers. The console is a lazily loaded route subtree in the same SPA; without the
  license the routes across Workspaces answer 404.
- **What a Staff member may do is granted by resource and action**, each protected operation checked against the
  current grants ([[0226-staff-access-is-granted-by-resource-and-action]]).
- Staff member handlers need the raw `*ent.Client`, so their module is on the closed list in
  `docs/architecture/workspace-scoping.md`.

### Service credential: the machine identity of the Staff surface

A service that is not a person calls the Staff surface with a **Service credential**
([[0009-usage-metering-and-operator-holds]]). It sits next to the human Staff member, not inside it: no
password, no cookie, no TOTP, no console access.

- A store of its own, written and read only by the Edition, with no Workspace and
  no Membership (like the Staff member). It is a bearer value `smsc_<prefix>_<secret>`; only the SHA-256 of
  the secret is stored (the secret is 40 random characters and is checked on every request, so a slow
  password hash would add cost and no strength).
- Created, rotated and revoked **only by the command line** (`sphericon service-credential
  create|rotate|revoke|list`). No endpoint can mint or change a credential. The value is shown once.
- Limited to named scopes: `usage:read`, `workspaces:read`, `domains:read`, `holds:write`. Every service operation
  names the scopes it needs in one map, and an operation without an entry is refused to every
  credential, so a new endpoint cannot ship unguarded.
- A service may hold two active credentials at once (the name is not unique), so a rotation has no
  downtime: `rotate` issues a second one, `revoke` ends the old one. Each credential has an optional
  expiry and a last-used time, which `list` shows. A revoked or expired credential is refused.
- **Served only on an internal listener**, in the manner of the metrics listener
  ([[0018-metrics-opt-in-internal-listener]]): the service endpoints are a separate TypeSpec
  surface and ogen server (`/service`), bound to `SPHERICON_INTERNAL_ADDR`, empty by default and then no
  listener and no route anywhere (the listener also always serves the core edge's TLS `ask`,
  [[0038-tracking-domains-are-core-and-the-edge-is-not]], but mounts `/service` only with the `staff`
  license); an address equal to the public `PORT` (or `SPHERICON_METRICS_ADDR`) is a
  configuration error and a bind failure is fatal. The public port answers 404 for `/service`. The
  network boundary is the first control and the credential the second.
- Rate limited per credential and per client address on failed
  authentication, by the machinery of [[0025-rate-limiting-hybrid-store-workspace-key]].
- **Audit actor.** A write made under a credential is recorded with actor kind `service`, the
  credential's id and its name, in the manner of an API token. Like a Staff member it is staff of the
  platform: every customer-facing read shows it as "sphericon staff" with no id
  ([[0022-audit-log-ee-captured-at-scoped-client]]), and only the Staff console names it.
- All of it runs under the same `staff` license feature; unlicensed, no service endpoint is served
  (`/service` answers 404, even on the internal listener, which then serves only the TLS `ask`) and the
  commands refuse.

### Console v1 shows metadata only

Workspace list and search by Workspace id, suspension state (actor, reason, time), Complaint and Bounce rates,
send volume, the signals of a Workspace worth a look (ADR 0273), the Audit log. Actions: suspend with a reason,
unsuspend, set or clear the detector exemption. No Contacts, content or Events; impersonation stays deferred
(ADR 0008).

### Actor attribution

`suspended_by` becomes a structured actor: `system`, `cli`, or a Staff member id. The customer
sees a Staff member action as "sphericon staff" (Audit, glossary); the internal record keeps the real
id. Staff member is a kind of actor in the Audit log.

### Detector

An hourly job, per (Workspace, Sending domain), over a
trailing 24-hour window. It suspends the whole Workspace (`system`) at a Complaint rate of 0.3% or a
Bounce rate of 10% ([[0011-deliverability-rate-metrics]]), each from 1,000 messages in its denominator.
The warning below these limits is the core's
([[0273-the-deliverability-warning-is-the-cores-and-staff-see-who-to-look-at]]).

Any breach on any domain freezes the Workspace, because the hold is source-level (ADR 0007).
The limits and the volume floor are constants
([[0392-a-variable-is-for-what-an-operator-knows-better-than-the-product]]).

### No loop after unsuspend

Unsuspend records `cleared_at`; the detector counts only events after it, and will not freeze the
Workspace again until 1000 new sends have accumulated. A detector never lifts a suspension.
Same idea as SES recounting only after the sender's fixes.

### Exemption

A Staff member may exempt a Workspace from the detector (one flag, audited). It stays visible in the
console with its rates and can still be suspended by hand.

### Notices and appeal

The freeze email goes from the System sender, not the Workspace's Integration
(which is held), to every owner. The console's banner shows the reason and a support contact
(`SPHERICON_SUPPORT_EMAIL`). Appeal is an email; there is no in-app form or ticketing.

## Considered options

- **One Staff member role, and every Staff member created from the command line.** We did this and dropped it: giving
  each the same access makes it unsafe to delegate only one of the duties.
- **Detector auto-unsuspends once rates recover** (rejected): the unfreeze decision stays human,
  or one flapping sender oscillates and torches the shared reputation.
- **Separate license features for console and detector** (rejected): no customer wants one
  without the other.
- **Separate console host and app** (rejected for v1): infrastructure with no isolation gain
  that the separate cookie and license gate do not already give.

## Consequences

- The core keeps the mechanism and the CLI; an Instance without an Edition is unaffected.
