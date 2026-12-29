import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'

import { recording } from '../../../src/test/recording.ts'
import { requestGate } from '../../../src/test/requestGate.ts'
import {
  expectAcceptedThenClose,
  expectSending,
  fillOffer,
  signupHandlers,
  submitOffer,
} from '../../../src/test/signupOffer.ts'
import { popupHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import type { FormSubmitInput } from './generated/forms/models.ts'
import { getTrackerConsent, initTracking, reset, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000
const SUBMIT_WAIT_MS = 5000

afterEach(() => {
  vi.useRealTimers()
})

function visitorCookie() {
  return document.cookie.match(/sph_vid_ck_submit_refresh=([^;]+)/)?.[1]
}

function openPage(path: string) {
  history.pushState(history.state, '', `/submit-refresh/${path}`)
}

// The minute of the configuration passes while the visitor fills in the form.
async function fillUntilRefresh(id: string) {
  await fillOffer(id)
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
}

async function submit(id: string) {
  await submitOffer(id)
  await expectSending(id)
}

test('a form submitted during a refresh of the configuration waits for its answer to name the Visitor', async () => {
  const answered = requestGate()
  const afterReset = requestGate()
  const unanswered = requestGate()
  const submitted: FormSubmitInput[] = []
  const sent = () => submitted.map(({ id }) => id)
  worker.use(
    ...signupHandlers,
    http.post('/forms/submissions', recording(submitted, { outcome: 'accepted' })),
    http.post('/collect/onsite-form-observations', () => new HttpResponse(null, { status: 204 })),
    ...popupHost(
      ['91', '92', '93', '94'],
      async (config) => {
        await answered.hold()
        return config
      },
      () => new HttpResponse(null, { status: 503 }),
      (config) => config,
      async (config) => {
        await afterReset.hold()
        return config
      },
      async (config) => {
        await unanswered.hold()
        return config
      },
    ),
  )
  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))

  vi.useFakeTimers()
  openPage('entry?utm_source=newsletter')
  initTracking({ collectKey: 'ck_submit_refresh', baseUrl: location.origin })
  setTrackerConsent('granted')
  await fillUntilRefresh('91')
  await answered.received
  const visitorId = visitorCookie()
  openPage('opened-meanwhile?utm_source=other')
  await submit('91')
  openPage('next')
  await vi.advanceTimersByTimeAsync(1000)
  expect(submitted).toEqual([])
  answered.release()
  await expectAcceptedThenClose('91')
  const context = expect.objectContaining({
    page: `${location.origin}/submit-refresh/opened-meanwhile`,
    entryCampaign: { source: 'newsletter' },
  })
  expect(submitted).toEqual([expect.objectContaining({ id: '91', visitorId, context })])

  openPage('after-failed-refresh')
  await fillUntilRefresh('92')
  await expect.poll(getTrackerConsent).toBe('pending')
  await submit('92')
  expect(sent()).toEqual(['91'])
  await vi.advanceTimersByTimeAsync(1000)
  await expectAcceptedThenClose('92')
  expect(submitted.slice(1)).toEqual([
    expect.objectContaining({ id: '92', visitorId, context: expect.anything() }),
  ])

  openPage('sign-out')
  await fillUntilRefresh('93')
  await afterReset.received
  await submit('93')
  reset()
  afterReset.release()
  await expectAcceptedThenClose('93')
  expect(submitted.slice(2)).toEqual([expect.objectContaining({ id: '93', visitorId })])
  expect(visitorCookie()).not.toBe(visitorId)

  openPage('no-answer')
  await fillUntilRefresh('94')
  await unanswered.received
  await submit('94')
  await vi.advanceTimersByTimeAsync(SUBMIT_WAIT_MS - 1000)
  expect(sent()).toEqual(['91', '92', '93'])
  await vi.advanceTimersByTimeAsync(1000)
  await expectAcceptedThenClose('94')
  expect(submitted.slice(3)).toEqual([expect.objectContaining({ id: '94' })])
  expect(submitted[3]).not.toHaveProperty('visitorId')
  expect(submitted[3]).not.toHaveProperty('context')
  setTrackerConsent('denied')
  unanswered.release()
})
