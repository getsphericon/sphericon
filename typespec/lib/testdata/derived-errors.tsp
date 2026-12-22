// `@derivedErrors`, as /api declares it: `429` on every operation that declares the rate-limit
// headers, `412` and `428` on every operation that takes `If-Match`, none written by hand (ADR 0344).
import "@typespec/http";
import "../../external/transport/scalars.tsp";
import "../../external/transport/errors.tsp";
import "../../external/api-version.tsp";

using TypeSpec.Http;
using Sphericon;

@service(#{ title: "Fixture" })
@derivedErrors
namespace Fixture;

/** The precondition of a write, as /api declares it */
model IfMatch {
  @header("If-Match") ifMatch: string;
}

model Contact {
  name: string;
}

@route("/contacts")
@get
op contacts(): RateLimited<Contact[]> | ApiProblem;

@route("/contacts/{contactId}")
@patch
op update(@path contactId: string, ...IfMatch):
  | RateLimited<Contact>
  | ApiProblem;

/** Declares no rate-limit header, so it is not limited and answers no `429` */
@route("/ping")
@post
op ping(): NoContentResponse | ApiProblem;
