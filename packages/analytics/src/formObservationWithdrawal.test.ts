import { http, HttpResponse } from 'msw'
import { afterEach, expect, test, vi } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { requestGate } from '../../../src/test/requestGate.ts'
import { popupHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import type { CollectEventsInput, OnsiteFormObservationInput } from './generated/collect/models.ts'
import { initTracking, setTrackerConsent, track } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

afterEach(() => {
  vi.useRealTimers()
})

test('a withdrawal during a refresh of the configuration drops the observation that waits for it', async () => {
  const refresh = requestGate()
  const observed: OnsiteFormObservationInput[] = []
  const tracked: string[] = []
  worker.use(
    ...popupHost(['63'], async (config) => {
      await refresh.hold()
      return config
    }),
    http.post<never, OnsiteFormObservationInput>(
      '/collect/onsite-form-observations',
      async ({ request }) => {
        observed.push(await request.json())
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<never, CollectEventsInput>('/collect/events', async ({ request }) => {
      const body = await request.json()
      const events = body.events.filter(({ action }) => action !== 'visit.started')
      tracked.push(...events.map(({ action }) => action))
      return new HttpResponse(null, { status: 204 })
    }),
  )

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_observation_withdrawal', baseUrl: location.origin })
  setTrackerConsent('granted')
  const dialog = page.getByRole('dialog', { name: 'Offer 63' })
  await expect.element(dialog).toBeVisible()
  const kinds = () => [...new Set(observed.map(({ kind, step }) => `${kind} ${step}`))].toSorted()
  await expect.poll(kinds).toEqual(['reached capture', 'shown capture'])

  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await refresh.received
  await userEvent.keyboard('{Escape}')
  await expect.element(dialog).not.toBeInTheDocument()
  setTrackerConsent('denied')
  setTrackerConsent('granted')
  refresh.release()
  // The Visitor of the new grant exists once the tracker sends again, and an Event leaves after what waits.
  await expect.poll(() => document.cookie).toContain('sph_vid_ck_observation_withdrawal=')
  track('after_withdrawal')
  await vi.advanceTimersByTimeAsync(200)
  await expect.poll(() => tracked).toEqual(['after_withdrawal'])
  expect(kinds()).toEqual(['reached capture', 'shown capture'])
  setTrackerConsent('denied')
})
