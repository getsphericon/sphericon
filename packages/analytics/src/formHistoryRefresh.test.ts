import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { recording } from '../../../src/test/recording.ts'
import { requestGate } from '../../../src/test/requestGate.ts'
import { formHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { formChallenge, formTestDocument, signupFields } from './formTestDocument.ts'
import type { OnsiteFormObservationInput } from './generated/collect/models.ts'
import { getTrackerConsent, initTracking, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000
const DAY_MS = 86_400_000

afterEach(() => {
  vi.useRealTimers()
})

// A new tab shares localStorage with this one, and has a sessionStorage and a page view of its own.
function openNewTab(name: string) {
  sessionStorage.clear()
  history.pushState(history.state, '', `?history-refresh-test=${name}`)
}

function offer(id: string) {
  return page.getByRole('dialog', { name: `Offer ${id}` })
}

test('a form closed or submitted during a refresh of the configuration stays so in a new tab', async () => {
  const refresh = requestGate()
  const observations: OnsiteFormObservationInput[] = []
  const observed = () => observations.map(({ formId, kind }) => `${formId} ${kind}`)
  worker.use(
    http.get('/forms/content', ({ request }) => {
      const id = new URL(request.url).searchParams.get('id')
      const content = formTestDocument(`Offer ${id}`, signupFields)
      return HttpResponse.json({ id, version: id, content })
    }),
    http.get('/forms/challenge', formChallenge),
    http.post('/forms/submissions', () => HttpResponse.json({ outcome: 'accepted' })),
    ...formHost(
      [
        {
          id: '81',
          rules: {
            showPopupDirectly: true,
            closeFrequency: 'afterDays',
            closeFrequencyDays: 2,
          },
        },
        { id: '82', rules: { showPopupDirectly: true } },
        { id: '83', rules: { showPopupDirectly: true } },
      ],
      async (config) => {
        await refresh.hold()
        return config
      },
      () => new HttpResponse(null, { status: 503 }),
      (config) => config,
      (config) => config,
    ),
    http.post('/collect/onsite-form-observations', recording(observations)),
  )
  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_history_refresh', baseUrl: location.origin })
  setTrackerConsent('granted')
  await expect.element(offer('81')).toBeVisible()
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await refresh.received
  const closedAt = Date.now()
  await userEvent.keyboard('{Escape}')
  await expect.element(offer('81')).not.toBeInTheDocument()
  // The answer comes later, and the days are counted from the close.
  await vi.advanceTimersByTimeAsync(4000)
  refresh.release()
  await expect.poll(observed).toContain('81 closed')

  openNewTab('closed')
  await expect.element(offer('82')).toBeVisible()
  await offer('82').getByLabelText('Email').fill('dana@example.com')
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await expect.poll(getTrackerConsent).toBe('pending')
  await offer('82').getByRole('button', { name: 'Submit' }).click()
  await expect.element(offer('82').getByText('Thank you.')).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await vi.advanceTimersByTimeAsync(1000)
  await expect.poll(getTrackerConsent).toBe('granted')

  openNewTab('submitted')
  await expect.element(offer('83')).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect.element(offer('83')).not.toBeInTheDocument()

  vi.setSystemTime(closedAt + 2 * DAY_MS)
  history.pushState(history.state, '', '?history-refresh-test=two-days-later')
  await expect.element(offer('81')).toBeVisible()
  setTrackerConsent('denied')
})
