import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { recording } from '../../../src/test/recording.ts'
import { requestGate } from '../../../src/test/requestGate.ts'
import { formHost, stubPointer } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import type { OnsiteFormObservationInput } from './generated/collect/models.ts'
import { getTrackerConsent, initTracking, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

afterEach(() => {
  vi.useRealTimers()
})

function offer(id: string) {
  return {
    teaser: page.getByRole('button', { name: `Offer ${id}` }),
    dialog: page.getByRole('dialog', { name: `Offer ${id}` }),
  }
}

test('a click on a Teaser during a refresh of the configuration waits for the next live one', async () => {
  const answered = requestGate()
  const withdrawn = requestGate()
  const observations: OnsiteFormObservationInput[] = []
  const opened = () => observations.map(({ formId, kind }) => `${formId} ${kind}`)
  stubPointer(false)
  worker.use(
    ...formHost(
      [{ id: '71' }, { id: '72' }, { id: '73' }],
      async (config) => {
        await answered.hold()
        return config
      },
      () => new HttpResponse(null, { status: 503 }),
      (config) => config,
      async () => {
        await withdrawn.hold()
        return HttpResponse.json({ requireTrackerConsent: true, sites: [], forms: [] })
      },
    ),
    http.post('/collect/onsite-form-observations', recording(observations)),
  )
  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_teaser_refresh', baseUrl: location.origin })
  setTrackerConsent('granted')
  const first = offer('71')
  await expect.element(first.teaser).toBeVisible()
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await answered.received
  await first.teaser.click()
  await first.teaser.click()
  await expect.element(first.teaser).toBeVisible()
  await expect.element(first.dialog).not.toBeInTheDocument()
  answered.release()
  await expect.element(first.dialog).toBeVisible()
  await expect.element(first.teaser).not.toBeInTheDocument()
  await userEvent.keyboard('{Escape}')
  await expect.element(first.dialog).not.toBeInTheDocument()
  // One opening, whatever the number of clicks.
  await expect.poll(() => opened().toSorted()).toEqual(['71 closed', '71 reached', '71 shown'])

  history.pushState(history.state, '', '?teaser-refresh-test=failed')
  const second = offer('72')
  await expect.element(second.teaser).toBeVisible()
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await expect.poll(getTrackerConsent).toBe('pending')
  await second.teaser.click()
  await expect.element(second.teaser).toBeVisible()
  await expect.element(second.dialog).not.toBeInTheDocument()
  await vi.advanceTimersByTimeAsync(1000)
  await expect.element(second.dialog).toBeVisible()
  await userEvent.keyboard('{Escape}')

  history.pushState(history.state, '', '?teaser-refresh-test=withdrawn')
  const third = offer('73')
  await expect.element(third.teaser).toBeVisible()
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await withdrawn.received
  await third.teaser.click()
  await expect.element(third.teaser).toBeVisible()
  withdrawn.release()
  await expect.element(third.teaser).not.toBeInTheDocument()
  await expect.element(third.dialog).not.toBeInTheDocument()
  setTrackerConsent('denied')
})
