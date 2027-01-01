# Access to an operation is declared in the contract

Who may call an operation was decided in each handler: 102 `auth.HasScope` checks on the external
API and 34 `accounts.Can…` checks on `/site`. They had drifted (a missing scope answered 401 at 99
sites and 403 at 3), a new operation was open until someone remembered its check, and the frontend
kept its own copy of the Role table (`useCurrentRole.ts`). The comparison with six Go projects and
cal.com
showed the same drift wherever checks are opt-in, and the `/service` surface already showed the
cure: its scopes are declared on each operation and enforced in one place
([[0026-operator-console-and-abuse-detector]]). Access is now declared in TypeSpec for every
surface, and refused unless declared.

## Decisions

- **Every operation declares what it needs.** An external operation declares the API token scopes
  it requires (`x-required-scopes`, as on `/service`), and `ExternalSecurityHandler` checks them for
  the operation it is given. A `/site` operation with a `workspaceId` in its path declares the
  Permissions it requires; an empty list means any member. A `/site` operation without a
  `workspaceId` must not declare any. A missing or misplaced declaration fails generation, and an
  operation absent from the generated table is refused to everyone.
- **A Role is a named set of Permissions** (the Gate). The table from Role to Permissions is one piece of Go,
  read through `memberships.Allows(role, permission)`. The Permission vocabulary is an enum in TypeSpec, written
  `resource:verb` like the scopes.
- **A rule about one record is a Policy in its module.** "Only an owner changes an owner" and "a Workspace keeps
  an owner" are refused by the module inside the operation, and so is any future rule that reads the record (an
  author editing only their own draft). No handler calls a Policy, so every surface gets it. A Policy that
  decides who may act asks a Permission, never a Role: "only an owner changes an owner" is the Permission
  `owners:manage`, asked when the change touches an owner.
- **One middleware does the `/site` work of `membershipFor`.** An ogen middleware reads the operation and its
  `workspaceId`, loads the caller's Membership, applies the Two-factor requirement
  ([[0020-session-expiry-epoch-and-two-step-login]]), checks the declared Permissions and puts the `*scoped.Scoped`
  (with its actor, [[0022-audit-log-ee-captured-at-scoped-client]]) in the context. The one operation that must
  work while the requirement withholds the caller (switching the requirement off) says so in the contract.
- **Refusals answer one way.** 401: no credential, or one that is invalid, revoked or expired. 403:
  a valid credential that lacks a scope, or a Membership that lacks a Permission (`code:
  permission_required`). 404: the Workspace is unknown or the caller is not a member of it, so its
  existence does not leak.
- **The client reads Permissions, it does not compute them.** The Workspace resource of the current
  User carries its `permissions`; the UI asks `can(workspace, "tokens:manage")`.
- **An Agent connection belongs to a User, an API token to the Workspace.** Approving an OAuth client (Claude
  over MCP) creates an Agent connection tied to the approving User's Membership: any member may approve one.
  Each grantable scope declares in TypeSpec the Permission needed to grant it (the `webhooks:*` scopes need
  `webhooks:manage`, `integrations:write` needs `integrations:manage`, `sending_domains:write` needs
  `sending_domains:manage`); the consent screen offers only what the User may grant, and the server refuses the
  rest. On every request an Agent connection can do what its scopes **and** its User's current Role allow, the
  Two-factor requirement applies to it, and it ends with the Membership (removal, Leaving, User deletion). Each
  User sees and revokes their own; `members:manage` sees and revokes anyone's. API tokens are minted by hand
  with `tokens:manage`, outlive the people who made them and are not shown with Agent connections.
- **A Personal token is an Agent connection without the application.** A member mints one by hand for their own
  scripts and tools, and it follows every rule of an Agent connection above: the scopes the User may grant, the
  current Role on every request, the Two-factor requirement, the end with the Membership, and who sees and
  revokes it. It has an API token's shape (a prefix, a hashed secret shown once, an optional expiry). What a
  Personal token or an Agent connection does is recorded in the Audit log as done by its User; an API token is
  recorded as itself.

## Permissions

The table is `internal/domain/identity/memberships/permissions.go`. No code compares a Role outside it and the
named Role facts (the last owner, whom to mail); the ast-grep rules `access-is-a-permission-go` and
`access-is-a-permission-tsx` refuse one.

An owner differs from an admin by ownership and the irreversible: deleting the Workspace, granting the owner
Role and changing or removing an owner (resetting an owner's Second factor too), and being told of the running
version and a newer one (`release:read`, asked of the caller's Memberships in every live Workspace). The
Instance's settings are no Workspace Role's: they are in the Staff console
([[0063-every-instance-has-a-staff-console-and-sign-up-is-always-open]]). Nor is the Account link: a role in the
Organization opens it ([[0411-every-workspace-belongs-to-an-organization]]). Time zone, Brand kit and Join
domains are an admin's: an admin already invites people as admins and holds the provider secrets, so those are
the weaker powers. A member holds none of the Permissions, so they neither export the Contacts nor lift
Suppressions, the bulk actions on personal data and on consent. Sending, Automations and Rules stay a member's
work.

## Considered Options

- **Keep the checks in the handlers and only align them**: the drift and the forgotten check come
  back with the next operation; rejected.
- **A policy engine (Cedar, Casbin, OpenFGA, OPA)**: none of our rules has a condition, a customer-written
  policy or a per-object grant, so an engine adds a language, an entity load per request and a dependency for a
  table of three Roles. Revisit when custom Roles, per-object grants or attribute conditions appear;
  `memberships.Allows` is the seam an Enterprise implementation would replace. Rejected for now.
- **Declare Roles instead of Permissions on operations** (`@Roles("admin")`, as cal.com's API v2
  does): every change of the Role table would touch every operation; rejected.
- **Cache allow decisions** (cal.com caches them for five minutes): a demoted member would keep
  access; rejected, the Role comes with the Membership the request loads anyway.
- **Keep the consent to an agent for owners and admins**: members cannot use an MCP client at all; rejected for
  an Agent connection bounded by the member's own Permissions.
