import { createChallenge } from 'altcha-lib'
import { deriveKey } from 'altcha-lib/algorithms/web/sha'

import type { FormBlock, FormDocument } from './formBlocks.tsx'

export function formTestDocument(title: string, fields: FormBlock[] = []): FormDocument {
  return {
    root: {
      props: {
        theme: { background: '#ffffff', text: '#172b4d', accent: '#1459c7', accentText: '#ffffff' },
        capture: [{ type: 'Heading', props: { id: 'heading', text: title } }, ...fields],
        success: [{ type: 'Text', props: { id: 'done', text: 'Thank you.' } }],
      },
    },
    content: [],
  }
}

export const signupFields: FormBlock[] = [
  { type: 'Email', props: { id: 'email', label: 'Email' } },
  { type: 'Button', props: { id: 'submit', label: 'Submit', action: 'submit' } },
]

// A challenge as the server issues it: it lives for an hour, and the solver answers it at its first
// counter. The proof that carries it is recognised by its signature.
export async function issuedChallenge(signature: string) {
  const issuedAt = Date.now()
  const { parameters } = await createChallenge({
    algorithm: 'SHA-256',
    cost: 1,
    counter: 0,
    deriveKey,
    data: { issuedAt, expiresAt: issuedAt + 3_600_000 },
  })
  return Response.json({ parameters, signature, expiresIn: 3600 })
}

export const formChallenge =  async () => issuedChallenge('test')
