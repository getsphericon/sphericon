import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { requestGate } from '../../../src/test/requestGate.ts'
import { popupHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { getTrackerConsent, initTracking, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

afterEach(() => {
  vi.useRealTimers()
})

function kept() {
  return localStorage.getItem('sph_f_ck_history_withdrawal')
}

test('a withdrawal during a refresh of the configuration drops the close that waits for it', async () => {
  const refresh = requestGate()
  worker.use(
    ...popupHost(
      ['84', '87'],
      () => new HttpResponse(null, { status: 503 }),
      (config) => config,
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
  initTracking({ collectKey: 'ck_history_withdrawal', baseUrl: location.origin })
  setTrackerConsent('granted')
  const dialog = page.getByRole('dialog', { name: 'Offer 84' })
  await expect.element(dialog).toBeVisible()
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await expect.poll(getTrackerConsent).toBe('pending')
  await userEvent.keyboard('{Escape}')
  await expect.element(dialog).not.toBeInTheDocument()
  // The failed refresh already reads as pending, so this choice changes nothing the page can see.
  setTrackerConsent('pending')
  setTrackerConsent('granted')
  await vi.advanceTimersByTimeAsync(1000)
  await expect.poll(getTrackerConsent).toBe('granted')
  expect(kept()).toBeNull()

  history.pushState(history.state, '', '?history-withdrawal-test=denied')
  const next = page.getByRole('dialog', { name: 'Offer 87' })
  await expect.element(next).toBeVisible()
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await refresh.received
  await userEvent.keyboard('{Escape}')
  await expect.element(next).not.toBeInTheDocument()
  setTrackerConsent('denied')
  setTrackerConsent('granted')
  refresh.release()
  // The Visitor of the new grant is made by the answer.
  await expect.poll(() => document.cookie).toContain('sph_vid_ck_history_withdrawal=')

  // A new tab, which shares only localStorage with this one, shows the first form again.
  sessionStorage.clear()
  history.pushState(history.state, '', '?history-withdrawal-test=new-tab')
  await expect.element(dialog).toBeVisible()
  expect(kept()).toBeNull()
  setTrackerConsent('denied')
})
