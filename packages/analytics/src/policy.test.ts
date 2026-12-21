import { afterEach, expect, test, vi } from 'vitest'

import {
  getTrackerConsent,
  initTracking,
  onTrackerConsentChange,
  setTrackerConsent,
  track,
} from './index.ts'
import type { TrackerConsent } from './index.ts'

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

function policy(required: boolean, age = 0) {
  return Object.assign(new Response(null, { headers: { Age: String(age) } }), {
    json: async () => Promise.resolve({ requireTrackerConsent: required, forms: [] }),
  })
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
  expect(fetchPolicy.mock.calls).toEqual([[url, { ...request, cache: 'default' }]])
  expect(changes).toEqual(['granted'])

  await vi.advanceTimersByTimeAsync(1)
  const revalidate = [url, { ...request, cache: 'no-cache' }]
  expect(fetchPolicy.mock.calls).toEqual([[url, { ...request, cache: 'default' }], revalidate])
  expect(changes).toEqual(['granted', 'pending'])

  setTrackerConsent('granted')
  await vi.advanceTimersByTimeAsync(60_000)
  track('while-policy-expired')
  await vi.advanceTimersByTimeAsync(200)
  expect(fetchPolicy.mock.calls).toEqual([
    [url, { ...request, cache: 'default' }],
    revalidate,
    revalidate,
  ])
  unchanged.resolve(policy(true))
  await vi.advanceTimersByTimeAsync(0)
  expect(changes).toEqual(['granted', 'pending', 'granted'])

  visibility.mockReturnValue('hidden')
  document.dispatchEvent(new Event('visibilitychange'))
  await vi.advanceTimersByTimeAsync(120_000)
  expect(fetchPolicy.mock.calls).toEqual([
    [url, { ...request, cache: 'default' }],
    revalidate,
    revalidate,
  ])

  visibility.mockReturnValue('visible')
  document.dispatchEvent(new Event('visibilitychange'))
  await vi.advanceTimersByTimeAsync(0)
  expect(getTrackerConsent()).toBe('pending')
  const cookie = document.cookie
  expect(cookie).toContain('om_vid_ck_refresh=')
  await vi.advanceTimersByTimeAsync(999)
  expect(fetchPolicy.mock.calls).toEqual([
    [url, { ...request, cache: 'default' }],
    revalidate,
    revalidate,
    revalidate,
  ])

  await vi.advanceTimersByTimeAsync(1)
  setTrackerConsent('pending')
  restored.resolve(policy(false))
  await vi.advanceTimersByTimeAsync(0)
  expect(fetchPolicy.mock.calls).toEqual([
    [url, { ...request, cache: 'default' }],
    revalidate,
    revalidate,
    revalidate,
    revalidate,
  ])
  expect(getTrackerConsent()).toBe('pending')
  setTrackerConsent('granted')
  expect(changes).toEqual(['granted', 'pending', 'granted', 'pending', 'granted'])
  expect(document.cookie).toBe(cookie)
  unsubscribe()
})
