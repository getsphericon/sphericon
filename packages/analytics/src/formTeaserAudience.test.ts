import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { inTurn } from '../../../src/test/answers.ts'
import { requestGate } from '../../../src/test/requestGate.ts'
import { formHost, stubPointer } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { getTrackerConsent, initTracking, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

afterEach(() => {
  vi.useRealTimers()
})

// A failed refresh takes the grant away, so the audience is asked again after the next one.
test('a click on the Teaser of a personalized form waits for the audience too', async () => {
  const joined = requestGate()
  const left = requestGate()
  const audienceAnswer = inTurn(
    async () => Promise.resolve(HttpResponse.json(['74', '75'])),
    async () => {
      await joined.hold()
      return HttpResponse.json(['74', '75'])
    },
    async () => {
      await left.hold()
      return HttpResponse.json([])
    },
  )
  stubPointer(false)
  worker.use(
    ...formHost(
      [
        { id: '74', audience: 'personalized' },
        { id: '75', audience: 'personalized' },
      ],
      () => new HttpResponse(null, { status: 503 }),
      (config) => config,
      () => new HttpResponse(null, { status: 503 }),
      (config) => config,
    ),
    http.post('/forms/audience-grants', audienceAnswer),
    http.post('/collect/onsite-form-observations', () => new HttpResponse(null, { status: 204 })),
  )
  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_teaser_audience', baseUrl: location.origin })
  setTrackerConsent('granted')
  const member = page.getByRole('button', { name: 'Offer 74' })
  const dialog = page.getByRole('dialog')
  await expect.element(member).toBeVisible()
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await expect.poll(getTrackerConsent).toBe('pending')
  await member.click()
  await vi.advanceTimersByTimeAsync(1000)
  await joined.received
  await expect.element(member).toBeVisible()
  await expect.element(dialog).not.toBeInTheDocument()
  joined.release()
  await expect.element(page.getByRole('dialog', { name: 'Offer 74' })).toBeVisible()
  await userEvent.keyboard('{Escape}')

  history.pushState(history.state, '', '?teaser-audience-test=left')
  const former = page.getByRole('button', { name: 'Offer 75' })
  await expect.element(former).toBeVisible()
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await expect.poll(getTrackerConsent).toBe('pending')
  await former.click()
  await vi.advanceTimersByTimeAsync(1000)
  await left.received
  await expect.element(former).toBeVisible()
  left.release()
  await expect.element(former).not.toBeInTheDocument()
  await expect.element(dialog).not.toBeInTheDocument()
  setTrackerConsent('denied')
})
