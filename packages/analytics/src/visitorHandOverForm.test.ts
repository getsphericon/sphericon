import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test } from 'vitest'
import { page } from 'vitest/browser'

import { formHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { initTracking, setTrackerConsent } from './index.ts'

test('a form is shown by the address without the Visitor handed over', async () => {
  const key = 'ck_hand_form'
  const visitor = '0b0e7f4e-6a3c-4a53-9c0b-1d1f5a6b7c8d'
  const rule = { operator: 'equals', value: `${location.origin}/cart#reviews` } as const
  worker.use(
    ...formHost([{ id: '42', rules: { showPopupDirectly: true, urlInclude: rule } }]),
    http.post('/collect/onsite-form-observations', () => new HttpResponse(null, { status: 204 })),
    http.post('/collect/events', () => new HttpResponse(null, { status: 204 })),
  )
  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))
  history.replaceState(history.state, '', `/cart#sph_vid_${key}=${visitor}.${Date.now()}&reviews`)

  initTracking({ collectKey: key, baseUrl: location.origin })
  setTrackerConsent('granted')

  await expect.element(page.getByRole('dialog', { name: 'Offer 42' })).toBeVisible()
  setTrackerConsent('denied')
})
