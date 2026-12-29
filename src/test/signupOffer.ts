// A popup of the Form host (`trackerForms.ts`) that a visitor fills in and submits.
import { http, HttpResponse } from 'msw'
import { expect } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import {
  formChallenge,
  formTestDocument,
  signupFields,
} from '../../packages/analytics/src/formTestDocument.ts'

// Gives every form the fields of a signup and a proof to send them with. It goes before the host's own handlers.
export const signupHandlers = [
  http.get('/forms/content', ({ request }) => {
    const id = new URL(request.url).searchParams.get('id')
    const content = formTestDocument(`Offer ${id}`, signupFields)
    return HttpResponse.json({ id, version: id, content })
  }),
  http.get('/forms/challenge', formChallenge),
]

export function offer(id: string) {
  return page.getByRole('dialog', { name: `Offer ${id}` })
}

export async function fillOffer(id: string) {
  await offer(id).getByRole('textbox', { name: 'Email' }).fill('dana@example.com')
}

export async function submitOffer(id: string) {
  await offer(id).getByRole('button', { name: 'Submit' }).click()
}

export async function expectSending(id: string) {
  await expect.element(offer(id).getByRole('button', { name: 'Submit' })).toBeDisabled()
}

export async function expectAcceptedThenClose(id: string) {
  await expect.element(offer(id).getByText('Thank you.')).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect.element(offer(id)).not.toBeInTheDocument()
}
