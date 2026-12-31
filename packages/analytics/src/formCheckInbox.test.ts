import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test, vi } from 'vitest'

import { fillOffer, offer, signupHandlers, submitOffer } from '../../../src/test/signupOffer.ts'
import { popupHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { formTestDocument, signupFields } from './formTestDocument.ts'
import type { FormConfig } from './generated/forms/models.ts'
import { initTracking, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

// The configuration as the host answers it once the Workspace's switch is moved.
function switched(requireVerifiedAddress: boolean) {
  return async (config: Response) => {
    const { forms, ...policy }: FormConfig = await config.json()
    return HttpResponse.json({
      ...policy,
      forms: forms.map((form) => ({ ...form, requireVerifiedAddress })),
    })
  }
}

// The switch moves while the visitor fills in a form that is already open.
async function submitAfterRefresh(id: string) {
  await fillOffer(id)
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await submitOffer(id)
  await expect.element(offer(id).getByText('Thank you.')).toBeVisible()
  return offer(id)
    .getByRole('paragraph')
    .elements()
    .map((paragraph) => paragraph.textContent)
}

test('an open form follows the verified address switch as it is turned on and off', async () => {
  worker.use(
    http.get('/forms/content', ({ request }) => {
      const id = new URL(request.url).searchParams.get('id')
      const content = formTestDocument(`Offer ${id}`, signupFields)
      content.root.props.success.push({
        type: 'CheckInbox',
        props: { id: 'check-inbox', text: 'Check your inbox' },
      })
      return HttpResponse.json({ id, version: id, content })
    }),
    ...signupHandlers,
    http.post('/forms/submissions', () => HttpResponse.json({ outcome: 'accepted' })),
    http.post('/collect/onsite-form-observations', () => new HttpResponse(null, { status: 204 })),
    ...popupHost(['71', '72'], switched(true), switched(false)),
  )
  const originalURL = location.href
  onTestFinished(() => {
    setTrackerConsent('denied')
    history.replaceState(history.state, '', originalURL)
    vi.useRealTimers()
  })
  vi.useFakeTimers()
  initTracking({ collectKey: 'ck_check_inbox', baseUrl: location.origin })
  setTrackerConsent('granted')

  const turnedOn = await submitAfterRefresh('71')
  await offer('71').getByRole('button', { name: 'Close' }).click()
  history.pushState(history.state, '', '/check-inbox/next')
  const turnedOff = await submitAfterRefresh('72')

  expect(turnedOn).toEqual(['Thank you.', 'Check your inbox'])
  expect(turnedOff).toEqual(['Thank you.'])
})
