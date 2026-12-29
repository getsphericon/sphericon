import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'

import { recording } from '../../../src/test/recording.ts'
import { requestGate } from '../../../src/test/requestGate.ts'
import {
  expectAcceptedThenClose,
  expectSending,
  fillOffer,
  offer,
  signupHandlers,
  submitOffer,
} from '../../../src/test/signupOffer.ts'
import { popupHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import type { FormSubmitInput } from './generated/forms/models.ts'
import { getTrackerConsent, initTracking, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

afterEach(() => {
  vi.useRealTimers()
})

function visitorCookie() {
  return document.cookie.match(/sph_vid_ck_submit_policy=([^;]+)/)?.[1]
}

test('a form submitted during a refresh names a Visitor only under the consent the answer finds', async () => {
  const requiring = requestGate()
  const afterGrant = requestGate()
  const submitted: FormSubmitInput[] = []
  worker.use(
    ...signupHandlers,
    http.post('/forms/submissions', recording(submitted, { outcome: 'accepted' })),
    http.post('/collect/onsite-form-observations', () => new HttpResponse(null, { status: 204 })),
    // The Workspace requires consent, but for the first refresh.
    ...popupHost(
      ['88', '89'],
      async (config) =>
        HttpResponse.json({ ...(await config.json()), requireTrackerConsent: false }),
      async (config) => {
        await requiring.hold()
        return config
      },
      async (config) => {
        await afterGrant.hold()
        return config
      },
    ),
  )
  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_submit_policy', baseUrl: location.origin })
  await fillOffer('88')
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await expect.poll(getTrackerConsent).toBe('granted')
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await requiring.received
  await submitOffer('88')
  await expectSending('88')
  requiring.release()
  await expectAcceptedThenClose('88')
  expect(submitted.map(({ id, visitorId, context }) => ({ id, visitorId, context }))).toEqual([
    { id: '88' },
  ])

  // The visitor cleared the site's cookies, and gives the first grant of their own while the answer is awaited.
  document.cookie = 'sph_vid_ck_submit_policy=; Path=/; Max-Age=0'
  history.pushState(history.state, '', '?submit-policy-test=first-grant')
  await expect.element(offer('89')).toBeVisible()
  await fillOffer('89')
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await afterGrant.received
  setTrackerConsent('granted')
  await submitOffer('89')
  await expectSending('89')
  expect(visitorCookie()).toBeUndefined()
  afterGrant.release()
  await expectAcceptedThenClose('89')
  expect(visitorCookie()).toEqual(expect.any(String))
  expect(submitted.slice(1)).toEqual([
    expect.objectContaining({ id: '89', visitorId: visitorCookie(), context: expect.anything() }),
  ])
  setTrackerConsent('denied')
})
