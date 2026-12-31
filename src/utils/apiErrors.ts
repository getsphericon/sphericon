import { groupBy, mapValues } from 'es-toolkit'

import { SiteError as zSiteError } from '../generated/site-orval/forms.ts'
import { SiteErrorCode } from '../generated/site-orval/models.ts'
import type { SiteReviewRefusal, SiteError } from '../generated/site-orval/models.ts'
import { ProblemDetails as zStaffProblem } from '../generated/staff-orval/forms.ts'

function httpStatus(error: unknown) {
  if (error instanceof Error && 'status' in error && typeof error.status === 'number') {
    return error.status
  }
  return undefined
}

function responseBody(error: unknown) {
  return error instanceof Error && 'info' in error ? error.info : undefined
}

// A refused request carries its HTTP status and the parsed body; a refusal without a status (a
// review's, refusedAtFields) is the body itself.
export function getSiteError(error: unknown) {
  const status = httpStatus(error)
  const parsed = zSiteError.safeParse(status === undefined ? error : responseBody(error))
  return parsed.success ? { ...parsed.data, status } : undefined
}

export function getStaffProblem(error: unknown) {
  const parsed = zStaffProblem.safeParse(responseBody(error))
  return parsed.success
    ? { ...parsed.data, status: httpStatus(error) ?? parsed.data.status }
    : undefined
}

// Match the HTTP status recorded by a generated client, including on an unreadable response body.
export function hasErrorStatus(error: unknown, statuses: readonly number[]) {
  return statuses.includes(httpStatus(error) ?? 0)
}

export function isForbiddenError(error: unknown) {
  return hasErrorStatus(error, [403])
}

// Match a distinction used by a Site recovery flow.
function hasSiteCode(error: unknown, status: number, code: SiteErrorCode) {
  const problem = getSiteError(error)
  return problem?.status === status && problem.code === code
}

// An invalid reference describes a link or pending sign-up that cannot be used.
export function isInvalidReferenceError(error: unknown) {
  return hasSiteCode(error, 400, SiteErrorCode.invalid_reference)
}

// A 410 describes a mailed link that aged out and can be requested again (ADRs 0013, 0229).
export function isGoneError(error: unknown) {
  return hasErrorStatus(error, [410])
}

// A 403 problem with code second_factor_required: the Workspace requires a Second
// factor and the User's grace is over (ADR 0020). Any request to that Workspace
// answers it until the User enrolls one.
export function isSecondFactorRequiredError(error: unknown) {
  return hasSiteCode(error, 403, SiteErrorCode.second_factor_required)
}

// A 403 with code permission_required: the User's Role lacks a Permission the operation needs (ADR
// 0061). A 403 for another reason, such as a wrong password or a proof of identity that ran out,
// carries no such code.
export function isPermissionRequiredError(error: unknown) {
  return hasSiteCode(error, 403, SiteErrorCode.permission_required)
}

// A 503 problem with code migrations_pending: a development server's database has not run the
// migrations its build needs (ADR 0033), and the error page offers to run them.
export function isMigrationsPendingError(error: unknown) {
  return hasSiteCode(error, 503, SiteErrorCode.migrations_pending)
}

// The frontend and the Staff console use HTTP 429 for a rate limit (ADR 0025).
export function isRateLimitedError(error: unknown) {
  return hasErrorStatus(error, [429])
}

// How long a 429 asks the caller to wait (`retryAfter`, the body twin of the Retry-After
// header), as a whole count of one unit: minutes (rounded up) from a minute on, seconds below.
// Undefined when the error is not a 429 or carries no wait. Screens pick their own localized
// sentence from it.
export function getRateLimitWait(error: unknown) {
  const problem = getSiteError(error) ?? getStaffProblem(error)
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
  const staff = getStaffProblem(error)
  return staff?.detail ?? staff?.title
}

// Turn a successful Broadcast review's refusals into the validation result used by the form.
export function refusedAtFields(refusals: readonly SiteReviewRefusal[]) {
  const fields = Object.fromEntries(
    refusals.flatMap(({ field, message }) => (field ? [[field, message]] : [])),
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
  const staff = getStaffProblem(error)
  if (staff?.status !== undefined) {
    return staff.title ? `${staff.status} ${staff.title}` : String(staff.status)
  }
  const status = httpStatus(error)
  return status === undefined ? undefined : String(status)
}

// The diagnostic block a development instance can send on the Staff surface.
export function getProblemDebug(error: unknown) {
  return getStaffProblem(error)?.debug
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

// The Organizations a refused User deletion named (the `organizations` member of its 400, ADR
// 0411): the ones the User is the last Organization Owner of. Undefined when the error is not such
// a refusal.
export function getSoleOwnedOrganizations(error: unknown) {
  const problem = getSiteError(error)
  if (problem?.status !== 400 || !problem.organizations?.length) {
    return undefined
  }
  return problem.organizations
}

// Read the field messages as the Site sends them.
export function getSiteFieldErrors(error: unknown) {
  const fields = getSiteError(error)?.fields
  return fields && Object.keys(fields).length > 0 ? fields : undefined
}

// Staff Problem Details identifies fields with JSON Pointers.
export function getStaffFieldErrors(error: unknown) {
  const listed = getStaffProblem(error)?.errors
  if (listed === undefined || listed.length === 0) {
    return undefined
  }
  return mapValues(
    groupBy(listed, ({ pointer }) => fieldNameOf(pointer)),
    (problems) => problems.map(({ detail }) => detail),
  )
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
  return hasSiteCode(error, 409, SiteErrorCode.postal_address_required)
}

// A 409 problem with code consent_statement_required: marketing email was not armed because the
// Workspace has not stated that its list consented (ADR 0268); the refusal points the person to the
// setting.
export function isConsentStatementRequiredError(error: unknown) {
  return hasSiteCode(error, 409, SiteErrorCode.consent_statement_required)
}

// A 409 problem with code confirmation_email_required: a form that asks for an email needs the
// Workspace's confirmation email while marketing email goes only to a Verified address (ADR 0428); the
// refusal points the person to the setting.
export function isConfirmationEmailRequiredError(error: unknown) {
  return hasSiteCode(error, 409, SiteErrorCode.confirmation_email_required)
}

// A 409 problem with code local_time_passed: the local time of a Local-time schedule has already come
// in the first time zone to reach it (ADR 0157); its detail names the earliest date it can still take.
export function isLocalTimePassedError(error: unknown) {
  return hasSiteCode(error, 409, SiteErrorCode.local_time_passed)
}

// A 409 problem with code unverified_from: a send step sends from a From on no verified Sending
// domain (ADR 0233); the refusal points the person to Domains.
export function isUnverifiedFromError(error: unknown) {
  return hasSiteCode(error, 409, SiteErrorCode.unverified_from)
}
