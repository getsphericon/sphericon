import "@typespec/http";
import "@typespec/rest";
import "@typespec/openapi";

import "./transport/scalars.tsp";
import "./transport/events.tsp";
import "./transport/errors.tsp";
import "./transport/system-events.tsp";
import "./resources/identify.tsp";
import "./resources/events.tsp";
import "./resources/onsite-form-observations.tsp";
import "./resources/telegram.tsp";
import "./resources/link-identities.tsp";

using TypeSpec.OpenAPI;
using TypeSpec.Http;

@service(#{ title: "Sphericon Collect API" })
@doc("Event ingestion for customer sites and apps, authenticated by a collect key.")
@info(#{ version: "1.0.0" })
@server("http://localhost:3000/collect", "Local development collect API")
@useAuth(ApiKeyAuth<ApiKeyLocation.header, "x-collect-key">)
@everyOperationDeclares("problem")
namespace Sphericon;
