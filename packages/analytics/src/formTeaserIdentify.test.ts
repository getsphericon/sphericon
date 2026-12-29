import { http, HttpResponse } from 'msw'
import { afterEach, expect, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { inTurn } from '../../../src/test/answers.ts'
import { requestGate } from '../../../src/test/requestGate.ts'
import { formHost, stubPointer } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { identify, initTracking, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

afterEach(() => {
  vi.useRealTimers()
})

test('an audience answered during a refresh of the configuration is asked again for a click that waits', async () => {
  const asked = requestGate()
  const refresh = requestGate()
  const audienceAnswer = inTurn(
    async () => Promise.resolve(HttpResponse.json(['76'])),
    async () => {
      await asked.hold()
      return HttpResponse.json(['76'])
    },
    async () => Promise.resolve(HttpResponse.json(['76'])),
  )
  stubPointer(false)
  worker.use(
    ...formHost([{ id: '76', audience: 'personalized' }], async (config) => {
      await refresh.hold()
      return config
    }),
    http.post('/forms/audience-grants', audienceAnswer),
    http.post('/collect/identify', () => new HttpResponse(null, { status: 204 })),
    http.post('/collect/onsite-form-observations', () => new HttpResponse(null, { status: 204 })),
  )

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_teaser_identify', baseUrl: location.origin })
  setTrackerConsent('granted')
  const teaser = page.getByRole('button', { name: 'Offer 76' })
  await expect.element(teaser).toBeVisible()
  await identify({ email: 'reader@example.com' })
  await asked.received
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await refresh.received
  asked.release()
  await teaser.click()
  await expect.element(teaser).toBeVisible()
  refresh.release()
  await expect.element(page.getByRole('dialog', { name: 'Offer 76' })).toBeVisible()
  setTrackerConsent('denied')
})
