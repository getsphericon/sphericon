import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { worker } from '../../../src/test/worker.ts'
import { formTestDocument } from './formTestDocument.ts'
import { initTracking, setTrackerConsent } from './index.ts'

const runtime = new URL('./formDisplay.ts', import.meta.url)
const form = {
  id: '51',
  version: '82',
  audience: 'anonymous',
  format: 'popup',
  rules: {
    urlInclude: { operator: 'contains', value: '#offers' },
    entryCampaign: { source: 'newsletter' },
  },
}

test('reconsiders URL rules on pushState without refreshing fresh configuration', async () => {
  const key = 'ck_route_form'
  const configURL = `${location.origin}/forms/config?key=${key}`
  const fetchConfig = vi.fn<(url: string) => Response>(() =>
    HttpResponse.json({
      requireTrackerConsent: true,
      forms: [
        form,
        { ...form, id: '52', version: '83', rules: { ...form.rules, priority: 'low' } },
      ],
    }),
  )
  const fetchContent = vi.fn<() => Response>(() =>
    HttpResponse.json({
      id: form.id,
      version: form.version,
      content: formTestDocument('Current offers'),
    }),
  )
  worker.use(
    http.get('/forms/config', ({ request }) => fetchConfig(request.url)),
    http.get(
      '/forms/display.js',
      () =>
        new HttpResponse(`export { createFormDisplay } from ${JSON.stringify(runtime.href)}`, {
          headers: { 'Content-Type': 'text/javascript' },
        }),
    ),
    http.get('/forms/content', fetchContent),
  )
  initTracking({ collectKey: key, baseUrl: '', formUrl: location.origin })
  await vi.waitFor(() => expect(fetchConfig.mock.calls).toEqual([[configURL]]))
  expect(fetchContent).not.toHaveBeenCalled()

  const initialURL = location.href
  history.pushState(history.state, '', '?sph_lit=tracked-link#offers')
  try {
    const dialog = page.getByRole('dialog', { name: 'Current offers' })
    await expect.element(dialog).toBeVisible()
    expect(fetchConfig.mock.calls).toEqual([[configURL]])
    await dialog.getByRole('button', { name: 'Close' }).click()
    await expect.element(dialog).not.toBeInTheDocument()
    const fetchAfterClose = vi.spyOn(window, 'fetch')
    try {
      setTrackerConsent('denied')
      expect(location.search).toBe('')
      expect(fetchAfterClose).not.toHaveBeenCalled()
    } finally {
      fetchAfterClose.mockRestore()
    }
  } finally {
    history.replaceState(history.state, '', initialURL)
  }
})
