import { formClient } from './formClient.ts'
import type { FormStep } from './formDocument.ts'
import type {
  FormProof,
  FormResponseContext,
  FormSubmitInput,
  SiteOnsiteFormDevice,
} from './generated/forms/models.ts'

export interface LiveFormSubmission {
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

// The server takes a submit sent sooner than this after its challenge was issued for a bot's
// (ADR 0315), so a challenge taken after the form was shown ages this long before it is sent.
const replacementAgeMs = 2000

interface SolvedChallenge {
  submissionId: string
  proof: FormProof
  // By this browser's clock: when the proof may be sent, and until when.
  readyAt: number
  staleAt: number
}

async function solveFormChallenge(
  { origin, key, id, version }: LiveFormSubmission,
  submissionId: string,
  age: number,
): Promise<SolvedChallenge> {
  const response = await formClient(origin).formChallengeCreate({ key, id, version, submissionId })
  if (response.status !== 200) {
    throw new Error('Form challenge refused')
  }
  const receivedAt = Date.now()
  const { solveChallenge } = await import('altcha-lib/v1')
  const { algorithm, salt, challenge, signature, maxNumber } = response.data
  const solution = await solveChallenge(challenge, salt, algorithm, maxNumber).promise
  if (!solution) {
    throw new Error('Form challenge could not be solved')
  }
  // The two times are the server's, so their difference holds whatever this browser's clock says.
  const signed = new URLSearchParams(salt.split('?')[1])
  const lifetime = Number(signed.get('expires')) * 1000 - Number(signed.get('issued'))
  return {
    submissionId,
    proof: { algorithm, salt, challenge, signature, number: solution.number },
    readyAt: receivedAt + age,
    // A minute early, for the submit to arrive in time.
    staleAt: receivedAt + lifetime - 60_000,
  }
}

// One filling of a displayed form: its ID and the solved challenge, asked for when the form is
// shown and kept for every try at submitting it.
export function createFilling(submission: LiveFormSubmission) {
  let submissionId: string | undefined
  let solved: Promise<SolvedChallenge> | undefined
  let asked = false

  async function solve(): Promise<SolvedChallenge> {
    submissionId ??= crypto.randomUUID()
    const age = asked ? replacementAgeMs : 0
    asked = true
    solved = solveFormChallenge(submission, submissionId, age)
    return solved
  }

  return {
    // A failure is left for the submit, which asks again.
    async show(): Promise<void> {
      await solve().catch(() => undefined)
    },
    async prove(): Promise<SolvedChallenge> {
      let held = await solved?.catch(() => undefined)
      if (!held || Date.now() >= held.staleAt) {
        held = await solve()
      }
      const wait = held.readyAt - Date.now()
      if (wait > 0) {
        await new Promise<void>((resolve) => {
          setTimeout(resolve, wait)
        })
      }
      return held
    },
    // The server refused the proof or what it was sent with: the next try takes a new challenge.
    discard(): void {
      solved = undefined
    },
  }
}

export type Filling = ReturnType<typeof createFilling>

export async function submitForm(
  { origin, key, id, version, device, getVisitorId, getResponseContext }: LiveFormSubmission,
  filling: Filling,
  { answers, reviewedEmail }: { answers: FormData; reviewedEmail: string | undefined },
): Promise<{ suggestedEmail: string } | undefined> {
  const client = formClient(origin)
  const { submissionId, proof } = await filling.prove()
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
    filling.discard()
  }
  if (response.status !== 200) {
    throw new Error('Form submission refused')
  }
  const { outcome, suggestedEmail } = response.data
  return outcome === 'emailSuggestion' && suggestedEmail ? { suggestedEmail } : undefined
}
