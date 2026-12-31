import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test, vi } from 'vitest'

import { fillOffer, offer, signupHandlers, submitOffer } from '../../../src/test/signupOffer.ts'
import { popupHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { showFormPreview } from './formPreview.ts'
import { formTestDocument, signupFields } from './formTestDocument.ts'
import type { FormConfig } from './generated/forms/models.ts'
import { initTracking, setTrackerConsent } from './index.ts'

const CONFIG_LIFETIME_MS = 60_000

// The configuration as the host answers it once the Workspace's switch is moved, and also once a new
// version of each form is published.
function switched(requireVerifiedAddress: boolean, republished?: 'republished') {
  return async (config: Response) => {
    const { forms, ...policy }: FormConfig = await config.json()
    return HttpResponse.json({
      ...policy,
      forms: forms.map((form) => ({
        ...form,
        version: republished ? `1${form.version}` : form.version,
        requireVerifiedAddress,
      })),
    })
  }
}

// The switch moves while the visitor fills in a form that is already open.
async function submitAfterRefresh(id: string) {
  await fillOffer(id)
  await vi.advanceTimersByTimeAsync(CONFIG_LIFETIME_MS)
  await submitOffer(id)
  return successTexts(id)
}

async function successTexts(id: string) {
  await expect.element(offer(id).getByText('Thank you.')).toBeVisible()
  return offer(id)
    .getByRole('paragraph')
    .elements()
    .map((paragraph) => paragraph.textContent)
}

function checkInboxDocument(title: string) {
  const content = formTestDocument(title, signupFields)
  content.root.props.success.push({
    type: 'CheckInbox',
    props: { id: 'check-inbox', text: 'Check your inbox' },
  })
  return content
}

test('an open form follows the verified address switch as it is turned on and off', async () => {
  worker.use(
    http.get('/forms/content', ({ request }) => {
      const id = new URL(request.url).searchParams.get('id')
      return HttpResponse.json({ id, version: id, content: checkInboxDocument(`Offer ${id}`) })
    }),
    ...signupHandlers,
    http.post('/forms/submissions', () => HttpResponse.json({ outcome: 'accepted' })),
    http.post('/collect/onsite-form-observations', () => new HttpResponse(null, { status: 204 })),
    ...popupHost(
      ['71', '72', '73'],
      switched(true),
      switched(false),
      switched(true, 'republished'),
    ),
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
  await offer('72').getByRole('button', { name: 'Close' }).click()
  history.pushState(history.state, '', '/check-inbox/last')
  const turnedOnWithANewVersion = await submitAfterRefresh('73')

  expect(turnedOn).toEqual(['Thank you.', 'Check your inbox'])
  expect(turnedOff).toEqual(['Thank you.'])
  expect(turnedOnWithANewVersion).toEqual(['Thank you.', 'Check your inbox'])
})

test.each([
  { state: 'on', requireVerifiedAddress: true, texts: ['Thank you.', 'Check your inbox'] },
  { state: 'off', requireVerifiedAddress: false, texts: ['Thank you.'] },
])(
  'a preview of a draft follows the verified address switch when it is $state',
  async ({ requireVerifiedAddress, texts }) => {
    worker.use(
      http.post('/forms/preview', () =>
        HttpResponse.json({
          format: 'popup',
          content: checkInboxDocument('Offer 74'),
          requireVerifiedAddress,
        }),
      ),
    )
    await showFormPreview(location.origin, 'ck_check_inbox', { token: 'private-token' })
    await fillOffer('74')
    await submitOffer('74')
    expect(await successTexts('74')).toEqual(texts)
    await offer('74').getByRole('button', { name: 'Close' }).click()
  },
)
