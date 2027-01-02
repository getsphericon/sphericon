import { http, HttpResponse } from 'msw'
import { assert, expect, onTestFinished, test } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { formDisplayHandler } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { formChallenge, formTestDocument, signupFields } from './formTestDocument.ts'
import type { OnsiteFormObservationInput } from './generated/collect/models.ts'
import { initTracking, setTrackerConsent } from './index.ts'

test('tracks keyboard and pointer activation of URL buttons on both steps without blocking navigation', async () => {
  const original = new URL(location.href)
  onTestFinished(() => history.replaceState(history.state, '', original))
  const document = formTestDocument('Popup offer', [
    ...signupFields,
    {
      type: 'UrlButton',
      props: { id: 'details', url: new URL('#popup-details', original).href, label: 'Details' },
    },
  ])
  document.root.props.success.push({
    type: 'UrlButton',
    props: { id: 'next', url: new URL('#popup-next', original).href, label: 'Next offer' },
  })
  const observations: OnsiteFormObservationInput[] = []
  worker.use(
    http.get('/forms/config', () =>
      HttpResponse.json({
        requireTrackerConsent: true,
        sites: [],
        forms: [
          {
            id: '51',
            version: '82',
            audience: 'everyone',
            format: 'popup',
            rules: { showPopupDirectly: true },
          },
        ],
      }),
    ),
    formDisplayHandler,
    http.get('/forms/content', () =>
      HttpResponse.json({ id: '51', version: '82', content: document }),
    ),
    http.get('/forms/challenge', formChallenge),
    http.post('/forms/submissions', () => HttpResponse.json({ outcome: 'accepted' })),
    http.post<never, OnsiteFormObservationInput>(
      '/collect/onsite-form-observations',
      async ({ request }) => {
        observations.push(await request.json())
        return HttpResponse.error()
      },
    ),
  )

  initTracking({ collectKey: 'ck_popup_links', baseUrl: location.origin })
  const dialog = page.getByRole('dialog', { name: 'Popup offer' })
  const details = dialog.getByRole('link', { name: 'Details' })
  await details.click()
  await expect.poll(() => location.hash).toBe('#popup-details')
  expect(observations).toEqual([])

  history.replaceState(history.state, '', original)
  setTrackerConsent('granted')
  const captureLink = details.element()
  assert(captureLink instanceof HTMLAnchorElement)
  captureLink.focus()
  await userEvent.keyboard('{Enter}')
  await expect.poll(() => location.hash).toBe('#popup-details')
  await dialog.getByRole('textbox', { name: 'Email' }).fill('visitor@example.com')
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await dialog.getByRole('link', { name: 'Next offer' }).click()
  await expect.poll(() => location.hash).toBe('#popup-next')

  const observation = {
    formId: '51',
    versionId: '82',
    device: expect.stringMatching(/^(desktop|mobile)$/),
    visitorId: expect.any(String),
    clientEventId: expect.any(String),
    occurredAt: expect.any(String),
    sentAt: expect.any(String),
  }
  // Network retries reuse the original ID, so compare distinct observations. Consent came after the
  // form opened, so neither it nor any step reached is reported.
  await expect
    .poll(() => [...new Map(observations.map((item) => [item.clientEventId, item])).values()])
    .toEqual([
      expect.objectContaining({ ...observation, kind: 'clicked', step: 'capture' }),
      expect.objectContaining({ ...observation, kind: 'clicked', step: 'success' }),
    ])
  setTrackerConsent('denied')
})
