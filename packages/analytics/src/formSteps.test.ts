import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { formDisplayHandler } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { formChallenge, formTestDocument, signupFields } from './formTestDocument.ts'
import type { OnsiteFormObservationInput } from './generated/collect/models.ts'
import { initTracking, setTrackerConsent } from './index.ts'

test('reports each step reached once per filling and dates a retry anew', async () => {
  const observations: OnsiteFormObservationInput[] = []
  worker.use(
    http.get('/forms/config', () =>
      HttpResponse.json({
        requireTrackerConsent: true,
        sites: [],
        forms: [
          {
            id: '53',
            version: '84',
            audience: 'everyone',
            format: 'popup',
            rules: { showPopupDirectly: true },
          },
        ],
      }),
    ),
    formDisplayHandler,
    http.get('/forms/content', () =>
      HttpResponse.json({
        id: '53',
        version: '84',
        content: formTestDocument('Step signup', signupFields),
      }),
    ),
    http.get('/forms/challenge', formChallenge),
    http.post('/forms/submissions', () => HttpResponse.json({ outcome: 'accepted' })),
    // The first attempt fails, so the client sends that observation again.
    http.post<never, OnsiteFormObservationInput>(
      '/collect/onsite-form-observations',
      async ({ request }) => {
        observations.push(await request.json())
        return new HttpResponse(null, { status: 503 })
      },
      { once: true },
    ),
    http.post<never, OnsiteFormObservationInput>(
      '/collect/onsite-form-observations',
      async ({ request }) => {
        observations.push(await request.json())
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  initTracking({ collectKey: 'ck_form_steps', baseUrl: location.origin })
  setTrackerConsent('granted')
  const dialog = page.getByRole('dialog', { name: 'Step signup' })
  await dialog.getByRole('textbox', { name: 'Email' }).fill('visitor@example.com')
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await expect.element(dialog.getByText('Thank you.')).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect.element(dialog).not.toBeInTheDocument()

  // A retry reuses the ID, so the distinct observations are those of the filling. Those sent together
  // arrive in either order.
  const reported = () =>
    [...new Map(observations.map((item) => [item.clientEventId, item])).values()]
      .map(({ kind, step }) => `${kind} ${step}`)
      .toSorted()
  await expect.poll(reported).toEqual(['reached capture', 'reached success', 'shown capture'])
  const retried = () =>
    observations.find(
      (item, index) =>
        observations.findIndex((other) => other.clientEventId === item.clientEventId) < index,
    )
  await expect.poll(retried, { timeout: 5000 }).toEqual(expect.anything())
  const retry = retried()
  const first = observations.find((item) => item.clientEventId === retry?.clientEventId)
  expect(retry?.occurredAt).toBe(first?.occurredAt)
  expect(Date.parse(retry?.sentAt ?? '')).toBeGreaterThan(Date.parse(first?.sentAt ?? ''))
  setTrackerConsent('denied')
})
