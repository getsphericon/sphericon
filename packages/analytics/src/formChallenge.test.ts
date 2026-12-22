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
  const salt = `${name}?`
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
    expiresIn: hour / 1000,
  })
}

// Serves the challenges and submissions of a form, recording what was asked and sent, and when.
// A challenge without a name is one the network lost; each is issued once `arrives` lets it.
function formHost(
  challenges: (string | undefined)[],
  replies: (() => Response)[],
  arrives: Promise<unknown> = Promise.resolve(),
) {
  const asked: { submissionId: string | null; name: string | undefined; at: number }[] = []
  const sent: { body: FormSubmitInput; at: number }[] = []
  const next = inTurn(...challenges.map((name) => () => name))
  const reply = inTurn(...replies)
  worker.use(
    http.get('/forms/challenge', async ({ request }) => {
      await arrives
      const name = next()
      const submissionId = new URL(request.url).searchParams.get('submissionId')
      asked.push({ submissionId, name, at: Date.now() })
      return name ? issuedChallenge(name) : HttpResponse.error()
    }),
    http.post<never, FormSubmitInput>('/forms/submissions', async ({ request }) => {
      sent.push({ body: await request.json(), at: Date.now() })
      return reply()
    }),
  )
  return {
    asked,
    sent,
    askedNames: () => asked.map(({ name }) => name),
    // The challenge each submit carried.
    sentNames: () => sent.map(({ body }) => body.proof.salt.split('?')[0]),
    // How old the named challenge was when the submit that carried it arrived.
    ageWhenSent(name: string) {
      const carried = sent.find(({ body }) => body.proof.salt.startsWith(`${name}?`))
      const issued = asked.find((challenge) => challenge.name === name)
      return (carried?.at ?? Number.NaN) - (issued?.at ?? Number.NaN)
    },
  }
}

const accepted = () => HttpResponse.json({ outcome: 'accepted' })

// The test holds the clock and the timers, and passes the time itself.
function holdTime() {
  vi.useFakeTimers({ toFake: ['Date', 'setTimeout', 'clearTimeout'] })
  onTestFinished(() => void vi.useRealTimers())
}

// What `read` gives once time has passed for it to give it.
function inTime<T>(read: () => T) {
  return expect.poll(async () => {
    await vi.advanceTimersByTimeAsync(100)
    return read()
  })
}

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
  await expect.poll(host.askedNames).toEqual(['first'])

  await submit(dialog)
  await expect.element(dialog.getByRole('alert')).toBeVisible()
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await expect.element(dialog.getByText('Thank you.')).toBeVisible()

  expect(host.askedNames()).toEqual(['first'])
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
  await expect.poll(host.askedNames).toEqual(['first'])
})

// The clock stands still: a person quicker than the server's minimum is not held back to pass it.
test('sends a submit made as soon as the form is shown at once', async () => {
  holdTime()
  const host = formHost(['first'], [accepted])
  const dialog = showForm()
  await expect.poll(host.askedNames).toEqual(['first'])

  await submit(dialog)

  await expect.poll(host.sentNames).toEqual(['first'])
})

test('lets a first challenge that arrived late age before submitting', async () => {
  holdTime()
  const network = Promise.withResolvers()
  const host = formHost(['first'], [accepted], network.promise)
  const dialog = showForm()
  await vi.advanceTimersByTimeAsync(10_000)
  await submit(dialog)
  network.resolve(null)

  await inTime(host.sentNames).toEqual(['first'])
  expect(host.ageWhenSent('first')).toBeGreaterThanOrEqual(2000)
})

test('takes a new challenge for a form left open past the hour and lets it age before submitting', async () => {
  holdTime()
  const host = formHost(['first', 'second'], [accepted])
  const dialog = showForm()
  await expect.poll(host.askedNames).toEqual(['first'])
  vi.setSystemTime(Date.now() + hour)

  await submit(dialog)

  await inTime(host.sentNames).toEqual(['second'])
  expect(host.ageWhenSent('second')).toBeGreaterThanOrEqual(2000)
})

test('asks again at the submit when the challenge could not be fetched as the form was shown', async () => {
  holdTime()
  const host = formHost([undefined, 'second'], [accepted])
  const dialog = showForm()
  await expect.poll(host.askedNames).toEqual([undefined])
  await vi.advanceTimersByTimeAsync(10_000)

  await submit(dialog)

  await inTime(host.sentNames).toEqual(['second'])
  expect(host.ageWhenSent('second')).toBeGreaterThanOrEqual(2000)
})

test('takes a new challenge after the server refused the proof', async () => {
  holdTime()
  const host = formHost(
    ['first', 'second'],
    [() => new HttpResponse(null, { status: 400 }), accepted],
  )
  const dialog = showForm()
  await expect.poll(host.askedNames).toEqual(['first'])
  await vi.advanceTimersByTimeAsync(10_000)

  await submit(dialog)
  await expect.element(dialog.getByRole('alert')).toBeVisible()
  await dialog.getByRole('button', { name: 'Submit' }).click()

  await inTime(host.sentNames).toEqual(['first', 'second'])
  expect(host.ageWhenSent('second')).toBeGreaterThanOrEqual(2000)
})
