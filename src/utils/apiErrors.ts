import { z } from 'zod'

import { SiteErrorCode } from '../generated/site/types.gen.ts'
import type { ReviewRefusal, SiteError } from '../generated/site/types.gen.ts'
import { zSiteError } from '../generated/site/zod.gen.ts'
import type { ProblemDetails as StaffProblem } from '../generated/staff/types.gen.ts'
import { zProblemDetails } from '../generated/staff/zod.gen.ts'

// The Site client appends the HTTP status to the parsed body in memory.
export type ApiErrorLike = SiteError | StaffProblem

const zSiteFailure = zSiteError.extend({ status: z.number().optional() })

export function getSiteError(error: unknown) {
  const parsed = zSiteFailure.safeParse(error)
  return parsed.success ? parsed.data : undefined
}

function asStaffProblem(error: unknown) {
  const parsed = zProblemDetails.safeParse(error)
  return parsed.success ? parsed.data : undefined
}

export function hasStaffErrorStatus(error: unknown, statuses: readonly number[]) {
  return statuses.includes(asStaffProblem(error)?.status ?? 0)
}

// Match the HTTP status recorded by the Site client.
export function hasErrorStatus(error: unknown, statuses: readonly number[]) {
  return statuses.includes(getSiteError(error)?.status ?? 0)
}

export function isForbiddenError(error: unknown) {
  return getSiteError(error)?.status === 403
}

// Whether the error is a problem answering the status with the code.
function isProblem(error: unknown, status: number, code: SiteErrorCode) {
  const problem = getSiteError(error)
  return problem?.status === status && problem.code === code
}

// A 400 problem with code invalid_reference: a reference the request carries does not stand (a
// mailed link that is forged, expired or spent, a pending sign-up that is gone), unlike an input a
// rule refused, which is a 400 with another code and its fields in `errors` (ADR 0222).
export function isInvalidReferenceError(error: unknown) {
  return isProblem(error, 400, SiteErrorCode.INVALID_REFERENCE)
}

// A 410 problem with code gone: a mailed link that only aged out, which its page offers to replace
// (ADRs 0013, 0229), unlike one that is forged or spent (invalid_reference).
export function isGoneError(error: unknown) {
  return hasErrorStatus(error, [410])
}

// A 403 problem with code second_factor_required: the Workspace requires a Second
// factor and the User's grace is over (ADR 0020). Any request to that Workspace
// answers it until the User enrolls one.
export function isSecondFactorRequiredError(error: unknown) {
  return isProblem(error, 403, SiteErrorCode.SECOND_FACTOR_REQUIRED)
}

// A 403 problem with code email_verification_required: login refused an Unverified
// User until the emailed link is followed (ADR 0030).
export function isEmailVerificationRequiredError(error: unknown) {
  return isProblem(error, 403, SiteErrorCode.EMAIL_VERIFICATION_REQUIRED)
}

// A 503 problem with code migrations_pending: a development server's database has not run the
// migrations its build needs (ADR 0033), and the error page offers to run them.
export function isMigrationsPendingError(error: unknown) {
  return isProblem(error, 503, SiteErrorCode.MIGRATIONS_PENDING)
}

// A 429 problem body carries `status: 429` (RFC 7807): a rate limit was hit
// (ADR 0025). The generated client types it, so callers branch on the status, not
// on the English detail.
export function isRateLimitedError(error: unknown) {
  return hasErrorStatus(error, [429]) || hasStaffErrorStatus(error, [429])
}

// How long a 429 asks the caller to wait (`retryAfter`, the body twin of the Retry-After
// header), as a whole count of one unit: minutes (rounded up) from a minute on, seconds below.
// Undefined when the error is not a 429 or carries no wait. Screens pick their own localized
// sentence from it.
export function getRateLimitWait(error: unknown) {
  const problem = getSiteError(error) ?? asStaffProblem(error)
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
  const site = getSiteError(error)
  if (site) {
    return site.form
  }
  const staff = asStaffProblem(error)
  return staff?.detail ?? staff?.title
}

// The refusals a Broadcast's review lists at a field (ADR 0272), as the error the refused write would
// have been: a 400 problem listing each field in `errors`, so a form places them as it places the
// refusal of a Save (src/forms/refusals.ts). The review answers 200, so nothing else raises them.
export function refusedAtFields(refusals: readonly ReviewRefusal[]) {
  const fields = Object.fromEntries(
    refusals.flatMap(({ field, message }) => (field ? [[fieldNameOf(field), message]] : [])),
  )
  const form = refusals.find(({ field }) => !field)?.message
  return { fields, ...(form === undefined ? {} : { form }) } satisfies SiteError
}

export function getApiErrorMessage(error: unknown, fallback: string) {
  return getProblemMessage(error) ?? fallback
}

// The status line of a problem body ("502 Bad Gateway"), or undefined for an error that is not
// one, such as a page that threw while rendering.
export function getProblemStatusLine(error: unknown) {
  const site = getSiteError(error)
  if (site?.status !== undefined) {
    return String(site.status)
  }
  const staff = asStaffProblem(error)
  if (staff?.status !== undefined) {
    return staff.title ? `${staff.status} ${staff.title}` : String(staff.status)
  }
  return undefined
}

// What a development server adds to a 500 (the `debug` member of the problem): the error, the
// stack of a panic and the request. A production Instance never sends it.
export function getProblemDebug(error: unknown) {
  return asStaffProblem(error)?.debug
}

// The rows that use the one a refused removal named (the `usedBy` member of a 409, ADR 0049),
// or undefined when the error is not such a refusal.
export function getUsedBy(error: unknown) {
  const problem = getSiteError(error)
  if (problem?.status !== 409 || !problem.usedBy?.length) {
    return undefined
  }
  return problem.usedBy
}

// The Workspaces a refused User deletion named (the `workspaces` member of its 400, ADR 0050):
// the ones the User is the only Owner of. Undefined when the error is not such a refusal.
export function getSoleOwnedWorkspaces(error: unknown) {
  const problem = getSiteError(error)
  if (problem?.status !== 400 || !problem.workspaces?.length) {
    return undefined
  }
  return problem.workspaces
}

// Read Site field names as sent. The Staff console's Problem Details uses JSON Pointers.
export function getProblemFieldErrors(error: unknown) {
  const site = getSiteError(error)
  if (site) {
    const fields = Object.entries(site.fields)
    return fields.length === 0
      ? undefined
      : Object.fromEntries(fields.map(([name, detail]) => [name, [detail]]))
  }
  const listed = asStaffProblem(error)?.errors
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
  return isProblem(error, 409, SiteErrorCode.POSTAL_ADDRESS_REQUIRED)
}

// A 409 problem with code consent_statement_required: marketing email was not armed because the
// Workspace has not stated that its list consented (ADR 0268); the refusal points the person to the
// setting.
export function isConsentStatementRequiredError(error: unknown) {
  return isProblem(error, 409, SiteErrorCode.CONSENT_STATEMENT_REQUIRED)
}

// A 409 problem with code local_time_passed: the local time of a Local-time schedule has already come
// in the first time zone to reach it (ADR 0157); its detail names the earliest date it can still take.
export function isLocalTimePassedError(error: unknown) {
  return isProblem(error, 409, SiteErrorCode.LOCAL_TIME_PASSED)
}

// A 409 problem with code unverified_from: a send step sends from a From on no verified Sending
// domain (ADR 0233); the refusal points the person to Domains.
export function isUnverifiedFromError(error: unknown) {
  return isProblem(error, 409, SiteErrorCode.UNVERIFIED_FROM)
}
