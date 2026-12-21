// `@everyOperationDeclares("rateLimitHeaders")`, as /api declares it: every success response of an
// operation declares the `RateLimit` and `RateLimit-Policy` headers (ADR 0222).
import "@typespec/http";
import "../../external/transport/scalars.tsp";
import "../../external/transport/errors.tsp";
import "../../external/api-version.tsp";

using TypeSpec.Http;
using Sphericon;

@service(#{ title: "Fixture" })
@everyOperationDeclares("problem", "rateLimitHeaders")
namespace Fixture;

model Contact {
  name: string;
}

@route("/contacts")
@get
op contacts(): RateLimited<Contact[]> | Problem;

@route("/tags")
@delete
op deleteTag(): NoContentRateLimited | Problem;

// expect-next-line: sphericon/rate-limit-headers-missing
@route("/segments")
@get
op segments(): Contact[] | Problem;

// expect-next-line: sphericon/rate-limit-headers-missing
@route("/ping")
@post
op ping(): NoContentResponse | Problem;

/** One of the two headers is not both */
model OnlyPolicy {
  @header("RateLimit-Policy") policy?: string;
  @body body: Contact;
}

// expect-next-line: sphericon/rate-limit-headers-missing
@route("/rules")
@get
op rules(): OnlyPolicy | Problem;
