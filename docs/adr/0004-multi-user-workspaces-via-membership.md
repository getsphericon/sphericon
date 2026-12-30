# Workspaces are multi-user via Membership, not single-owner

A Workspace is reached through **Memberships**, a `User × Workspace × Role` join, rather than owned by a
single `User`. A User can belong to many Workspaces and a Workspace to many Users, each Membership carrying
a Role. A Role is a named set of Permissions ([[0061-access-to-an-operation-is-declared-in-the-contract]]).

Above the Workspace stands the Organization it belongs to. Its Organization Owners reach the people of its
Workspaces, not their data: access to a Workspace's data is still a Membership
([[0411-every-workspace-belongs-to-an-organization]]).

The join was laid in before any team feature was built, because a multi-user SaaS was on the roadmap and
retrofitting access control onto a single-owner schema is expensive: every ownership check, every "who can
see this workspace" query, and the auth layer would have to change at once.

## Considered options

- **One owner per Workspace** (`Workspace.user_id`): what the schema had. Rejected for the reason above.

## Consequences

- Authorization is "does this User have a Membership on this Workspace (with a sufficient
  Role)?", not "is this User the workspace owner?".
