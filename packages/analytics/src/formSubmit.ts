import { formClient } from './formClient.ts'
import type { FormStep } from './formDocument.ts'
import type {
  FormResponseContext,
  FormSubmitInput,
  SiteOnsiteFormDevice,
} from './generated/forms/models.ts'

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

// What the form's fields hold, as the submit carries them; an empty honeypot is left out.
function answerFields(answers: FormData, reviewedEmail: string | undefined) {
  const email = answers.get('email')
  const firstName = answers.get('firstName')
  const honeypot = answers.get('honeypot')
  return {
    ...(answers.has('permission') && { permission: true }),
    ...(typeof email === 'string' && { email }),
    ...(reviewedEmail === email && { reviewedEmail }),
    ...(typeof firstName === 'string' && { firstName }),
    ...(typeof honeypot === 'string' && honeypot && { honeypot }),
  }
}

export async function submitForm(
  { origin, key, id, version, device, getVisitorId, getResponseContext }: LiveFormSubmission,
  submissionId: string,
  { answers, reviewedEmail }: { answers: FormData; reviewedEmail: string | undefined },
): Promise<{ suggestedEmail: string } | undefined> {
  const client = formClient(origin)
  const challenge = await client.formChallengeCreate({ key, id, version, submissionId })
  if (challenge.status !== 200) {
    throw new Error('Form challenge refused')
  }
  const { solveChallenge } = await import('altcha-lib/v1')
  const { algorithm, salt, challenge: hash, signature, maxNumber } = challenge.data
  const solution = await solveChallenge(hash, salt, algorithm, maxNumber).promise
  if (!solution) {
    throw new Error('Form challenge could not be solved')
  }
  const proof = { algorithm, salt, challenge: hash, signature, number: solution.number }
  const visitorId = getVisitorId?.()
  const context = visitorId ? getResponseContext?.() : undefined
  const body: FormSubmitInput = {
    key,
    id,
    version,
    submissionId,
    proof,
    ...(visitorId && { visitorId }),
    ...(device && { device }),
    ...(context && { context }),
    ...answerFields(answers, reviewedEmail),
  }
  const response = await client.formSubmissionCreate(body)
  if (response.status === 410) {
    throw new FormClosedError('This form is no longer accepting submissions.')
  }
  if (response.status === 400) {
    const refusal = response.data.errors?.find((error) => error.pointer === '/email')
    if (refusal) {
      throw new FormEmailRefusedError(refusal.detail)
    }
  }
  if (response.status !== 200) {
    throw new Error('Form submission refused')
  }
  const { outcome, suggestedEmail } = response.data
  return outcome === 'emailSuggestion' && suggestedEmail ? { suggestedEmail } : undefined
}
