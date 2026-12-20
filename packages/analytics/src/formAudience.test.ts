import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { inTurn } from '../../../src/test/answers.ts'
import { worker } from '../../../src/test/worker.ts'
import { formTestDocument, signupFields } from './formTestDocument.ts'
import type { FormAudienceGrantInput } from './generated/forms/types.gen.ts'
import { getTrackerConsent, identify, initTracking, setTrackerConsent } from './index.ts'

test('checks personalized forms after grants, Identify, replacement and a successful submit', async () => {
  const runtime = new URL('./formDisplay.ts', import.meta.url)
  const calls: FormAudienceGrantInput[] = []
  const key = 'ck_form_audience'
  const audience = { key }
  const contentURL = `${location.origin}/forms/content?key=${key}&id=51&version=81`
  const served = vi.fn<(url: string) => void>()
  let version = '81'
  let age = '57'
  const submits: { version: string; visitorId: string }[] = []
  const firstAnswer = Promise.withResolvers<Response>()
  const replyAudience = inTurn(
    async () => firstAnswer.promise,
    async () => Promise.resolve(HttpResponse.json([])),
    async () => Promise.resolve(HttpResponse.json(['51'])),
    async () => Promise.resolve(HttpResponse.json(['51'])),
    async () => Promise.resolve(HttpResponse.json(['51'])),
  )
  worker.use(
    http.get('/forms/config', () =>
      HttpResponse.json(
        {
          requireTrackerConsent: true,
          forms: [{ id: '51', version, audience: 'personalized', format: 'popup', rules: {} }],
        },
        { headers: { Age: age } },
      ),
    ),
    http.get(
      '/forms/display.js',
      () =>
        new HttpResponse(`export { createFormDisplay } from ${JSON.stringify(runtime.href)}`, {
          headers: { 'Content-Type': 'text/javascript' },
        }),
    ),
    http.post<never, FormAudienceGrantInput>('/forms/audience-grants', async ({ request }) => {
      const body = await request.json()
      calls.push(body)
      return replyAudience()
    }),
    http.post(
      'https://track.example/collect/identify',
      () => new HttpResponse(null, { status: 204 }),
    ),
    http.get('/forms/challenge', () =>
      HttpResponse.json({
        algorithm: 'SHA-256',
        salt: 'test',
        challenge: '590c9f8430c7435807df8ba9a476e3f1295d46ef210f6efae2043a4c085a569e',
        signature: 'test',
        maxNumber: 0,
      }),
    ),
    http.post<never, { version: string; visitorId: string }>(
      '/forms/submissions',
      async ({ request }) => {
        const submitted = await request.json()
        submits.push({ version: submitted.version, visitorId: submitted.visitorId })
        return HttpResponse.json({ outcome: 'accepted' })
      },
    ),
    http.get('/forms/content', ({ request }) => {
      served(request.url)
      return HttpResponse.json({
        id: '51',
        version: new URL(request.url).searchParams.get('version'),
        content: formTestDocument('For Segment members', signupFields),
      })
    }),
  )

  initTracking({
    collectKey: key,
    baseUrl: 'https://track.example',
    formUrl: location.origin,
  })
  expect(getTrackerConsent()).toBe('pending')
  expect(calls).toEqual([])
  setTrackerConsent('granted')
  const visitor = expect.stringMatching(/^[0-9a-f-]{36}$/i)
  await vi.waitFor(() =>
    expect(calls).toEqual([{ ...audience, visitorId: visitor, versions: ['81'] }]),
  )
  const firstGrant = calls[0]

  setTrackerConsent('denied')
  firstAnswer.resolve(HttpResponse.json(['51']))
  setTrackerConsent('granted')
  await vi.waitFor(() =>
    expect(calls).toEqual([firstGrant, { ...audience, visitorId: visitor, versions: ['81'] }]),
  )
  const currentVisitor = calls[1]?.visitorId
  expect(currentVisitor).not.toBe(firstGrant?.visitorId)
  expect(served).not.toHaveBeenCalled()

  await identify({ email: 'reader@example.com' })
  const dialog = page.getByRole('dialog', { name: 'For Segment members' })
  await expect.element(dialog).toBeVisible()
  const afterIdentify = [
    firstGrant,
    { ...audience, visitorId: currentVisitor, versions: ['81'] },
    { ...audience, visitorId: currentVisitor, versions: ['81'] },
  ]
  expect(calls).toEqual(afterIdentify)

  version = '82'
  age = '0'
  const replacement = { ...audience, visitorId: currentVisitor, versions: ['82'] }
  await vi.waitFor(() => expect(calls).toEqual([...afterIdentify, replacement]), { timeout: 4500 })
  await expect.element(dialog).toBeVisible()
  expect(served.mock.calls).toEqual([[contentURL]])
  await dialog.getByLabelText('Email').fill('reader@example.com')
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await expect.element(dialog.getByText('Thank you.')).toBeVisible()
  expect(submits).toEqual([{ version: '81', visitorId: currentVisitor }])
  await vi.waitFor(() => expect(calls).toEqual([...afterIdentify, replacement, replacement]))
  await expect.element(dialog).toBeVisible()
  await dialog.getByRole('button', { name: 'Close' }).click()
})
