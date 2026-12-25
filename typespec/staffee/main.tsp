import "@typespec/http";
import "@typespec/rest";
import "@typespec/openapi";

import "./transport/scalars.tsp";
import "./transport/staff-permissions.tsp";
import "./transport/audit.tsp";
import "./transport/errors.tsp";
import "./transport/pagination.tsp";
import "./transport/limits.tsp";
import "./resources/workspaces.tsp";
import "./resources/audit.tsp";
import "./resources/signup-survey.tsp";

using TypeSpec.OpenAPI;
using TypeSpec.Http;

@service(#{ title: "Sphericon Staff Enterprise API" })
@doc("The Enterprise sections of the Staff console (license feature `staff`, ADR 0026, ADR 0063): the cross-workspace views and actions of a Staff member. Served under /ui-staff beside the core Staff API, with its session cookie; without the feature every route answers 404.")
@info(#{ version: "1.0.0" })
@server("http://localhost:3000/ui-staff", "Local development staff API")
@useAuth(ApiKeyAuth<ApiKeyLocation.cookie, "STAFF_JWT">)
@closedRequestBodies
@everyOperationDeclares("problem", "staffPermissions")
namespace Sphericon;
