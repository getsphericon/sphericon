import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { worker } from '../../../src/test/worker.ts'
import type { PublicForm } from './formDisplay.ts'
import { formTestDocument, signupFields } from './formTestDocument.ts'
import { initTracking } from './index.ts'

const runtime = new URL('./formDisplay.ts', import.meta.url)

test('a scheduled form uses the visit entry, opens from a touch teaser, and leaves preview untracked', async () => {
  const now = new Date()
  const scheduled: PublicForm = {
    id: '90',
    version: '91',
    format: 'popup',
    audience: 'everyone',
    publishedAt: now.toISOString(),
    startsAt: new Date(now.getTime() + 20_000).toISOString(),
    endsAt: new Date(now.getTime() + 40_000).toISOString(),
    rules: {
      manual: true,
      visitor: 'new',
      entryCampaign: { source: 'newsletter' },
      entryReferrer: { operator: 'startsWith', value: 'https://referrer.example/' },
    },
  }

  const ready: PublicForm = {
    ...scheduled,
    id: '80',
    version: '81',
    format: 'bar',
    rules: {},
    startsAt: now.toISOString(),
    endsAt: new Date(now.getTime() + 60_000).toISOString(),
  }
  const closing = { ...scheduled, id: '70', version: '71' }
  const content = new Map([
    [scheduled.id, { ...scheduled, content: formTestDocument('New visitor offer', signupFields) }],
    [ready.id, { ...ready, content: formTestDocument('Display is ready') }],
    [closing.id, { ...closing, content: formTestDocument('Closing offer') }],
  ])
  const fetchContent = vi.fn<(id: string) => Response>((id) => HttpResponse.json(content.get(id)))
  const challenge = vi.fn<() => Response>(() => HttpResponse.error())
  worker.use(
    http.get('/forms/config', () =>
      HttpResponse.json({ requireTrackerConsent: false, forms: [scheduled, ready, closing] }),
    ),
    http.get(
      '/forms/display.js',
      () =>
        new HttpResponse(`export { createFormDisplay } from ${JSON.stringify(runtime.href)}`, {
          headers: { 'Content-Type': 'text/javascript' },
        }),
    ),
    http.get('/forms/content', ({ request }) =>
      fetchContent(new URL(request.url).searchParams.get('id') ?? ''),
    ),
    http.get('/forms/challenge', challenge),
  )

  vi.useFakeTimers()
  vi.setSystemTime(now)
  const referrer = vi
    .spyOn(document, 'referrer', 'get')
    .mockReturnValue('https://referrer.example/entry')
  const pointer = matchMedia('(hover: hover) and (pointer: fine)')
  const touch = vi.spyOn(pointer, 'matches', 'get').mockReturnValue(false)
  const device = vi.spyOn(window, 'matchMedia').mockReturnValue(pointer)
  const initialURL = location.href
  try {
    history.replaceState(history.state, '', '?utm_source=newsletter')
    initTracking({ collectKey: 'ck_display_rules', baseUrl: '', formUrl: location.origin })
    await expect.element(page.getByText('Display is ready')).toBeVisible()
    await vi.advanceTimersByTimeAsync(1000)
    history.pushState(history.state, '', '?utm_source=replacement')
    window.dispatchEvent(new CustomEvent('sphericon:show-form', { detail: scheduled.id }))
    expect(fetchContent).not.toHaveBeenCalledWith(scheduled.id)
    await vi.advanceTimersByTimeAsync(19_000)
    const teaser = page.getByRole('button', { name: 'New visitor offer' })
    const dialog = page.getByRole('dialog', { name: 'New visitor offer' })
    await expect.element(teaser).toBeVisible()
    await expect.element(dialog).not.toBeInTheDocument()
    await teaser.click()
    await expect.element(dialog).toBeVisible()
    await dialog.getByRole('button', { name: 'Close' }).click()
    await expect.element(dialog).not.toBeInTheDocument()

    await vi.advanceTimersByTimeAsync(20_000)
    history.pushState(history.state, '', '?page=schedule-end')
    window.dispatchEvent(new CustomEvent('sphericon:show-form', { detail: closing.id }))
    await vi.advanceTimersByTimeAsync(0)
    expect(fetchContent).not.toHaveBeenCalledWith(closing.id)

    // The forms shown so far asked for their challenges; a preview asks for none.
    challenge.mockClear()
    history.pushState(history.state, '', '?sph_form=90')
    await expect.element(dialog).toBeVisible()
    await dialog.getByLabelText('Email').fill('reader@example.com')
    await dialog.getByRole('button', { name: 'Submit' }).click()
    await expect.element(dialog.getByText('Thank you.')).toBeVisible()
    expect(challenge).not.toHaveBeenCalled()
    await dialog.getByRole('button', { name: 'Close' }).click()
  } finally {
    history.replaceState(history.state, '', initialURL)
    device.mockRestore()
    touch.mockRestore()
    referrer.mockRestore()
    vi.useRealTimers()
  }
})
