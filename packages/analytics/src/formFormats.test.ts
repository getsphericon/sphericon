import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page } from 'vitest/browser'

import { worker } from '../../../src/test/worker.ts'
import { formTestDocument } from './formTestDocument.ts'
import { initTracking } from './index.ts'

test('bars and placements are available beside the winning overlay', async () => {
  const runtime = new URL('./formDisplay.ts', import.meta.url)
  const form = { audience: 'everyone', publishedAt: '2026-12-01T00:00:00Z' }
  const forms = [
    { ...form, id: '1', version: '11', format: 'bar', rules: {} },
    {
      ...form,
      id: '2',
      version: '12',
      format: 'embedded',
      rules: { priority: 'low', placement: 'offers' },
    },
    {
      ...form,
      id: '3',
      version: '13',
      format: 'embedded',
      rules: {
        priority: 'high',
        placement: 'offers',
        delaySeconds: 60,
        exitIntent: true,
        minPages: 10,
      },
    },
    { ...form, id: '4', version: '14', format: 'slide-in', rules: { priority: 'high' } },
    { ...form, id: '5', version: '15', format: 'popup', rules: {} },
  ]
  const placement = document.createElement('section')
  placement.setAttribute('aria-label', 'Offers')
  placement.dataset.sphericonPlacement = 'offers'
  document.body.append(placement)
  const requested: string[] = []
  worker.use(
    http.get('/forms/config', () => HttpResponse.json({ requireTrackerConsent: true, forms })),
    http.get(
      '/forms/display.js',
      () =>
        new HttpResponse(`export { createFormDisplay } from ${JSON.stringify(runtime.href)}`, {
          headers: { 'Content-Type': 'text/javascript' },
        }),
    ),
    http.get('/forms/content', ({ request }) => {
      const query = new URL(request.url).searchParams
      const id = query.get('id') ?? ''
      requested.push(id)
      return HttpResponse.json({
        id,
        version: query.get('version'),
        content: formTestDocument(`Form ${id}`),
      })
    }),
  )

  try {
    initTracking({ collectKey: 'ck_form_formats', baseUrl: '', formUrl: location.origin })
    const slideIn = page.getByRole('dialog', { name: 'Form 4' })
    await expect.element(slideIn).toBeVisible()
    await expect.element(page.getByText('Form 1')).toBeVisible()
    await expect
      .element(page.getByRole('region', { name: 'Offers' }).getByText('Form 3'))
      .toBeVisible()
    await slideIn.getByRole('button', { name: 'Close' }).click()
    await expect.element(slideIn).not.toBeInTheDocument()
    expect(requested.toSorted()).toEqual(['1', '3', '4'])
  } finally {
    placement.remove()
  }
})
