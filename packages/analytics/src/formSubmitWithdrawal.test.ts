import { http, HttpResponse } from 'msw'
import { afterEach, expect, onTestFinished, test, vi } from 'vitest'

import { answerOf } from '../../../src/test/answers.ts'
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
import { formChallenge } from './formTestDocument.ts'
import type { FormSubmitInput } from './generated/forms/models.ts'
import { initTracking, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

afterEach(() => {
  vi.useRealTimers()
})

async function submit(id: string) {
  await fillOffer(id)
  await submitOffer(id)
  await expectSending(id)
}

test('a withdrawal during a refresh of the configuration takes the Visitor off the submit that waits for it', async () => {
  const paused = requestGate()
  const denied = requestGate()
  const challenge = requestGate()
  const submitted: FormSubmitInput[] = []
  const challenges = new Map<string | null, typeof formChallenge>([
    ['95', formChallenge],
    [
      '96',
      async () => {
        await challenge.hold()
        return formChallenge()
      },
    ],
    ['97', formChallenge],
  ])
  worker.use(
    http.get('/forms/challenge', async ({ request }) =>
      answerOf(challenges, new URL(request.url).searchParams.get('id'))(),
    ),
    ...signupHandlers,
    http.post('/forms/submissions', recording(submitted, { outcome: 'accepted' })),
    http.post('/collect/onsite-form-observations', () => new HttpResponse(null, { status: 204 })),
    ...popupHost(
      ['95', '96', '97'],
      async (config) => {
        await paused.hold()
        return config
      },
      async (config) => {
        await denied.hold()
        return config
      },
    ),
  )
  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))

  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_submit_withdrawal', baseUrl: location.origin })
  setTrackerConsent('granted')
  await expect.element(offer('95')).toBeVisible()
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await paused.received
  await submit('95')
  setTrackerConsent('pending')
  setTrackerConsent('granted')
  await expectAcceptedThenClose('95')
  paused.release()

  // The next form is shown once the answer is there, and its submit still waits for the proof.
  history.pushState(history.state, '', '?submit-withdrawal-test=live')
  await submit('96')
  setTrackerConsent('pending')
  setTrackerConsent('granted')
  challenge.release()
  await vi.advanceTimersByTimeAsync(2000)
  await expectAcceptedThenClose('96')

  history.pushState(history.state, '', '?submit-withdrawal-test=denied')
  await expect.element(offer('97')).toBeVisible()
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await denied.received
  await submit('97')
  setTrackerConsent('denied')
  setTrackerConsent('granted')
  await expectAcceptedThenClose('97')
  denied.release()

  expect(submitted.map(({ id, visitorId, context }) => ({ id, visitorId, context }))).toEqual([
    { id: '95' },
    { id: '96' },
    { id: '97' },
  ])
  setTrackerConsent('denied')
})
