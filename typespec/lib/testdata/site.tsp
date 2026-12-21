// `@everyOperationDeclares("workspacePermissions")`, as /site declares it.
import "@typespec/http";
import "../../site/transport/permissions.tsp";

using TypeSpec.Http;
using Sphericon;

@service(#{ title: "Fixture" })
@everyOperationDeclares("workspacePermissions")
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
