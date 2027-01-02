import { afterEach, expect, test, vi } from 'vitest'

import { formTestConfig } from './formTestConfig.ts'
import {
  getTrackerConsent,
  initTracking,
  onTrackerConsentChange,
  setTrackerConsent,
} from './index.ts'
import type { TrackerConsent } from './index.ts'

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

function policy(required: boolean, age = 0) {
  return formTestConfig({ requireTrackerConsent: required, sites: [], forms: [] }, String(age))
}

test('refreshes empty Workspace configuration by cache age and recovers on a visible page', async () => {
  vi.useFakeTimers()
  const visibility = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('visible')
  const unchanged = Promise.withResolvers<Response>()
  const restored = Promise.withResolvers<Response>()
  const fetchPolicy = vi
    .fn<typeof fetch>()
    .mockResolvedValueOnce(policy(false, 40))
    .mockResolvedValueOnce(policy(true))
    // Fetch returns the cached body after a successful HTTP 304.
    .mockImplementationOnce(async () => unchanged.promise)
    .mockRejectedValueOnce(new TypeError('offline'))
    .mockImplementationOnce(async () => restored.promise)
  vi.stubGlobal('fetch', fetchPolicy)

  // The browser is in a visit already, so only the configuration is fetched.
  localStorage.setItem('sph_visit_ck_refresh', JSON.stringify([Date.now(), '', '']))

  const changes: TrackerConsent[] = []
  const unsubscribe = onTrackerConsentChange((state) => {
    changes.push(state)
  })
  initTracking({ collectKey: 'ck_refresh', baseUrl: 'https://forms.example' })
  await vi.advanceTimersByTimeAsync(19_999)
  const url = new URL('https://forms.example/forms/config?key=ck_refresh')
  const request = {
    method: 'GET',
    credentials: 'omit',
    referrerPolicy: 'no-referrer',
    signal: expect.any(AbortSignal),
  }
  const first = [url, { ...request, cache: 'default' }]
  expect(fetchPolicy.mock.calls).toEqual([first])
  expect(changes).toEqual(['granted'])

  await vi.advanceTimersByTimeAsync(1)
  const revalidate = [url, { ...request, cache: 'no-cache' }]
  expect(fetchPolicy.mock.calls).toEqual([first, revalidate])
  expect(changes).toEqual(['granted', 'pending'])

  setTrackerConsent('granted')
  await vi.advanceTimersByTimeAsync(60_000)
  await vi.advanceTimersByTimeAsync(200)
  expect(fetchPolicy.mock.calls).toEqual([first, revalidate, revalidate])
  unchanged.resolve(policy(true))
  await vi.advanceTimersByTimeAsync(0)
  expect(changes).toEqual(['granted', 'pending', 'granted'])

  visibility.mockReturnValue('hidden')
  document.dispatchEvent(new Event('visibilitychange'))
  await vi.advanceTimersByTimeAsync(120_000)
  expect(fetchPolicy.mock.calls).toEqual([first, revalidate, revalidate])

  visibility.mockReturnValue('visible')
  document.dispatchEvent(new Event('visibilitychange'))
  await vi.advanceTimersByTimeAsync(0)
  expect(getTrackerConsent()).toBe('pending')
  const cookie = document.cookie
  expect(cookie).toContain('sph_vid_ck_refresh=')
  await vi.advanceTimersByTimeAsync(999)
  expect(fetchPolicy.mock.calls).toEqual([first, revalidate, revalidate, revalidate])

  await vi.advanceTimersByTimeAsync(1)
  setTrackerConsent('pending')
  restored.resolve(policy(false))
  await vi.advanceTimersByTimeAsync(0)
  expect(fetchPolicy.mock.calls).toEqual([first, revalidate, revalidate, revalidate, revalidate])
  expect(getTrackerConsent()).toBe('pending')
  setTrackerConsent('granted')
  expect(changes).toEqual(['granted', 'pending', 'granted', 'pending', 'granted'])
  expect(document.cookie).toBe(cookie)
  unsubscribe()
})
