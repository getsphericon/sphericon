import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'

import { requestGate } from '../../../src/test/requestGate.ts'
import { formHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import type { CollectEventsInput, CollectIdentifyInput } from './generated/collect/models.ts'
import {
  getTrackerConsent,
  identify,
  initTracking,
  reset,
  setTrackerConsent,
  track,
} from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

afterEach(() => {
  vi.useRealTimers()
})

test('calls made while the configuration is refreshed arrive once, in order, with the time of each', async () => {
  const refresh = requestGate()
  const tracked: (string | null | undefined)[][] = []
  // Whose each call was, in the order the calls arrived.
  const visitors = new Map<string, string>()
  worker.use(
    ...formHost(
      [],
      async (config) => {
        await refresh.hold()
        return config
      },
      () => new HttpResponse(null, { status: 503 }),
      (config) => config,
      (config) => config,
    ),
    http.post<never, CollectEventsInput>('/collect/events', async ({ request }) => {
      const body = await request.json()
      const events = body.events.filter(({ action }) => action !== 'visit.started')
      tracked.push(...events.map(({ action, occurredAt }) => [action, occurredAt]))
      for (const { action, visitorId } of events) {
        visitors.set(action, visitorId)
      }
      return new HttpResponse(null, { status: 204 })
    }),
    http.post<never, CollectIdentifyInput>('/collect/identify', async ({ request }) => {
      const { visitorId } = await request.json()
      visitors.set('identify', visitorId)
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const visibility = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('visible')
  onTestFinished(() => visibility.mockRestore())
  // The Events tracked, as they must arrive.
  const expected: string[][] = []
  const trackNow = (action: string) => {
    track(action)
    expected.push([action, new Date().toISOString()])
  }
  // The answer comes on the browser's own clock, and what waited leaves a moment after it.
  const arrived = async () => {
    await expect
      .poll(async () => {
        await vi.advanceTimersByTimeAsync(200)
        return tracked
      })
      .toEqual(expected)
  }

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_tracker_refresh', baseUrl: location.origin })
  setTrackerConsent('granted')
  await expect.poll(getTrackerConsent).toBe('granted')

  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await refresh.received
  void identify({ subjectId: 'ada' })
  trackNow('during_refresh')
  reset()
  trackNow('after_sign_out')
  await vi.advanceTimersByTimeAsync(1000)
  expect(tracked).toEqual([])
  refresh.release()
  await expect.poll(() => visitors.has('identify')).toBe(true)
  await arrived()
  expect([...visitors.keys()]).toEqual(['identify', 'during_refresh', 'after_sign_out'])
  expect(visitors.get('during_refresh')).toBe(visitors.get('identify'))
  expect(visitors.get('after_sign_out')).not.toBe(visitors.get('identify'))

  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await expect.poll(getTrackerConsent).toBe('pending')
  trackNow('after_failed_refresh')
  await vi.advanceTimersByTimeAsync(1000)
  await arrived()

  visibility.mockReturnValue('hidden')
  document.dispatchEvent(new Event('visibilitychange'))
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS * 5)
  const beforeHidden = [...expected]
  trackNow('in_hidden_tab')
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  expect(tracked).toEqual(beforeHidden)
  visibility.mockReturnValue('visible')
  document.dispatchEvent(new Event('visibilitychange'))
  await arrived()
  setTrackerConsent('denied')
})
