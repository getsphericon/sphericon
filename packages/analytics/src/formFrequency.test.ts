import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { answerOf } from '../../../src/test/answers.ts'
import { worker } from '../../../src/test/worker.ts'
import { formTestDocument } from './formTestDocument.ts'
import { initTracking } from './index.ts'

const runtime = new URL('./formDisplay.ts', import.meta.url)

test('respects close frequency across page views and suppresses forms after a successful submit', async () => {
  const start = Date.now()
  const form = { audience: 'everyone', format: 'popup', publishedAt: '2026-12-01T00:00:00Z' }
  const forms = [
    {
      ...form,
      id: '1',
      version: '11',
      rules: { priority: 'high', closeFrequency: 'afterDays', closeFrequencyDays: 2 },
    },
    { ...form, id: '2', version: '12', rules: { priority: 'normal', closeFrequency: 'nextVisit' } },
    {
      ...form,
      id: '3',
      version: '13',
      rules: { priority: 'low', closeFrequency: 'never', minPages: 3 },
    },
  ]
  const contents = new Map([
    [
      '1',
      formTestDocument('Form 1', [
        { type: 'Email', props: { id: 'email', label: 'Email' } },
        { type: 'FirstName', props: { id: 'first', label: 'First name' } },
        { type: 'Button', props: { id: 'submit', label: 'Submit', action: 'submit' } },
      ]),
    ],
    ['2', formTestDocument('Form 2', [])],
    ['3', formTestDocument('Form 3', [])],
  ])
  worker.use(
    http.get('/forms/config', () => HttpResponse.json({ requireTrackerConsent: false, forms })),
    http.get(
      '/forms/display.js',
      () =>
        new HttpResponse(`export { createFormDisplay } from ${JSON.stringify(runtime.href)}`, {
          headers: { 'Content-Type': 'text/javascript' },
        }),
    ),
    http.get('/forms/challenge', async () => {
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
    }),
    http.post('/forms/submissions', () => HttpResponse.json({ outcome: 'accepted' })),
    http.get('/forms/content', ({ request }) => {
      const query = new URL(request.url).searchParams
      const id = query.get('id')
      return HttpResponse.json({
        id,
        version: query.get('version'),
        content: answerOf(contents, id),
      })
    }),
  )

  const initialURL = location.href
  initTracking({ collectKey: 'ck_form_frequency', baseUrl: '', formUrl: location.origin })
  try {
    await close('Form 1')
    history.pushState(history.state, '', '#second-page')
    await close('Form 2')
    history.pushState(history.state, '', '#third-page')
    await close('Form 3')

    vi.setSystemTime(start + 86_400_000)
    history.pushState(history.state, '', '#next-visit')
    await close('Form 2')

    vi.setSystemTime(start + 2 * 86_400_000 + 10_000)
    history.pushState(history.state, '', '#two-days-later')
    const dialog = page.getByRole('dialog', { name: 'Form 1' })
    await expect.element(dialog).toBeVisible()
    await dialog.getByLabelText('Email').fill('dana@example.com')
    await dialog.getByLabelText('First name').fill('Dana')
    await dialog.getByRole('button', { name: 'Submit' }).click()
    await expect.element(dialog.getByText('Thank you.')).toBeVisible()
    await dialog.getByRole('button', { name: 'Close' }).click()
    await expect.element(page.getByRole('dialog')).not.toBeInTheDocument()

    vi.setSystemTime(start + 5 * 86_400_000)
    history.pushState(history.state, '', '#after-submitting')
    await close('Form 2')
  } finally {
    vi.useRealTimers()
    history.replaceState(history.state, '', initialURL)
  }
})

async function close(title: string): Promise<void> {
  const dialog = page.getByRole('dialog', { name: title })
  await expect.element(dialog).toBeVisible()
  await dialog.getByRole('button', { name: 'Close' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
}
