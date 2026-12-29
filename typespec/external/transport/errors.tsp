import "./live-use.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** The error catalog (ADR 0222): the machine-readable reason a client branches on, beyond the
 * HTTP status. Every problem carries one `code`, and so does each of its field errors. Within an
 * API version the catalog only grows: a client treats a value it does not know as the generic code
 * of the problem's status. */
// This surface owns the external codes and their x-statuses metadata. A reason returned
// by the core is declared separately in typespec/core/refusals.tsp.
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

  /** The caller may not take this step, though the credential holds (a token without the scope the
   * operation needs). A Role without a Permission is `permission_required` */
  @status(403)
  @generic
  forbidden: "forbidden",

  /** The operation is an Organization's and takes an Organization token (ADR 0412), not an API token
   * or a personal token of a Workspace */
  @status(403)
  organizationTokenRequired: "organization_token_required",

  /** The operation is a Workspace's and takes its API token or a personal token, not an
   * Organization token (ADR 0412) */
  @status(403)
  apiTokenRequired: "api_token_required",

  /** The resource does not exist in the caller's Workspace; a resource of another Workspace reads
   * the same */
  @status(404)
  @generic
  notFound: "not_found",

  /** The resource's state does not allow the action now (publishing a published Automation) */
  @status(409)
  @generic
  invalidState: "invalid_state",

  /** The request would make a second resource where the value of a field must be unique (an
   * address another Contact already has); the field is in `errors` */
  @status(409)
  alreadyExists: "already_exists",

  /** The resource is archived, so it is read-only until it is unarchived (ADR 0100) */
  @status(409)
  archived: "archived",

  /** Live work still uses the resource, so it cannot be removed or archived; `usedBy` lists the
   * work (ADR 0049) */
  @status(409)
  inUse: "in_use",

  /** The answer's resource is gone for good (an expired confirmation or email verification link) */
  @status(410)
  @generic
  gone: "gone",

  /** The request body is larger than the limit */
  @status(413)
  @generic
  payloadTooLarge: "payload_too_large",

  /** The request lacks an input this case alone needs, which the client sends once it is refused
   * (a password for a link opened in another browser) */
  @status(428)
  @generic
  inputRequired: "input_required",

  /** The client sent more requests than its limit allows; `Retry-After` says how long to wait
   * (ADR 0025) */
  @status(429)
  @generic
  rateLimited: "rate_limited",

  /** As many batches of history (`backfill: true`) of the Workspace are running as may at once, one by
   * default: nothing of the request was recorded. Send it again after `Retry-After`, and send batches of
   * history one after another */
  @status(429)
  backfillInProgress: "backfill_in_progress",

  /** The server failed on a request that was right; the log has the cause, the answer none */
  @status(500)
  @generic
  internalError: "internal_error",

  /** The server cannot answer now (a database that restarts); the request may be sent again */
  @status(503)
  @generic
  unavailable: "unavailable",

  /** the server did not get to this item in time; send it again */
  @status(503)
  notProcessed: "not_processed",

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

  // Why an answer needs more than its status says: the codes a client branches on.

  /** The Workspace requires a Second factor, the User has none and their grace
   * period is over (ADR 0020); enrolling one lifts the block */
  secondFactorRequired: "second_factor_required",

  /** The User's email is not proven yet (ADR 0030): login is refused until the
   * link sent to the address is followed */
  emailVerificationRequired: "email_verification_required",

  /** A Staff operation requires a TOTP confirmation within the previous five minutes. */
  staffTOTPReconfirmationRequired: "staff_totp_reconfirmation_required",

  /** The caller's Role in the Workspace lacks the Permission the operation needs
   * (ADR 0061); another Role in the Workspace may perform it */
  permissionRequired: "permission_required",

  /** The Instance's sign-up is closed (ADR 0237): a password Sign-up is refused for every address
   * alike, whether or not it has an account, and the message points to an Invitation or a
   * Sign-in provider. A Staff member opens it in the console */
  @status(403)
  signupClosed: "signup_closed",

  /** The bot check of a guarded request failed (ADR 0237): its Turnstile token is missing, refused,
   * spent, or was solved for another request or another host. Nothing was done; the client renders
   * the check again and sends the request with the new token */
  @status(400)
  botCheckFailed: "bot_check_failed",

  /** The bot check could not be made (ADR 0237): Cloudflare did not answer in time or failed. The
   * request is refused rather than let through, nothing was done; `Retry-After` says when to try again */
  @status(503)
  botCheckUnavailable: "bot_check_unavailable",

  /** A development server's database has not run the migrations this build needs
   * (ADR 0033); `POST /ui/schema/migrations` runs them. A production Instance never
   * sends it: its start guard refuses to start instead */
  migrationsPending: "migrations_pending",

  /** The edit names a `revision` of the resource that is no longer the stored one (ADR 0119):
   * someone changed the resource since it was read. Nothing was written; the client reads the
   * resource again and decides */
  @status(412)
  @generic
  revisionChanged: "revision_changed",

  /** The operation changes a resource only on the Revision the client read, and the request has no
   * `If-Match` (ADR 0222): nothing was written. Read the resource, send its `ETag` as `If-Match` */
  @status(428)
  preconditionRequired: "precondition_required",

  /** The `Idempotency-Key` was used by an earlier request with another body or another operation
   * (ADR 0222): a key stands for one request. Nothing was done; send the request again under a new
   * key */
  @status(422)
  idempotencyKeyReused: "idempotency_key_reused",

  /** The first request that carried this `Idempotency-Key` has not finished (ADR 0222): wait and
   * send the same request again, which answers what the first one answered */
  @status(409)
  idempotencyKeyInUse: "idempotency_key_in_use",

  /** The `Sphericon-Version` header names a version the API does not have, or the credential pins one
   * it no longer serves (ADR 0222). Nothing was done; send a version of `ApiVersion`, or, when the
   * credential's own is retired, make a new credential. `servedVersions` lists them. A 400 */
  @status(400)
  unknownApiVersion: "unknown_api_version",

  /** The Workspace has no postal address, which every marketing email carries in its footer (ADR
   * 0156): Schedule and Send of an email Broadcast and Publish of an Automation with an email send
   * step are refused until a person sets one in the Workspace settings */
  postalAddressRequired: "postal_address_required",

  /** A Workspace of a `saas` Instance that does not require confirmed opt-in has no Consent
   * statement (ADR 0268): Schedule and Send of an email Broadcast and Publish and Activate of an
   * Automation with an email send step are refused until an Owner or Admin states, in the
   * Workspace settings, that the people on the list agreed to receive its marketing */
  consentStatementRequired: "consent_statement_required",

  /** The local time of a Local-time schedule has already come in UTC+14, the first time zone to
   * reach it (ADR 0157): Schedule is refused, so no zone is sent late or skipped, and the broadcast
   * stays as it was. The detail names the earliest date the time of day can still take */
  @status(409)
  localTimePassed: "local_time_passed",

  /** A send step of the Automation sends from a From on no verified Sending domain (ADR 0233): the
   * From is its Integration's, since a step has none of its own, and Publish is refused until a
   * person verifies the domain in Domains. The detail names the Integration and its From. A step
   * through a Test inbox is never refused */
  unverifiedFrom: "unverified_from",

  workspaceSuspendedInOrganization: "workspace_suspended_in_organization",

  /** The bootstrap token has already minted its API token: it works once, and further tokens are
   * created in the console by an Owner or Admin (ADR 0373) */
  bootstrapTokenSpent: "bootstrap_token_spent",

  /** The Workspace has no confirmation email set up (ADR 0013): confirmed opt-in cannot be turned
   * on, and no confirmation email requested, until a person sets its From in the Workspace
   * settings */
  confirmationEmailRequired: "confirmation_email_required",

  /** The opt-out the customer's server asked to lift was not recorded by an API token (ADR 0270): a
   * person stopped by a link, at their mailbox provider or in a Channel, or a Member recorded or
   * imported it. Only the person lifts such a refusal. Nothing was lifted; the problem's `via` says
   * how the person stopped, so the customer's page can say how to come back */
  @status(409)
  unsubscribeNotLiftable: "unsubscribe_not_liftable",

  /** The Instance has no storage for uploaded pictures (ADR 0078): its operator has not set
   * `SPHERICON_BLOB_URL`. Nothing was stored; a picture can still be inserted by its URL */
  imageStorageNotConfigured: "image_storage_not_configured",

  /** The topic of an automation is fixed once a marketing message of it was sent (ADR 0276): moving
   * it to another topic, or removing it, would bring its mail back to a person who left the first,
   * and only the person lifts a refusal. Nothing was written; a new automation is the way to give
   * the mail another topic */
  @status(409)
  topicFixed: "topic_fixed",

  /** The topic of an automation is archived (ADR 0276), so the automation can be neither published
   * nor made active: an archived topic takes no new sender. Nothing was written; unarchive the topic
   * or give the automation another one */
  @status(409)
  topicArchived: "topic_archived",

  /** The Webhook endpoint is disabled (ADR 0345), so a kept delivery cannot be sent again to it.
   * Nothing was sent; enable the endpoint first */
  @status(409)
  webhookEndpointDisabled: "webhook_endpoint_disabled",
}

/**
 * The versions of the external API (ADR 0222), each the date it was released on, oldest first. The
 * last is the current one. A client names the version it speaks in the `Sphericon-Version` request
 * header, and a credential (an API token, an Agent connection) and a Webhook endpoint pin the
 * current one when they are created. A version is added here and nowhere else: the server and its
 * SDKs read it from this enum. It lives in the common contract because the `unknown_api_version`
 * refusal lists the served ones in `ProblemDetails.servedVersions`; only /api sends it.
 */
enum ApiVersion {
  `2026-12-10`: "2026-12-10",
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

  /** When the next request of the kind a 429 refused will be accepted; sent only by the Sign-up
   * address wait of a verification mail request (ADR 0223) */
  nextRequestAt?: Timestamp;

  /** How the person stopped, sent by `unsubscribe_not_liftable`: the `via` of the opt-out that stands, a value of `OptOutVia` of the consent contracts */
  via?: string;

  /** Why a 500 happened, sent only by a development server (`SPHERICON_ENV=development`) */
  debug?: ProblemDebug;

  /** A removal refused because live work still uses the row (a 409, ADR 0049): the rows that
   * use it, never empty */
  usedBy?: UsedBy[];

  /** A refused User deletion (ADR 0050): the live Workspaces the User is the only Owner of, each
   * handed over or deleted first; empty when the refusal is another rule's */
  workspaces?: SoleOwnedWorkspace[];

  /** The versions of the API this instance serves, oldest first, sent only by `unknown_api_version`
   * (ADR 0222): what the client can name in `Sphericon-Version` instead */
  servedVersions?: ApiVersion[];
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
 * The rate limit of the token a response answers, in the headers of the IETF draft (ADR 0222): every
 * success response of /api spreads them. The rate-limit middleware writes them before the handler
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

/**
 * The header of an answer that is a repeat (ADR 0222): a request that carried an `Idempotency-Key`
 * the server has already answered gets the stored answer again, success or refusal, and this
 * header says so. Only the operations that take the key can answer it; no other answer carries it.
 */
model IdempotentReplayHeader {
  /** `true` when this answer is the stored one of an earlier request with the same `Idempotency-Key`,
   * sent again without doing the work twice; absent on a first answer */
  @header("Idempotent-Replayed") idempotentReplayed?: boolean;
}

/** A Workspace the User is the only Owner of, which blocks User deletion */
model SoleOwnedWorkspace {
  /** The Workspace id */
  id: EntityId;

  /** Display name */
  name: string;
}

/** A row that uses the one a removal was refused for: what a client shows to say what to
 * change first */
model UsedBy {
  /** What kind of row it is */
  kind: UsedByKind;

  /** Its id */
  id: EntityId;

  /** Its name */
  name: string;

  /** How many rows the entry stands for; absent means one. An `enrollment` entry names the
   * Automation (id, name) and counts its active Enrollments. */
  count?: int32;
}
