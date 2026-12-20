import type { FormStep } from './formDocument.ts'
import { formChallengeCreatePath, formSubmissionCreatePath } from './generated/forms/paths.gen.ts'
import type {
  FormChallenge,
  FormSubmission as FormSubmissionResult,
  FormResponseContext,
  FormSubmitInput,
  ProblemDetails,
  SiteOnsiteFormDevice,
} from './generated/forms/types.gen.ts'

interface LiveFormSubmission {
  origin: string
  key: string
  id: string
  version: string
  device?: SiteOnsiteFormDevice
  getResponseContext?: () => FormResponseContext
  getVisitorId?: () => string | undefined
  onComplete?: () => void
  onClick?: (step: FormStep) => void
  preview?: false
}

export type FormSubmission = LiveFormSubmission | { preview: true }

export class FormClosedError extends Error {}

// The server refused the email as typed; the message says why, for the visitor to fix it.
export class FormEmailRefusedError extends Error {}

const requestOptions = { credentials: 'omit', referrerPolicy: 'no-referrer' } as const

export async function submitForm(
  { origin, key, id, version, device, getVisitorId, getResponseContext }: LiveFormSubmission,
  submissionId: string,
  { answers, reviewedEmail }: { answers: FormData; reviewedEmail: string | undefined },
): Promise<{ suggestedEmail: string } | undefined> {
  const challengeURL = new URL(formChallengeCreatePath, origin)
  challengeURL.search = new URLSearchParams({ key, id, version, submissionId }).toString()
  const challengeResponse = await fetch(challengeURL, requestOptions)
  if (!challengeResponse.ok) {
    throw new Error('Form challenge refused')
  }
  const challenge: FormChallenge = await challengeResponse.json()
  const { solveChallenge } = await import('altcha-lib/v1')
  const { algorithm, salt, challenge: hash, signature, maxNumber } = challenge
  const solution = await solveChallenge(hash, salt, algorithm, maxNumber).promise
  if (!solution) {
    throw new Error('Form challenge could not be solved')
  }
  const proof = { algorithm, salt, challenge: hash, signature, number: solution.number }
  const visitorId = getVisitorId?.()
  const context = visitorId ? getResponseContext?.() : undefined
  const email = answers.get('email')
  const firstName = answers.get('firstName')
  const body: FormSubmitInput = {
    key,
    id,
    version,
    submissionId,
    proof,
    ...(answers.has('permission') && { permission: true }),
    ...(visitorId && { visitorId }),
    ...(device && { device }),
    ...(context && { context }),
    ...(typeof email === 'string' && { email }),
    ...(reviewedEmail === email && { reviewedEmail }),
    ...(typeof firstName === 'string' && { firstName }),
  }
  const response = await fetch(new URL(formSubmissionCreatePath, origin), {
    ...requestOptions,
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  if (response.status === 410) {
    throw new FormClosedError('This form is no longer accepting submissions.')
  }
  if (response.status === 400) {
    const problem: ProblemDetails = await response.json()
    const refusal = problem.errors?.find((error) => error.pointer === '/email')
    if (refusal) {
      throw new FormEmailRefusedError(refusal.detail)
    }
  }
  if (response.status !== 200) {
    throw new Error('Form submission refused')
  }
  const { outcome, suggestedEmail }: FormSubmissionResult = await response.json()
  return outcome === 'emailSuggestion' && suggestedEmail ? { suggestedEmail } : undefined
}
