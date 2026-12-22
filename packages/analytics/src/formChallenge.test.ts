import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { inTurn } from '../../../src/test/answers.ts'
import { worker } from '../../../src/test/worker.ts'
import { renderForm } from './formPopup.ts'
import { formTestDocument, signupFields } from './formTestDocument.ts'
import type { FormSubmitInput } from './generated/forms/models.ts'

const hour = 3_600_000

// A challenge as the server issues it: it lives for an hour and solves at the first number.
async function issuedChallenge(name: string) {
  const issued = Date.now()
  const salt = `${name}?expires=${Math.floor((issued + hour) / 1000)}&issued=${issued}&`
  const hash = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(`${salt}0`))
  const challenge = Array.from(new Uint8Array(hash), (byte) =>
    byte.toString(16).padStart(2, '0'),
  ).join('')
  return HttpResponse.json({
    algorithm: 'SHA-256',
    salt,
    challenge,
    signature: 'test',
    maxNumber: 0,
  })
}

// Serves the challenges and submissions of a form, recording what was asked and sent, and when.
// A challenge without a name is one the network lost.
function formHost(challenges: (string | undefined)[], replies: (() => Response)[]) {
  const asked: { submissionId: string | null; at: number }[] = []
  const sent: { body: FormSubmitInput; at: number }[] = []
  const challenge = inTurn(
    ...challenges.map((name) => async () => (name ? issuedChallenge(name) : HttpResponse.error())),
  )
  const reply = inTurn(...replies)
  worker.use(
    http.get('/forms/challenge', async ({ request }) => {
      const submissionId = new URL(request.url).searchParams.get('submissionId')
      asked.push({ submissionId, at: performance.now() })
      return challenge()
    }),
    http.post<never, FormSubmitInput>('/forms/submissions', async ({ request }) => {
      sent.push({ body: await request.json(), at: performance.now() })
      return reply()
    }),
  )
  return { asked, sent }
}

const accepted = () => HttpResponse.json({ outcome: 'accepted' })

function showForm({ teaser = false } = {}) {
  const mount = document.createElement('div')
  document.body.append(mount)
  onTestFinished(() => mount.remove())
  renderForm(
    formTestDocument('Sign up', signupFields),
    { format: 'popup', mount, teaser, canOpen: () => true },
    { origin: window.location.origin, key: 'ck_public_form', id: '51', version: '82' },
  )
  return page.getByRole('dialog', { name: 'Sign up' })
}

async function submit(dialog: ReturnType<typeof showForm>) {
  await dialog.getByLabelText('Email').fill('visitor@example.com')
  await dialog.getByRole('button', { name: 'Submit' }).click()
}

test('asks for the challenge when the form is shown and keeps it for a second try', async () => {
  const host = formHost(['first'], [() => new HttpResponse(null, { status: 500 }), accepted])
  const dialog = showForm()
  await expect.poll(() => host.asked.length).toBe(1)

  await submit(dialog)
  await expect.element(dialog.getByRole('alert')).toBeVisible()
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await expect.element(dialog.getByText('Thank you.')).toBeVisible()

  expect(host.asked).toHaveLength(1)
  const submissionId = host.asked[0]?.submissionId
  expect(host.sent.map(({ body }) => [body.submissionId, body.proof.salt.split('?')[0]])).toEqual([
    [submissionId, 'first'],
    [submissionId, 'first'],
  ])
})

test('asks for the challenge of a teased popup only once it opens', async () => {
  const host = formHost(['first'], [accepted])
  const dialog = showForm({ teaser: true })
  const teaser = page.getByRole('button', { name: 'Sign up' })
  await expect.element(teaser).toBeVisible()
  expect(host.asked).toEqual([])
  await teaser.click()
  await expect.element(dialog).toBeVisible()
  await expect.poll(() => host.asked.length).toBe(1)
})

test('takes a new challenge for a form left open past the hour and lets it age before submitting', async () => {
  vi.useFakeTimers({ toFake: ['Date'] })
  onTestFinished(() => void vi.useRealTimers())
  const host = formHost(['first', 'second'], [accepted])
  const dialog = showForm()
  await expect.poll(() => host.asked.length).toBe(1)
  vi.setSystemTime(Date.now() + hour)

  await submit(dialog)
  await expect.element(dialog.getByText('Thank you.'), { timeout: 5000 }).toBeVisible()

  expect(host.asked).toHaveLength(2)
  expect(host.sent[0]?.body.proof.salt).toContain('second?')
  // The server takes a submit sent right after its challenge for a bot's.
  expect((host.sent[0]?.at ?? 0) - (host.asked[1]?.at ?? 0)).toBeGreaterThanOrEqual(2000)
})

test('asks again at the submit when the challenge could not be fetched as the form was shown', async () => {
  const host = formHost([undefined, 'second'], [accepted])
  const dialog = showForm()
  await expect.poll(() => host.asked.length).toBe(1)

  await submit(dialog)
  await expect.element(dialog.getByText('Thank you.'), { timeout: 5000 }).toBeVisible()

  expect(host.asked).toHaveLength(2)
  expect(host.sent[0]?.body.proof.salt).toContain('second?')
  expect((host.sent[0]?.at ?? 0) - (host.asked[1]?.at ?? 0)).toBeGreaterThanOrEqual(2000)
})

test('takes a new challenge after the server refused the proof', async () => {
  const host = formHost(
    ['first', 'second'],
    [() => new HttpResponse(null, { status: 400 }), accepted],
  )
  const dialog = showForm()
  await expect.poll(() => host.asked.length).toBe(1)

  await submit(dialog)
  await expect.element(dialog.getByRole('alert')).toBeVisible()
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await expect.element(dialog.getByText('Thank you.'), { timeout: 5000 }).toBeVisible()

  expect(host.asked).toHaveLength(2)
  expect(host.sent[1]?.body.proof.salt).toContain('second?')
  expect((host.sent[1]?.at ?? 0) - (host.asked[1]?.at ?? 0)).toBeGreaterThanOrEqual(2000)
})
