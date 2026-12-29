import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { requestGate } from '../../../src/test/requestGate.ts'
import { formHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { initTracking, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

afterEach(() => {
  vi.useRealTimers()
})

// The first grant and the page both come during the refresh, so the visit is counted only after it.
test('a bar closed on a page opened during a refresh of the configuration waits for the next visit', async () => {
  const refresh = requestGate()
  worker.use(
    ...formHost(
      [
        { id: '85', format: 'bar', rules: { closeFrequency: 'nextVisit' } },
        { id: '86', format: 'bar' },
      ],
      async (config) => {
        await refresh.hold()
        return config
      },
    ),
    http.post('/collect/onsite-form-observations', () => new HttpResponse(null, { status: 204 })),
  )
  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_history_visit', baseUrl: location.origin })
  const bar = page.getByRole('dialog', { name: 'Offer 85' })
  await expect.element(bar).toBeVisible()
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await refresh.received
  setTrackerConsent('granted')
  history.pushState(history.state, '', '?history-visit-test=during')
  await bar.getByRole('button', { name: 'Close' }).click()
  await expect.element(bar).not.toBeInTheDocument()
  refresh.release()
  await expect.poll(() => document.cookie).toContain('sph_vid_ck_history_visit=')

  history.pushState(history.state, '', '?history-visit-test=after')
  await expect.element(page.getByRole('dialog', { name: 'Offer 86' })).toBeVisible()
  await expect.element(bar).not.toBeInTheDocument()
  setTrackerConsent('denied')
})
