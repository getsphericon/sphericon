// `@everyOperationDeclares("staffPermissions")`, as /ui-staff declares it (ADR 0230).
import "@typespec/http";
import "../../staff/transport/staff-permissions.tsp";

using TypeSpec.Http;
using Sphericon;

@service(#{ title: "Fixture" })
@useAuth(ApiKeyAuth<ApiKeyLocation.cookie, "STAFF_JWT">)
@everyOperationDeclares("staffPermissions")
namespace Fixture;

@route("/jobs")
@get
@requiresStaffPermissions(#[StaffPermission.jobsRead])
op jobs(): void;

@route("/me")
@get
@requiresStaffPermissions(#[])
op me(): void;

// expect-next-line: sphericon/staff-permissions-missing
@route("/members")
@get
op members(): void;

// expect-next-line: sphericon/staff-permissions-on-public
@route("/auth/login")
@post
@useAuth(NoAuth)
@requiresStaffPermissions(#[])
op login(): void;

@route("/auth/activation")
@post
@useAuth(NoAuth)
op activation(): void;
