import "@typespec/http";
import "./transport/errors.tsp";

using TypeSpec.Http;

namespace Sphericon;

// What only /api declares: the headers and the error answer that carry its version, and the date a
// credential pins. The other surfaces keep their design (ADR 0222), so none of this is imported by
// them. The `ApiVersion` enum itself is in transport/errors.tsp: the External `ProblemDetails` lists the
// served versions in it.

/**
 * The name of the header that carries the API's version, in a request and in a response. The
 * request header is not declared as a parameter of every operation: it would be one more parameter
 * in every generated client and handler, and no operation reads it, a middleware does. It is stated
 * once, here, and the service names it in `x-version-header` for what is generated from the
 * contract (the server's `apiversion.Header`).
 */
const VersionHeader = "Sphericon-Version";

/**
 * The version a credential or a Webhook endpoint pins (ADR 0222): the version of `ApiVersion` that
 * was current when it was created. It stays pinned after its version is retired, so it is a date
 * rather than a member of `ApiVersion`: a request at a retired pin is refused unless it names a
 * served version, and the credential still reads back the version it pins.
 */
@pattern("^[0-9]{4}-[0-9]{2}-[0-9]{2}$")
scalar PinnedApiVersion extends string;

/**
 * The version an answer was made at, in the `Sphericon-Version` header (ADR 0222): the one the
 * request named, otherwise the one its credential pinned, otherwise the current one. A middleware
 * writes it before the handler runs, so it is optional here and no handler sets it.
 */
model ApiVersionHeader {
  /** The version of the API this answer was made at */
  @header(VersionHeader) sphericonVersion?: ApiVersion;
}

/**
 * The headers every success response of /api declares, whoever writes them: the rate limit and the
 * version the answer was made at. The surfaces other than /api declare neither (ADR 0222).
 */
model ApiResponseHeaders {
  ...RateLimitHeaders;
  ...ApiVersionHeader;
}

/**
 * The answer of every request /api refuses or fails: the `Problem`, which also declares the
 * `Sphericon-Version` the refusal was made at. The other surfaces answer with the `Problem` alone.
 */
@error
model ApiProblem is Problem {
  ...ApiVersionHeader;
}

/** A success response whose body is `Body` and which declares the API's headers: a `200` */
model RateLimited<Body> {
  ...ApiResponseHeaders;
  ...IdempotentReplayHeader;
  @body body: Body;
}

/** A `204` that declares the API's headers */
model NoContentRateLimited {
  @statusCode statusCode: 204;
  ...ApiResponseHeaders;
  ...IdempotentReplayHeader;
}

/**
 * The answer of a request over the token's rate limit (ADR 0025, ADR 0344): `429`, the wait in
 * `Retry-After` and the limits in `RateLimit` and `RateLimit-Policy`. Declared on every operation
 * that declares the rate-limit headers, by `@derivedErrors`, never by hand.
 */
@error
model TooManyRequests {
  @statusCode statusCode: 429;
  @header contentType: "application/problem+json";

  /** Seconds to wait before sending the request again. The middleware that answers the `429` writes it, so it is optional here, as on the `Problem` */
  @header("Retry-After") retryAfter?: int32;

  /** What the token has left in each of its limits: `"default";a=0;w=41` */
  @header("RateLimit") rateLimit?: string;

  /** The quotas of the token, one item per limit: `"default";q=100;w=60` */
  @header("RateLimit-Policy") rateLimitPolicy?: string;

  ...ApiVersionHeader;
  @body body: ProblemDetails;
}

/**
 * The answer of an edit whose `If-Match` is no longer the resource's Revision (ADR 0222, ADR 0344):
 * `412`, nothing was written. Declared on every operation that takes `If-Match`, by `@derivedErrors`.
 */
@error
model PreconditionFailed {
  @statusCode statusCode: 412;
  @header contentType: "application/problem+json";
  ...RateLimitHeaders;
  ...ApiVersionHeader;
  @body body: ProblemDetails;
}

/**
 * The answer of an edit with no `If-Match` (ADR 0222, ADR 0344): `428`, nothing was written.
 * Declared on every operation that takes `If-Match`, by `@derivedErrors`.
 */
@error
model PreconditionRequired {
  @statusCode statusCode: 428;
  @header contentType: "application/problem+json";
  ...RateLimitHeaders;
  ...ApiVersionHeader;
  @body body: ProblemDetails;
}
