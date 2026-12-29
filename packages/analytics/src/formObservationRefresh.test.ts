import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { requestGate } from '../../../src/test/requestGate.ts'
import { formDisplayHandler } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { formTestDocument } from './formTestDocument.ts'
import type { OnsiteFormObservationInput } from './generated/collect/models.ts'
import { initTracking, setTrackerConsent, track } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

afterEach(() => {
  vi.useRealTimers()
})

test('a refresh of the configuration loses no observation of a form, and a withdrawal drops the ones that wait', async () => {
  const form = { audience: 'everyone', format: 'popup', rules: { showPopupDirectly: true } }
  const forms = [
    { ...form, id: '61', version: '91', publishedAt: '2026-12-02T00:00:00Z' },
    { ...form, id: '62', version: '92', publishedAt: '2026-12-01T00:00:00Z' },
  ]
  const kept = requestGate()
  const withdrawn = requestGate()
  const refreshes = [kept, withdrawn]
  const accepted: OnsiteFormObservationInput[] = []
  const refused = vi.fn<(kind: string) => void>()
  const tracked = vi.fn<() => void>()
  worker.use(
    http.get('/forms/config', async ({ request }) => {
      if (request.cache === 'no-cache') {
        await refreshes.shift()?.hold()
      }
      return HttpResponse.json({ requireTrackerConsent: true, forms })
    }),
    formDisplayHandler,
    http.get('/forms/content', ({ request }) => {
      const query = new URL(request.url).searchParams
      const id = query.get('id')
      return HttpResponse.json({
        id,
        version: query.get('version'),
        content: formTestDocument(`Offer ${id}`),
      })
    }),
    http.get('/forms/challenge', () => new HttpResponse(null, { status: 503 })),
    // The instance puts the first observation off until after the next refresh.
    http.post<never, OnsiteFormObservationInput>(
      '/collect/onsite-form-observations',
      async ({ request }) => {
        const { kind } = await request.json()
        refused(kind)
        return new HttpResponse(null, { status: 503, headers: { 'Retry-After': '120' } })
      },
      { once: true },
    ),
    http.post<never, OnsiteFormObservationInput>(
      '/collect/onsite-form-observations',
      async ({ request }) => {
        accepted.push(await request.json())
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post('/collect/events', () => {
      tracked()
      return new HttpResponse(null, { status: 204 })
    }),
  )
  // An attempt cut off by the refresh may have arrived, and its next one reuses the ID.
  const reported = (formId: string) =>
    [...new Map(accepted.map((item) => [item.clientEventId, item])).values()]
      .filter((item) => item.formId === formId)
      .map(({ kind, step }) => `${kind} ${step}`)
      .toSorted()
  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_observation_refresh', baseUrl: location.origin })
  setTrackerConsent('granted')
  const first = page.getByRole('dialog', { name: 'Offer 61' })
  await expect.element(first).toBeVisible()
  await expect.poll(() => refused.mock.calls.length + accepted.length).toBe(2)

  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await kept.received
  await userEvent.keyboard('{Escape}')
  await expect.element(first).not.toBeInTheDocument()
  kept.release()
  await expect
    .poll(() => reported('61'))
    .toEqual(['closed capture', 'reached capture', 'shown capture'])

  history.pushState(history.state, '', '?observation-refresh-test=next')
  const second = page.getByRole('dialog', { name: 'Offer 62' })
  await expect.element(second).toBeVisible()
  await expect.poll(() => reported('62')).toEqual(['reached capture', 'shown capture'])

  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await withdrawn.received
  await userEvent.keyboard('{Escape}')
  await expect.element(second).not.toBeInTheDocument()
  setTrackerConsent('denied')
  withdrawn.release()
  setTrackerConsent('granted')
  // An Event leaves after the observations that wait, so its arrival shows that none did.
  await expect
    .poll(async () => {
      track('after_withdrawal')
      await vi.advanceTimersByTimeAsync(200)
      return tracked.mock.calls.length
    })
    .toBeGreaterThan(0)
  expect(reported('62')).toEqual(['reached capture', 'shown capture'])
  setTrackerConsent('denied')
})
