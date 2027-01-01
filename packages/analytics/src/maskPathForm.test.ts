import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import {
  expectAcceptedThenClose,
  fillOffer,
  signupHandlers,
  submitOffer,
} from '../../../src/test/signupOffer.ts'
import { formHost } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { initTracking, setTrackerConsent } from './index.ts'

const ORIGIN = location.origin

const maskPath = (url: URL) => url.pathname.replace(/^\/invitations\/[^/]+/, '/invitations/:token')

// A rule on the page reads the real address, and one on the entry referrer the kept one: the popup opens
// only if both do.
test('a form shown on a masked page reports and submits the masked addresses', async () => {
  const observed: unknown[] = []
  const submitted: unknown[] = []
  const key = 'ck_mask_form'
  worker.use(
    ...signupHandlers,
    ...formHost([
      {
        id: '41',
        rules: {
          showPopupDirectly: true,
          urlInclude: { operator: 'contains', value: '/invitations/t0ken' },
          entryReferrer: { operator: 'contains', value: '/invitations/:token' },
        },
      },
    ]),
    http.post('/collect/onsite-form-observations', async ({ request }) => {
      observed.push(await request.json())
      return new HttpResponse(null, { status: 204 })
    }),
    http.post('/forms/submissions', async ({ request }) => {
      submitted.push(await request.json())
      return HttpResponse.json({ outcome: 'accepted' })
    }),
    http.post('/collect/events', () => new HttpResponse(null, { status: 204 })),
  )
  const originalURL = location.href
  onTestFinished(() => history.replaceState(history.state, '', originalURL))
  history.replaceState(history.state, '', '/invitations/t0ken')
  const referrer = vi
    .spyOn(document, 'referrer', 'get')
    .mockReturnValue(`${ORIGIN}/invitations/0ther`)
  onTestFinished(() => referrer.mockRestore())

  initTracking({ collectKey: key, baseUrl: ORIGIN, maskPath })
  setTrackerConsent('granted')
  await expect.element(page.getByRole('dialog', { name: 'Offer 41' })).toBeVisible()
  await fillOffer('41')
  await submitOffer('41')
  await expectAcceptedThenClose('41')

  const context = {
    page: `${ORIGIN}/invitations/:token`,
    entryReferrer: `${ORIGIN}/invitations/:token`,
  }
  await expect.poll(() => submitted).toEqual([expect.objectContaining({ context })])
  expect(observed).toContainEqual(expect.objectContaining({ kind: 'shown', context }))
  const requested = JSON.stringify([observed, submitted])
  const stored = JSON.stringify(localStorage)
  expect(requested).not.toMatch(/t0ken|0ther/)
  expect(stored).not.toMatch(/t0ken|0ther/)
  setTrackerConsent('denied')
})
