import "@typespec/http";
import "../common/errors.tsp";

using TypeSpec.Http;

namespace Sphericon;

// What only /api declares: its version and the headers and the error answer that carry it. The
// other surfaces keep their design (ADR 0222), so none of this is imported by them.

/**
 * The name of the header that carries the API's version, in a request and in a response. The
 * request header is not declared as a parameter of every operation: it would be one more parameter
 * in every generated client and handler, and no operation reads it, a middleware does. It is stated
 * once, here, and the service names it in `x-version-header` for what is generated from the
 * contract (the server's `apiversion.Header`).
 */
const VersionHeader = "Sphericon-Version";

/**
 * The versions of the external API (ADR 0222), each the date it was released on, oldest first. The
 * last is the current one. A client names the version it speaks in the `Sphericon-Version` request
 * header, and a credential (an API token, an Agent connection) and a Webhook endpoint pin the
 * current one when they are created. A version is added here and nowhere else: the server and its
 * SDKs read it from this enum.
 */
enum ApiVersion {
  `2026-12-10`: "2026-12-10",
}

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
