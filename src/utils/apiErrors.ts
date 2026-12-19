import { ProblemCode } from '../generated/site/types.gen.ts'
import type { ProblemDetails, ReviewRefusal } from '../generated/site/types.gen.ts'
import { zProblemDetails } from '../generated/site/zod.gen.ts'

// What a failed call of the generated client rejects with: a problem body (RFC 7807) as the
// contract describes it. Anything else (a network failure, a page that threw) is not one.
export type ApiErrorLike = ProblemDetails

function asProblem(error: unknown): ProblemDetails | undefined {
  const parsed = zProblemDetails.safeParse(error)
  return parsed.success ? parsed.data : undefined
}

// A 403 problem+json body carries `status: 403` (RFC 7807); the backend answers
// it for role-gated actions a plain member is not allowed to perform.
// Whether the error is a problem body answering one of the given HTTP statuses.
export function hasErrorStatus(error: unknown, statuses: readonly number[]) {
  return statuses.includes(asProblem(error)?.status ?? 0)
}

export function isForbiddenError(error: unknown) {
  return asProblem(error)?.status === 403
}

// Whether the error is a problem answering the status with the code.
function isProblem(error: unknown, status: number, code: ProblemCode) {
  const problem = asProblem(error)
  return problem?.status === status && problem.code === code
}

export function isIdempotencyKeyReusedError(error: unknown) {
  return isProblem(error, 422, ProblemCode.IDEMPOTENCY_KEY_REUSED)
}

// A 400 problem with code invalid_reference: a reference the request carries does not stand (a
// mailed link that is forged, expired or spent, a pending sign-up that is gone), unlike an input a
// rule refused, which is a 400 with another code and its fields in `errors` (ADR 0222).
export function isInvalidReferenceError(error: unknown) {
  return isProblem(error, 400, ProblemCode.INVALID_REFERENCE)
}

// A 410 problem with code gone: a mailed link that only aged out, which its page offers to replace
// (ADRs 0013, 0229), unlike one that is forged or spent (invalid_reference).
export function isGoneError(error: unknown) {
  return isProblem(error, 410, ProblemCode.GONE)
}

// A 403 problem with code second_factor_required: the Workspace requires a Second
// factor and the User's grace is over (ADR 0020). Any request to that Workspace
// answers it until the User enrolls one.
export function isSecondFactorRequiredError(error: unknown) {
  return isProblem(error, 403, ProblemCode.SECOND_FACTOR_REQUIRED)
}

// A 403 problem with code email_verification_required: login refused an Unverified
// User until the emailed link is followed (ADR 0030).
export function isEmailVerificationRequiredError(error: unknown) {
  return isProblem(error, 403, ProblemCode.EMAIL_VERIFICATION_REQUIRED)
}

// A 503 problem with code migrations_pending: a development server's database has not run the
// migrations its build needs (ADR 0033), and the error page offers to run them.
export function isMigrationsPendingError(error: unknown) {
  return isProblem(error, 503, ProblemCode.MIGRATIONS_PENDING)
}

// A 429 problem body carries `status: 429` (RFC 7807): a rate limit was hit
// (ADR 0025). The generated client types it, so callers branch on the status, not
// on the English detail.
export function isRateLimitedError(error: unknown) {
  return asProblem(error)?.status === 429
}

// How long a 429 asks the caller to wait (`retryAfter`, the body twin of the Retry-After
// header), as a whole count of one unit: minutes (rounded up) from a minute on, seconds below.
// Undefined when the error is not a 429 or carries no wait. Screens pick their own localized
// sentence from it.
export function getRateLimitWait(error: unknown) {
  const problem = asProblem(error)
  const seconds = problem?.retryAfter
  if (problem?.status !== 429 || seconds === undefined || seconds <= 0) {
    return undefined
  }
  return seconds >= 60
    ? ({ unit: 'minutes', count: Math.ceil(seconds / 60) } as const)
    : ({ unit: 'seconds', count: seconds } as const)
}

// What the problem body itself says went wrong, or undefined for an error that carries no
// message, such as a network failure.
export function getProblemMessage(error: unknown) {
  const problem = asProblem(error)
  return problem?.detail ?? problem?.title
}

// The refusals a Broadcast's review lists at a field (ADR 0272), as the error the refused write would
// have been: a 400 problem listing each field in `errors`, so a form places them as it places the
// refusal of a Save (src/forms/refusals.ts). The review answers 200, so nothing else raises them.
export function refusedAtFields(refusals: readonly ReviewRefusal[]) {
  const problem: ProblemDetails = {
    code: ProblemCode.INVALID_REQUEST,
    status: 400,
    errors: refusals.map((r) => ({ pointer: r.field ?? '', code: r.code, detail: r.message })),
  }
  return Object.assign(new Error(problem.errors?.[0]?.detail ?? ''), problem)
}

export function getApiErrorMessage(error: unknown, fallback: string) {
  return getProblemMessage(error) ?? fallback
}

// The status line of a problem body ("502 Bad Gateway"), or undefined for an error that is not
// one, such as a page that threw while rendering.
export function getProblemStatusLine(error: unknown) {
  const problem = asProblem(error)
  if (problem?.status === undefined) {
    return undefined
  }
  return problem.title ? `${problem.status} ${problem.title}` : String(problem.status)
}

// What a development server adds to a 500 (the `debug` member of the problem): the error, the
// stack of a panic and the request. A production Instance never sends it.
export function getProblemDebug(error: unknown) {
  return asProblem(error)?.debug
}

// The rows that use the one a refused removal named (the `usedBy` member of a 409, ADR 0049),
// or undefined when the error is not such a refusal.
export function getUsedBy(error: unknown) {
  const problem = asProblem(error)
  if (problem?.status !== 409 || !problem.usedBy?.length) {
    return undefined
  }
  return problem.usedBy
}

// The Workspaces a refused User deletion named (the `workspaces` member of its 400, ADR 0050):
// the ones the User is the only Owner of. Undefined when the error is not such a refusal.
export function getSoleOwnedWorkspaces(error: unknown) {
  const problem = asProblem(error)
  if (problem?.status !== 400 || !problem.workspaces?.length) {
    return undefined
  }
  return problem.workspaces
}

// Every message a problem lists, by field (its `errors` member, a list of `{ pointer, code,
// detail }`, ADR 0222); undefined when it lists none. A 400 lists the inputs a rule refused, a 409
// the field whose value the subject's state refuses (a taken key, ADR 0106). The keys are the
// field's name as a TanStack form writes it, an index in brackets (`entries[1].name`, ADR 0205): the
// server's JSON Pointer (`/entries/1/name`) read back.
export function getProblemFieldErrors(error: unknown) {
  const listed = asProblem(error)?.errors
  if (listed === undefined || listed.length === 0) {
    return undefined
  }
  const byField: Record<string, string[]> = {}
  for (const { pointer, detail } of listed) {
    const name = fieldNameOf(pointer)
    byField[name] = [...(byField[name] ?? []), detail]
  }
  return byField
}

// The form's name of the field a JSON Pointer (RFC 6901) points at: `/entries/1/name` is
// `entries[1].name`. The body itself ('') has no field.
function fieldNameOf(pointer: string) {
  return fieldNameOfPath(
    pointer
      .split('/')
      .slice(1)
      .map((raw) => raw.replaceAll('~1', '/').replaceAll('~0', '~')),
  )
}

// The form's name of the field at a path of keys: `['entries', '1', 'name']` is `entries[1].name`.
// An all-digit key is an array index.
export function fieldNameOfPath(keys: readonly string[]) {
  let name = ''
  for (const key of keys) {
    if (/^\d+$/.test(key)) {
      name += `[${key}]`
    } else {
      name += name === '' ? key : `.${key}`
    }
  }
  return name
}

// A 409 problem with code postal_address_required: marketing email was not armed because the
// Workspace has no postal address (ADR 0156); the refusal points the person to the setting.
export function isPostalAddressRequiredError(error: unknown) {
  return isProblem(error, 409, ProblemCode.POSTAL_ADDRESS_REQUIRED)
}

// A 409 problem with code consent_statement_required: marketing email was not armed because the
// Workspace has not stated that its list consented (ADR 0268); the refusal points the person to the
// setting.
export function isConsentStatementRequiredError(error: unknown) {
  return isProblem(error, 409, ProblemCode.CONSENT_STATEMENT_REQUIRED)
}

// A 409 problem with code local_time_passed: the local time of a Local-time schedule has already come
// in the first time zone to reach it (ADR 0157); its detail names the earliest date it can still take.
export function isLocalTimePassedError(error: unknown) {
  return isProblem(error, 409, ProblemCode.LOCAL_TIME_PASSED)
}

// A 409 problem with code unverified_from: a send step sends from a From on no verified Sending
// domain (ADR 0233); the refusal points the person to Domains.
export function isUnverifiedFromError(error: unknown) {
  return isProblem(error, 409, ProblemCode.UNVERIFIED_FROM)
}
