import { http, HttpResponse } from 'msw'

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

export const formChallenge = http.get('/forms/challenge', async () => {
  const hash = await crypto.subtle.digest('SHA-256', new TextEncoder().encode('test0'))
  const challenge = Array.from(new Uint8Array(hash), (byte) =>
    byte.toString(16).padStart(2, '0'),
  ).join('')
  return HttpResponse.json({
    algorithm: 'SHA-256',
    salt: 'test',
    challenge,
    signature: 'test',
    maxNumber: 0,
  })
})
