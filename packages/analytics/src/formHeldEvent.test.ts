import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { requestGate } from '../../../src/test/requestGate.ts'
import { formHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { initTracking, setTrackerConsent, track } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

const opensOn = (event: string) => ({ showPopupDirectly: true, event })

afterEach(() => {
  vi.useRealTimers()
})

test('an Event held over a refresh opens a form on the page it was tracked on only', async () => {
  const refresh = requestGate()
  worker.use(
    // The first form takes the page's one overlay when both qualify.
    ...formHost(
      [
        { id: '81', rules: opensOn('on_page_left') },
        { id: '82', rules: opensOn('on_this_page') },
      ],
      async (config) => {
        await refresh.hold()
        return config
      },
    ),
    http.post('/collect/events', () => new HttpResponse(null, { status: 204 })),
    http.post('/collect/onsite-form-observations', () => new HttpResponse(null, { status: 204 })),
  )
  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_held_event', baseUrl: location.origin })
  setTrackerConsent('granted')
  await expect.poll(() => document.cookie).toContain('sph_vid_ck_held_event=')
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await refresh.received
  track('on_page_left')
  history.pushState(history.state, '', '?held-event-test=next')
  track('on_this_page')
  refresh.release()

  await expect.element(page.getByRole('dialog', { name: 'Offer 82' })).toBeVisible()
  await expect.element(page.getByRole('dialog', { name: 'Offer 81' })).not.toBeInTheDocument()
  setTrackerConsent('denied')
})
