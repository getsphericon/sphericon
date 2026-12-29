import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { requestGate } from '../../../src/test/requestGate.ts'
import { popupHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import type { OnsiteFormObservationInput } from './generated/collect/models.ts'
import { getTrackerConsent, initTracking, reset, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

afterEach(() => {
  vi.useRealTimers()
})

// An attempt cut off by the refresh may have arrived, and its next one reuses the ID.
function reported(observations: OnsiteFormObservationInput[], form: string): string[] {
  return [...new Map(observations.map((item) => [item.clientEventId, item])).values()]
    .filter(({ formId }) => formId === form)
    .map(({ kind, step }) => `${kind} ${step}`)
    .toSorted()
}

test('a refresh of the configuration, a failed one too, loses no observation of an open form', async () => {
  const refresh = requestGate()
  const accepted: OnsiteFormObservationInput[] = []
  const refused: OnsiteFormObservationInput[] = []
  worker.use(
    ...popupHost(
      ['61', '62'],
      async (config) => {
        await refresh.hold()
        return config
      },
      () => new HttpResponse(null, { status: 503 }),
      (config) => config,
    ),
    // The instance puts the first observation off until after the next refresh.
    http.post<never, OnsiteFormObservationInput>(
      '/collect/onsite-form-observations',
      async ({ request }) => {
        refused.push(await request.json())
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
  )
  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_observation_refresh', baseUrl: location.origin })
  setTrackerConsent('granted')
  const first = page.getByRole('dialog', { name: 'Offer 61' })
  await expect.element(first).toBeVisible()
  await expect
    .poll(() => reported([...refused, ...accepted], '61'))
    .toEqual(['reached capture', 'shown capture'])

  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await refresh.received
  await userEvent.keyboard('{Escape}')
  await expect.element(first).not.toBeInTheDocument()
  refresh.release()
  await expect
    .poll(() => reported(accepted, '61'))
    .toEqual(['closed capture', 'reached capture', 'shown capture'])

  history.pushState(history.state, '', '?observation-refresh-test=next')
  const second = page.getByRole('dialog', { name: 'Offer 62' })
  await expect.element(second).toBeVisible()
  await expect.poll(() => reported(accepted, '62')).toEqual(['reached capture', 'shown capture'])

  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await expect.poll(getTrackerConsent).toBe('pending')
  reset()
  await userEvent.keyboard('{Escape}')
  await expect.element(second).not.toBeInTheDocument()
  await vi.advanceTimersByTimeAsync(1000)
  await expect
    .poll(() => reported(accepted, '62'))
    .toEqual(['closed capture', 'reached capture', 'shown capture'])
  // The person signed out before the form closed, so its dismissal is the next Visitor's.
  const visitorOf = (observed: string) =>
    accepted.find(({ formId, kind }) => formId === '62' && kind === observed)?.visitorId
  expect(visitorOf('closed')).not.toBe(visitorOf('shown'))
  setTrackerConsent('denied')
})
