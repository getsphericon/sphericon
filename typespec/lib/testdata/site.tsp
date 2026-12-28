// `@everyOperationDeclares("workspacePermissions", "organizationRole")`, as /ui declares them.
import "@typespec/http";
import "../../site/transport/permissions.tsp";
import "../../site/transport/organization-roles.tsp";

using TypeSpec.Http;
using Sphericon;

@service(#{ title: "Fixture" })
@everyOperationDeclares("workspacePermissions", "organizationRole")
namespace Fixture;

@route("/workspaces/{workspaceId}/members")
@get
@requiresPermissions(#[Permission.membersManage])
op members(@path workspaceId: int64): void;

@route("/workspaces/{workspaceId}/contacts")
@get
@requiresPermissions(#[])
@allowedWhileWithheld
op contacts(@path workspaceId: int64): void;

@route("/me")
@get
op me(): void;

@route("/workspace-deletions/{workspaceId}")
@delete
@ofDeletedWorkspace
op restore(@path workspaceId: int64): void;

// expect-next-line: sphericon/permissions-and-deleted-workspace
@route("/workspace-deletions/{workspaceId}/again")
@delete
@ofDeletedWorkspace
@requiresPermissions(#[])
op restoreAgain(@path workspaceId: int64): void;

// expect-next-line: sphericon/outside-workspace
@route("/deleted")
@get
@ofDeletedWorkspace
op deleted(): void;

// expect-next-line: sphericon/permissions-missing
@route("/workspaces/{workspaceId}/tags")
@get
op tags(@path workspaceId: int64): void;

// expect-next-line: sphericon/outside-workspace
@route("/account")
@get
@requiresPermissions(#[])
op account(): void;

// expect-next-line: sphericon/outside-workspace
@route("/session")
@get
@allowedWhileWithheld
op session(): void;

// expect-next-line: sphericon/outside-workspace
// expect-next-line: sphericon/outside-workspace
@route("/password")
@put
@requiresPermissions(#[])
@allowedWhileWithheld
op password(): void;

@route("/auth/login")
@post
@rateLimited("login")
op login(): void;

@route("/organizations/{organizationId}")
@get
@requiresOrganizationRole(OrganizationRole.billingMember)
op organization(@path organizationId: int64): void;

// An Organization's operation on one of its Workspaces declares the role, no Permissions.
@route("/organizations/{organizationId}/workspaces/{workspaceId}")
@put
@requiresOrganizationRole(OrganizationRole.owner)
op organizationWorkspace(
  @path organizationId: int64,
  @path workspaceId: int64,
): void;

// expect-next-line: sphericon/organization-role-missing
@route("/organizations/{organizationId}/people")
@get
op people(@path organizationId: int64): void;

// expect-next-line: sphericon/outside-organization
@route("/profile")
@get
@requiresOrganizationRole(OrganizationRole.owner)
op profile(): void;

// expect-next-line: sphericon/outside-workspace
@route("/organizations/{organizationId}/workspaces/{workspaceId}/name")
@get
@requiresOrganizationRole(OrganizationRole.owner)
@requiresPermissions(#[])
op both(@path organizationId: int64, @path workspaceId: int64): void;
