import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { worker } from '../../../src/test/worker.ts'
import type { PublicForm } from './formDisplay.ts'
import { formTestConfig } from './formTestConfig.ts'
import { formTestDocument } from './formTestDocument.ts'
import { initTracking } from './index.ts'

const runtime = new URL('./formDisplay.ts', import.meta.url)
const delayed: PublicForm = {
  id: '51',
  version: '82',
  audience: 'everyone',
  format: 'popup',
  publishedAt: '2026-12-01T00:00:00Z',
  rules: { delaySeconds: 30 },
}
const replacement = { ...delayed, version: '83' }

function config(forms: PublicForm[], age = '0'): Response {
  return formTestConfig({ requireTrackerConsent: true, forms }, age)
}

test('discovers new versions on a visible tab and keeps open content while a stopped version stays closed', async () => {
  vi.useFakeTimers()
  const visibility = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('visible')
  const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
  const key = 'ck_refresh_forms'
  const configURL = `${location.origin}/forms/config?key=${key}`
  const contentURL = `${location.origin}/forms/content?key=${key}&id=${replacement.id}&version=${replacement.version}`
  const initial = [configURL, 'default']
  const refresh = [configURL, 'no-cache']
  const fetchConfig = vi
    .fn<FormFetch>()
    .mockResolvedValueOnce(config([], '50'))
    .mockResolvedValueOnce(config([delayed], '50'))
    .mockResolvedValueOnce(config([], '40'))
    .mockRejectedValueOnce(new TypeError('offline'))
    .mockResolvedValueOnce(config([replacement]))
    .mockResolvedValueOnce(config([{ ...replacement, version: '84' }]))
  const fetchContent = vi.fn<FormFetch>().mockResolvedValue(
    Response.json({
      id: replacement.id,
      version: replacement.version,
      content: formTestDocument('Published after reconnecting'),
    }),
  )
  vi.stubGlobal('fetch', mockFormFetch(fetchConfig, fetchContent))
  worker.use(
    http.get(
      '/forms/display.js',
      () =>
        new HttpResponse(`export { createFormDisplay } from ${JSON.stringify(runtime.href)}`, {
          headers: { 'Content-Type': 'text/javascript' },
        }),
    ),
  )
  try {
    initTracking({ collectKey: key, baseUrl: '', formUrl: location.origin })
    await vi.advanceTimersByTimeAsync(10_000)
    expect(fetchConfig.mock.calls).toEqual([initial, refresh])
    await vi.advanceTimersByTimeAsync(20_001)
    expect(fetchConfig.mock.calls).toEqual([initial, refresh, refresh])
    expect(fetchContent).not.toHaveBeenCalled()

    visibility.mockReturnValue('hidden')
    hidden.mockReturnValue(true)
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.advanceTimersByTimeAsync(20_000)
    expect(fetchConfig.mock.calls).toEqual([initial, refresh, refresh])

    visibility.mockReturnValue('visible')
    hidden.mockReturnValue(false)
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.advanceTimersByTimeAsync(0)
    expect(fetchConfig.mock.calls).toEqual([initial, refresh, refresh, refresh])
    expect(fetchContent).not.toHaveBeenCalled()

    await vi.advanceTimersByTimeAsync(1000)
    await vi.waitFor(() => expect(fetchContent.mock.calls).toEqual([[contentURL, undefined]]))
    const dialog = page.getByRole('dialog', { name: 'Published after reconnecting' })
    await expect.element(dialog).toBeVisible()

    await vi.advanceTimersByTimeAsync(60_000)
    expect(fetchConfig.mock.calls).toEqual([initial, refresh, refresh, refresh, refresh, refresh])
    expect(fetchContent.mock.calls).toEqual([[contentURL, undefined]])
    await expect.element(dialog).toBeVisible()
    await dialog.getByRole('button', { name: 'Close' }).click()
  } finally {
    vi.useRealTimers()
    vi.unstubAllGlobals()
    visibility.mockRestore()
    hidden.mockRestore()
  }
})

type FormFetch = (url: string, cache: RequestCache | undefined) => Promise<Response>

function mockFormFetch(getConfig: FormFetch, getContent: FormFetch) {
  return async (url: URL, options: RequestInit): Promise<Response> => {
    // A shown form asks for its challenge; nothing here submits one.
    if (url.pathname === '/forms/challenge') {
      return new Response(null, { status: 503 })
    }
    return (url.pathname === '/forms/config' ? getConfig : getContent)(url.href, options.cache)
  }
}
