import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'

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
import { initTracking, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

afterEach(() => {
  vi.useRealTimers()
})

test('a submit that waits for the configuration leaves when the page is hidden, without its Visitor', async () => {
  const refresh = requestGate()
  const submitted: unknown[] = []
  worker.use(
    ...signupHandlers,
    http.post<never, FormSubmitInput>('/forms/submissions', async ({ request }) => {
      const { visitorId, context } = await request.json()
      submitted.push({ visitorId, context, keepalive: request.keepalive })
      return HttpResponse.json({ outcome: 'accepted' })
    }),
    http.post('/collect/onsite-form-observations', () => new HttpResponse(null, { status: 204 })),
    ...popupHost(['98'], async (config) => {
      await refresh.hold()
      return config
    }),
  )

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_submit_leaving', baseUrl: location.origin })
  setTrackerConsent('granted')
  await fillOffer('98')
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await refresh.received
  await submitOffer('98')
  await expectSending('98')
  await vi.advanceTimersByTimeAsync(1000)
  expect(submitted).toEqual([])

  const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
  onTestFinished(() => hidden.mockRestore())
  document.dispatchEvent(new Event('visibilitychange'))
  await expectAcceptedThenClose('98')
  // Only a request with keepalive outlives the page.
  expect(submitted).toEqual([{ keepalive: true }])
  setTrackerConsent('denied')
  refresh.release()
})
