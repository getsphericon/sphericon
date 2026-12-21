using TypeSpec.Http;

namespace Sphericon;

/** The error catalog (ADR 0222): the machine-readable reason a client branches on, beyond the
 * HTTP status. Every problem carries one `code`, and so does each of its field errors. Within an
 * API version the catalog only grows: a client treats a value it does not know as the generic code
 * of the problem's status. */
// This surface owns the codes it returns. The status annotations emit the OpenAPI catalog.
@problemStatuses
enum ProblemCode {
  // Why a request was refused as a whole: the status's generic code, which a refusal without a code
  // of its own answers with.

  /** The request is refused as a client error: its input does not hold. Any field it names is in
   * `errors` */
  @status(400)
  @generic
  invalidRequest: "invalid_request",

  /** A reference the request carries does not stand: a link that is forged, expired or spent, a
   * cursor the server never handed out */
  @status(400)
  invalidReference: "invalid_reference",

  /** The credential does not hold: it is missing, wrong, revoked or expired */
  @status(401)
  @generic
  unauthorized: "unauthorized",

  /** The Instance's License does not include the capability */
  @status(402)
  @generic
  licenseRequired: "license_required",

  /** The credential cannot perform this operation. */
  @status(403)
  @generic
  forbidden: "forbidden",

  /** The resource does not exist in the caller's Workspace; a resource of another Workspace reads
   * the same */
  @status(404)
  @generic
  notFound: "not_found",

  /** The operation conflicts with the current state. */
  @status(409)
  @generic
  invalidState: "invalid_state",

  /** The answer's resource is gone for good (an expired confirmation or email verification link) */
  @status(410)
  @generic
  gone: "gone",

  /** The request body is larger than the limit */
  @status(413)
  @generic
  payloadTooLarge: "payload_too_large",

  /** The client sent more requests than its limit allows; `Retry-After` says how long to wait
   * (ADR 0025) */
  @status(429)
  @generic
  rateLimited: "rate_limited",

  /** The server failed on a request that was right; the log has the cause, the answer none */
  @status(500)
  @generic
  internalError: "internal_error",

  /** The server cannot answer now (a database that restarts); the request may be sent again */
  @status(503)
  @generic
  unavailable: "unavailable",

  // Why one field of a request was refused: the code of an entry of `errors`.

  /** The field is required and the request leaves it out */
  required: "required",

  /** The field's value is of another type than the contract says */
  invalidType: "invalid_type",

  /** The field's value is outside what the field takes: not in its enum, out of its range or
   * length, not in its pattern, or a value a rule of the Workspace refuses */
  invalidValue: "invalid_value",

  /** The contract does not declare the property: a request body is a closed object (ADR 0148) */
  unknownProperty: "unknown_property",

  /** A development server's database has not run the migrations this build needs
   * (ADR 0033); `POST /site/schema/migrations` runs them. A production Instance never
   * sends it: its start guard refuses to start instead */
  migrationsPending: "migrations_pending",
}

/** What a development server adds to a 500 so the page can show the fault; a production
 * Instance never sends it */
model ProblemDebug {
  /** The error that failed the request, or the panic value */
  error: string;

  /** The goroutine stack of a panic; absent for an error a handler returned */
  stack?: string;

  /** The request id the server log carries for this request */
  requestId?: string;

  /** The HTTP method of the failed request */
  method: string;

  /** The path of the failed request */
  path: string;
}

/** One field of the request a problem is about (ADR 0222) */
model FieldProblem {
  /** A JSON Pointer (RFC 6901) to the field in the request body: `/name`, `/content/subject`, `/entries/1/name`;
   * an empty string is the body itself */
  pointer: string;

  /** Why the field is refused: one value of the error catalog */
  code: ProblemCode;

  /** A human-readable explanation of this field's refusal */
  detail: string;
}

/** RFC 9457 Problem Details */
model ProblemDetails {
  /** Why the request was refused: one value of the error catalog, on every problem */
  code: ProblemCode;

  /** A URI reference that identifies the problem type */
  type?: string;

  /** A short, human-readable summary of the problem type */
  title?: string;

  /** HTTP status code */
  status?: int32;

  /** A human-readable explanation specific to this occurrence */
  detail?: string;

  /** A URI reference that identifies the specific occurrence */
  instance?: string;

  /** Each field of the request body the problem is about, with why; empty or absent when the problem is about no field */
  errors?: FieldProblem[];

  /** Seconds to wait before retrying; set on a 429 so a client that only sees the body can show the wait */
  retryAfter?: int32;

  /** Why a 500 happened, sent only by a development server (`SPHERICON_ENV=development`) */
  debug?: ProblemDebug;
}

/** The answer of every request a surface refuses or fails (RFC 7807), whatever its status: the
 * status is the response's and the body's `status`, and `code` tells apart the answers a client
 * branches on. A 429 (a rate limit, ADR 0025) and a 503 also carry `Retry-After` and, for the
 * rate limit, the `RateLimit` and `RateLimit-Policy` headers of the IETF draft (ADR 0222), which a
 * limited operation's other answers carry too; the body's `retryAfter` is the wait for a client
 * that reads only the body. Every operation declares it, as the `default` response (ADR 0103). */
@error
model Problem {
  @header contentType: "application/problem+json";

  /** Seconds to wait before sending the request again; sent with a 429 and a 503 */
  @header("Retry-After") retryAfter?: int32;

  ...RateLimitHeaders;
  @body body: ProblemDetails;
}

/**
 * The rate limit of the token a response answers, in the headers of the IETF draft (ADR 0222): the
 * rate-limit middleware writes them before the handler
 * runs, so they are optional here and no handler sets them: the server is their one writer
 * (ADR 0025).
 */
model RateLimitHeaders {
  /** What the token has left in each of its limits, as items of the draft's structured list:
   * `"default";a=94;w=41` is 94 requests available for 41 more seconds. A request over a limit is
   * answered `429` and `Retry-After` */
  @header("RateLimit") rateLimit?: string;

  /** The quotas of the token, one item per limit, as the draft's structured list:
   * `"default";q=100;w=60` is 100 requests in a window of 60 seconds */
  @header("RateLimit-Policy") rateLimitPolicy?: string;
}
