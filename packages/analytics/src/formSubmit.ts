import { formChallengeCreatePath, formSubmitCreatePath } from './generated/forms/paths.gen.ts'
import type { FormChallenge, FormSubmitInput } from './generated/forms/types.gen.ts'

export interface FormSubmission {
  origin: string
  key: string
  id: string
  version: string
  getVisitorId?: () => string | undefined
  onComplete?: () => void
  preview?: boolean
}

export class FormClosedError extends Error {}

const requestOptions = { credentials: 'omit', referrerPolicy: 'no-referrer' } as const

export async function submitForm(
  { origin, key, id, version, getVisitorId, preview }: FormSubmission,
  submissionId: string,
  answers: FormData,
): Promise<void> {
  if (preview) {
    return
  }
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
  const email = answers.get('email')
  const firstName = answers.get('firstName')
  const body: FormSubmitInput = {
    key,
    id,
    version,
    submissionId,
    proof,
    permission: answers.has('permission'),
    ...(visitorId && { visitorId }),
    ...(typeof email === 'string' && { email }),
    ...(typeof firstName === 'string' && { firstName }),
  }
  const response = await fetch(new URL(formSubmitCreatePath, origin), {
    ...requestOptions,
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  if (response.status === 410) {
    throw new FormClosedError('This form is no longer accepting submissions.')
  }
  if (response.status !== 204) {
    throw new Error('Form submission refused')
  }
}
