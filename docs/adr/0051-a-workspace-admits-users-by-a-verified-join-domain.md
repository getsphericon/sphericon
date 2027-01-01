# A Workspace admits Users by a verified Join domain

A company that runs its marketing in sphericon invited every colleague by hand. An Owner wants
"everyone at `@acme.com` can join our Workspace" without managing a list, on a self-hosted Instance
and a hosted one alike, and without anyone being able to claim a domain they do not own. This is a
membership rule over one DNS-verified domain, not federation, so it lives in the core and takes no
license key (ADR 0014: SAML, OIDC and SCIM stay Enterprise). Core against Enterprise is a one-way
door, and this lands in the core for good.

## Decisions

- **Join domain and Domain join.** A **Join domain** is a Workspace-scoped domain an Owner proves by publishing
  a TXT record at `_sphericon-join.<domain>`. A **Domain join** is a Membership created because its member
  proved an address on a verified Join domain; the Membership's `source` is `domain`. A Workspace has a switch,
  `workspaces.domain_join_enabled`, off by default, that an Owner turns on and off on its own (adding a domain
  never gives anyone access by surprise). A verified domain stays reserved to its Workspace while the switch is
  off. Both are on Team > Access
  ([[0317-the-team-page-admits-people-by-invitations-a-join-link-and-join-domains]]).
- **When a User joins.** Only at the moment an address becomes a Proven email (ADR 0048,
  `email_proven_at` stamped from empty), and in the transaction that stamps it, so the Membership
  and the proof are atomic. An address proven before the switch was turned on never joins
  afterwards, and turning the switch on adds nobody and invites nobody: no endpoint reveals whether an address has
  a User (ADR 0031), and a mass Invitation would. An Owner invites such a person by hand, as before.
- **Which Workspace.** The address's domain, normalized as a Join domain is (lower case, IDN as
  punycode), must equal a verified Join domain exactly: `acme.com` does not cover `eu.acme.com`.
  The verified-only unique index makes at most one Workspace hold it, so a person joins at most one
  Workspace. The join reads the stored verification and never DNS inside the transaction: a domain
  that lost its record stops admitting people once the periodic re-check has un-verified it (the
  re-check and its mail to the Owners are the Sending domain pattern; existing Memberships stay).
- **One decision, one apply step.** `DecideJoin` is a pure function of the facts (the switch, the Workspace's
  state, an existing Membership and whether it is deactivated) with the outcomes join and nothing plus the
  reason, tested branch by branch and by properties like `DecideSignin` (ADR 0048). `ApplyDomainJoinIn` is the
  one place that applies it, called explicitly from each step that proves an address. It is not an
  ent hook: a hook would hide a Membership insert inside a User update. The Membership is `member`
  with source `domain`, never `owner` or `admin`; nothing happens for a suspended Workspace or one
  in its deletion window (ADR 0043), and a Staff hold is not a join gate. A Deactivated member is skipped: only
  a Reactivation brings them back
  ([[0318-a-removed-member-is-deactivated-and-comes-back-only-by-reactivation]]). The joiner is not mailed. The
  member who last turned the switch on is, if they asked to be told
  ([[0317-the-team-page-admits-people-by-invitations-a-join-link-and-join-domains]]).
- **A closed sign-up admits by domain only through a Sign-in provider.** It creates the User for a proven address
  on a verified Join domain with the switch on, and the Domain join happens at once. A password sign-up on that
  domain is refused
  ([[0237-sign-up-follows-the-mode-and-a-bot-check-guards-what-anyone-can-trigger]]).
- **A provider that does not run the mailbox (GitHub) proves no address on a Join domain by itself.** Its sign-in
  waits for a link mailed to the address, and the Domain join happens when that link is followed
  ([[0048-sign-in-providers-prove-an-email-and-replace-only-the-password]]).
- **Roles.** An Invitation accepted by a member raises `member` to `admin` and never lowers a Role,
  so an explicit Invitation beats the domain rule.
- **Landing.** The verify-link response carries the Workspace to open, `landingWorkspaceId`: the
  joined one, or none when the person joined nothing and names their Organization next. The joiner gets no
  Workspace of their own beside it ([[0411-every-workspace-belongs-to-an-organization]]).
- **Audit.** The join is an explicit `membership.domain_join` entry (ADR 0022) with the system as
  the actor, the joiner as the target and the domain and Role in the diff. The switch is an explicit
  `workspace.update` entry with a `domain_join_enabled` diff, like the Two-factor requirement.
  The Join domain rows are Audited entities.
- **Scoping (ADR 0017).** The join builds a `*scoped.Scoped` for a Workspace the User has no session
  in, right after the Join domain row named it: an entry of the closed list in
  `docs/architecture/workspace-scoping.md`. The Instance-wide lookup of a domain to its verified row runs before
  any scope exists, so the module of the Join domains is on the raw-client list.
- **Operations.** Listing, adding, verifying and removing Join domains and reading and setting the
  switch are `/ui` operations under the `join_domains:manage` Permission (owner and admin,
  [[0061-access-to-an-operation-is-declared-in-the-contract]]); nothing is
  added to the external API or MCP. The
  members list shows how each member got in (`source`).

## Which proof points trigger it

Every place the Proven email is stamped from empty, and the confirmed email change:

- the verify link, and a reset link followed by a still-Unverified User, which completes the same sign-up;
- a reset link followed by a Verified User whose address was never proven;
- a Sign-in provider's create, link and take-over;
- a confirmed email change.

A write that may find the address already proven joins only when it stamped the proof: a reset link followed by
a User whose address was already proven is a plain password change and joins nothing.

Two steps prove nothing and never join: accepting an Invitation, whose link the inviter holds too
([[0158-an-invitation-link-verifies-an-address-but-proves-nothing]]), and creating a User on an Instance with
verification off, by a sign-up or by `create-owner`.

## Considered options

- **The Invitation accept as a proof point.** We did this and dropped it: any Owner or Admin could invite an
  address on another Workspace's Join domain, accept the link themselves and join that Workspace without
  controlling a mailbox on its domain.
- **A removed member rejoins by proving an address on the domain again.** We accepted this and dropped it: it would
  undo an Owner's decision without them. A person who signs up as a new User with another mailbox on the domain
  still joins.

## Consequences

- Out of scope, on purpose: approval-based joining, a Role other than `member`, subdomain or
  wildcard domains, adding existing Users when the switch is turned on, blocking people with a
  matching address from creating their own Workspaces, and any exposure through the external API.
