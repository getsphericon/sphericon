import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test, vi } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { formDisplayHandler, stubPointer } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { formTestDocument } from './formTestDocument.ts'
import type { OnsiteFormObservationInput } from './generated/collect/models.ts'
import { initTracking, setTrackerConsent } from './index.ts'

test('counts a phone popup when its Teaser opens, and counts Escape as a dismissal', async () => {
  const forms = [
    { id: '51', version: '82', audience: 'everyone', format: 'popup', rules: {} },
    { id: '52', version: '83', audience: 'everyone', format: 'popup', rules: {} },
  ]
  stubPointer(false)
  const refresh = vi.fn<(cache: RequestCache) => Response>(() =>
    HttpResponse.json({ requireTrackerConsent: true, forms }, { headers: { Age: '59' } }),
  )
  const observed: OnsiteFormObservationInput[] = []
  worker.use(
    http.get('/forms/config', ({ request }) => refresh(request.cache)),
    formDisplayHandler,
    http.get('/forms/content', ({ request }) => {
      const query = new URL(request.url).searchParams
      return HttpResponse.json({
        id: query.get('id'),
        version: query.get('version'),
        content: formTestDocument('Phone signup'),
      })
    }),
    http.post<never, OnsiteFormObservationInput>(
      '/collect/onsite-form-observations',
      async ({ request }) => {
        observed.push(await request.json())
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  initTracking({ collectKey: 'ck_phone_popup_observations', baseUrl: location.origin })
  const teaser = page.getByRole('button', { name: 'Phone signup' })
  await expect.element(teaser).toBeVisible()
  expect(observed).toEqual([])
  const dialog = page.getByRole('dialog', { name: 'Phone signup' })
  await teaser.click()
  await expect.element(dialog).toBeVisible()
  setTrackerConsent('granted')
  await vi.waitFor(() => expect(refresh).toHaveBeenCalledWith('no-cache'), {
    timeout: 3000,
  })
  expect(observed).toEqual([])
  setTrackerConsent('denied')
  await userEvent.keyboard('{Escape}')
  await expect.element(dialog).not.toBeInTheDocument()
  expect(observed).toEqual([])

  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))
  refresh.mockClear()
  setTrackerConsent('granted')
  history.pushState(history.state, '', '?popup-observation-test=next')
  await expect.element(teaser).toBeVisible()
  await teaser.click()
  await expect.element(dialog).toBeVisible()
  await vi.waitFor(() => expect(refresh).toHaveBeenCalledWith('no-cache'), {
    timeout: 3000,
  })
  await userEvent.keyboard('{Escape}')
  await expect.element(dialog).not.toBeInTheDocument()
  const observation = {
    formId: '52',
    versionId: '83',
    visitorId: expect.any(String),
    clientEventId: expect.any(String),
    step: 'capture',
    device: 'mobile',
    library: { name: '@sphericon/analytics', version: '1' },
    occurredAt: expect.any(String),
    sentAt: expect.any(String),
  }
  // `shown` and `reached` leave together and arrive in either order.
  await vi.waitFor(() =>
    expect(observed.toSorted((a, b) => a.kind.localeCompare(b.kind))).toEqual([
      expect.objectContaining({ ...observation, kind: 'closed' }),
      expect.objectContaining({ ...observation, kind: 'reached' }),
      expect.objectContaining({ ...observation, kind: 'shown' }),
    ]),
  )
  await expect.element(teaser).not.toBeInTheDocument()
})
