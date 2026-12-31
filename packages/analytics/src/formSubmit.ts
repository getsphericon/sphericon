import { FillMillisecondsMin } from './bounds.gen.ts'
import { formClient } from './formClient.ts'
import type { FormDisplayContext, FormSubmitter } from './formDisplay.ts'
import type { FormStep } from './formDocument.ts'
import type {
  FormProof,
  FormResponseContext,
  FormSubmitInput,
  SiteOnsiteFormDevice,
} from './generated/forms/models.ts'

// How long a submit waits for the configuration that confirms the grant it was made under.
const CONFIRMATION_WAIT_MS = 5000

type SubmitConsent = Pick<FormDisplayContext, 'granted' | 'submitterOfNow' | 'whenConfirmed'>

export interface LiveFormSubmission {
  origin: string
  key: string
  id: string
  version: string
  device?: SiteOnsiteFormDevice
  /** Reads the context of the moment it is called at, once its visit is counted. */
  contextOfNow?: () => () => FormResponseContext
  consent?: SubmitConsent
  onComplete?: () => void
  onClick?: (step: FormStep) => void
  /** The Workspace's switch at the moment it is called: whether the success step shows its "check your
   * inbox" blocks. */
  requireVerifiedAddress: () => boolean
  preview?: false
}

export type FormSubmission =
  | LiveFormSubmission
  | { preview: true; requireVerifiedAddress: () => boolean }

export class FormClosedError extends Error {}

// The server refused the email as typed; the message says why, for the visitor to fix it.
export class FormEmailRefusedError extends Error {}

// The name of the honeypot's input (ADR 0315): one that tells a bot nothing and that no browser's
// autofill matches.
export const honeypotInput = 'sph-extra'

// What the form's fields hold, as the submit carries them; an empty honeypot is left out.
function answerFields(answers: FormData, reviewedEmail: string | undefined) {
  const email = answers.get('email')
  const firstName = answers.get('firstName')
  const honeypot = answers.get(honeypotInput)
  return {
    ...(answers.has('permission') && { permission: true }),
    ...(typeof email === 'string' && { email }),
    ...(reviewedEmail === email && { reviewedEmail }),
    ...(typeof firstName === 'string' && { firstName }),
    ...(typeof honeypot === 'string' && honeypot && { honeypot }),
  }
}

interface SolvedChallenge {
  submissionId: string
  proof: FormProof
  // By this browser's clock: when the challenge arrived, and until when its proof may be sent.
  receivedAt: number
  staleAt: number
}

async function solveFormChallenge(
  { origin, key, id, version }: LiveFormSubmission,
  submissionId: string,
): Promise<SolvedChallenge> {
  // Fetched beside the challenge; its failure is reported where it is awaited.
  const solver = import('./formSolver.ts')
  solver.catch(() => undefined)
  const response = await formClient(origin).formChallengeCreate({ key, id, version, submissionId })
  if (response.status !== 200) {
    throw new Error('Form challenge refused')
  }
  const receivedAt = Date.now()
  const { solveChallenge } = await solver
  const { parameters, signature, expiresIn } = response.data
  const challenge = { parameters, signature }
  const solution = await solveChallenge(challenge)
  if (!solution) {
    throw new Error('Form challenge could not be solved')
  }
  const { counter, derivedKey } = solution
  return {
    submissionId,
    proof: { challenge, solution: { counter, derivedKey } },
    receivedAt,
    // A minute early, for the submit to arrive in time.
    staleAt: receivedAt + expiresIn * 1000 - 60_000,
  }
}

// Whether a live configuration still grants what the submitter was granted. One being refreshed is
// waited for while the person looks at the page: a hidden page may be frozen or closed with the submit in it.
async function confirmed(
  { granted, whenConfirmed }: SubmitConsent,
  { withdrawn }: FormSubmitter,
): Promise<boolean> {
  if (!granted() && !withdrawn.aborted && !document.hidden) {
    await new Promise<void>((resolve) => {
      const proceed = () => resolve()
      whenConfirmed(proceed)
      withdrawn.addEventListener('abort', proceed)
      document.addEventListener('visibilitychange', proceed, { once: true })
      setTimeout(proceed, CONFIRMATION_WAIT_MS)
    })
  }
  return granted() && !withdrawn.aborted
}

// One filling of a displayed form: its ID and the solved challenge, asked for when the form is
// shown and kept for every try at submitting it.
export function createFilling(submission: LiveFormSubmission) {
  let shownAt = 0
  let submissionId: string | undefined
  let solved: Promise<SolvedChallenge> | undefined

  async function solve(): Promise<SolvedChallenge> {
    submissionId ??= crypto.randomUUID()
    solved = solveFormChallenge(submission, submissionId)
    return solved
  }

  // The server times the filling from the challenge's issue and takes a submit sent too soon after
  // it for a bot's (ADR 0315). So a challenge that came late ages before the submit is sent, up to
  // the time the form has been shown: somebody quicker than the minimum is not held back to pass it.
  async function prove(): Promise<SolvedChallenge> {
    const shownFor = Date.now() - shownAt
    let held = await solved?.catch(() => undefined)
    if (!held || Date.now() >= held.staleAt) {
      held = await solve()
    }
    const wait = held.receivedAt + Math.min(shownFor, FillMillisecondsMin) - Date.now()
    if (wait > 0) {
      await new Promise<void>((resolve) => {
        setTimeout(resolve, wait)
      })
    }
    return held
  }

  return {
    // A failure is left for the submit, which asks again.
    async show(): Promise<void> {
      shownAt = Date.now()
      await solve().catch(() => undefined)
    },
    async submit({
      answers,
      reviewedEmail,
    }: {
      answers: FormData
      reviewedEmail: string | undefined
    }): Promise<{ suggestedEmail: string } | undefined> {
      const { origin, key, id, version, device, consent, contextOfNow } = submission
      const submitter = consent?.submitterOfNow()
      const context = contextOfNow?.()
      // The proof is good for another minute at least, so it outlives the wait for the configuration.
      const { submissionId: filled, proof } = await prove()
      const permitted = consent && submitter && (await confirmed(consent, submitter))
      const body: FormSubmitInput = {
        key,
        id,
        version,
        submissionId: filled,
        proof,
        ...(permitted && {
          visitorId: submitter.visitorId,
          ...(context && { context: context() }),
        }),
        ...(device && { device }),
        ...answerFields(answers, reviewedEmail),
      }
      const response = await formClient(origin).formSubmissionCreate(body, {
        // A page that is going takes any other request with it.
        keepalive: document.hidden,
      })
      if (response.status === 410) {
        throw new FormClosedError()
      }
      if (response.status === 400) {
        const refusal = response.data.errors?.find((error) => error.pointer === '/email')
        if (refusal) {
          throw new FormEmailRefusedError(refusal.detail)
        }
        // The server refused the proof or what it was sent with: the next try takes a new challenge.
        solved = undefined
      }
      if (response.status !== 200) {
        throw new Error('Form submission refused')
      }
      const { outcome, suggestedEmail } = response.data
      return outcome === 'emailSuggestion' && suggestedEmail ? { suggestedEmail } : undefined
    },
  }
}

export type Filling = ReturnType<typeof createFilling>
