import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { worker } from '../../../src/test/worker.ts'
import { formTestDocument } from './formTestDocument.ts'
import { initTracking } from './index.ts'

const runtime = new URL('./formDisplay.ts', import.meta.url)

test('picks the highest-priority overlay and breaks ties by latest publication', async () => {
  const form = { audience: 'everyone', format: 'popup' }
  const forms = [
    {
      ...form,
      id: '1',
      version: '11',
      publishedAt: '2026-12-04T00:00:00Z',
      rules: { priority: 'low' },
    },
    { ...form, id: '2', version: '12', publishedAt: '2026-12-03T00:00:00Z', rules: {} },
    {
      ...form,
      id: '3',
      version: '13',
      publishedAt: '2026-12-01T00:00:00Z',
      rules: { priority: 'high' },
    },
    {
      ...form,
      id: '4',
      version: '14',
      publishedAt: '2026-12-02T00:00:00Z',
      rules: { priority: 'high', closeFrequency: 'nextVisit' },
    },
  ]
  const requested: string[] = []
  let published = forms
  worker.use(
    http.get('/forms/config', () => {
      return HttpResponse.json(
        { requireTrackerConsent: true, forms: published },
        { headers: { Age: '59' } },
      )
    }),
    http.get(
      '/forms/display.js',
      () =>
        new HttpResponse(`export { createFormDisplay } from ${JSON.stringify(runtime.href)}`, {
          headers: { 'Content-Type': 'text/javascript' },
        }),
    ),
    http.get('/forms/content', ({ request }) => {
      const query = new URL(request.url).searchParams
      const id = query.get('id')
      const version = query.get('version')
      requested.push(`${id}:${version}`)
      return HttpResponse.json({
        id,
        version,
        content: formTestDocument(`Form ${id}`),
      })
    }),
  )
  initTracking({ collectKey: 'ck_form_history', baseUrl: '', formUrl: location.origin })
  const initialURL = location.href
  const dialog = page.getByRole('dialog', { name: 'Form 4' })
  await expect.element(dialog).toBeVisible()
  await dialog.getByRole('button', { name: 'Close' }).click()
  window.dispatchEvent(new Event('scroll'))
  await expect.element(page.getByRole('dialog')).not.toBeInTheDocument()
  expect(requested).toEqual(['4:14'])
  published = forms.map((entry) => ({ ...entry, version: `${entry.version}1` }))
  vi.setSystemTime(Date.now() + 2_000)
  try {
    history.pushState(history.state, '', '#another-page')
    const next = page.getByRole('dialog', { name: 'Form 3' })
    await expect.element(next).toBeVisible()
    await next.getByRole('button', { name: 'Close' }).click()
    expect(requested).toEqual(['4:14', '3:131'])
    expect(document.cookie).not.toContain('om_vid_ck_form_history=')
  } finally {
    vi.useRealTimers()
    history.replaceState(history.state, '', initialURL)
  }
})
