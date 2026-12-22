import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { worker } from '../../../src/test/worker.ts'
import type { PublicForm } from './formDisplay.ts'
import { formTestDocument } from './formTestDocument.ts'
import { initTracking, setTrackerConsent, track } from './index.ts'

const runtime = new URL('./formDisplay.ts', import.meta.url)

// Each form belongs to the pages whose URL names it, so every navigation tries one set of rules.
function formOn(name: string, rules: PublicForm['rules']): PublicForm {
  return {
    id: name,
    version: `${name}-v1`,
    audience: 'everyone',
    format: 'popup',
    publishedAt: '2026-12-01T00:00:00Z',
    rules: {
      showPopupDirectly: true,
      urlInclude: { operator: 'contains', value: `#${name}` },
      ...rules,
    },
  }
}

function openPage(name: string): void {
  window.scrollTo(0, 0)
  history.pushState(history.state, '', `#${name}`)
}

function leavePage(): void {
  document.dispatchEvent(new MouseEvent('mouseout', { clientY: 0 }))
}

function scrollToEnd(): void {
  window.scrollTo(0, document.body.scrollHeight)
  window.dispatchEvent(new Event('scroll'))
}

async function advance(seconds: number): Promise<void> {
  await vi.advanceTimersByTimeAsync(seconds * 1000)
}

// Fires exit intent on the page and lets the runtime act on it.
async function openPageAndLeave(name: string): Promise<void> {
  openPage(name)
  leavePage()
  await advance(0)
}

async function expectShownThenClose(name: string): Promise<void> {
  const dialog = page.getByRole('dialog', { name })
  await expect.element(dialog).toBeVisible()
  await dialog.getByRole('button', { name: 'Close' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
}

test('shows a form on the first of its triggers that fires, and only while its conditions hold', async () => {
  vi.useFakeTimers()
  const pointer = matchMedia('(hover: hover) and (pointer: fine)')
  const fine = vi.spyOn(pointer, 'matches', 'get').mockReturnValue(false)
  const media = vi.spyOn(window, 'matchMedia').mockReturnValue(pointer)
  const initialURL = location.href
  const tall = document.createElement('div')
  tall.style.height = '5000px'
  document.body.append(tall)
  onTestFinished(() => {
    tall.remove()
    history.replaceState(history.state, '', initialURL)
    media.mockRestore()
    fine.mockRestore()
    vi.useRealTimers()
  })

  const forms = [
    formOn('phone', { delaySeconds: 10, exitIntent: true }),
    formOn('desktop', { delaySeconds: 10, exitIntent: true }),
    formOn('scroll-first', { delaySeconds: 60, scrollPercent: 50 }),
    formOn('delay-first', { delaySeconds: 5, scrollPercent: 50 }),
    formOn('plain', {}),
    formOn('excluded', {
      exitIntent: true,
      urlExclude: { operator: 'contains', value: '#excluded' },
    }),
    formOn('phone-only', { exitIntent: true, device: 'mobile' }),
    { ...formOn('scheduled', { exitIntent: true }), startsAt: '2100-01-01T00:00:00Z' },
    { ...formOn('subscribers', { exitIntent: true }), audience: 'known' as const },
    formOn('event-only', { event: 'added_to_cart' }),
    formOn('event-delay', { event: 'added_to_cart', delaySeconds: 5 }),
    formOn('on-click', { manual: true, clickSelector: '#opener', delaySeconds: 1 }),
    formOn('by-call', { manual: true, exitIntent: true, delaySeconds: 1 }),
    formOn('event-consented', { event: 'added_to_cart', delaySeconds: 60 }),
    formOn('fourth-page', { minPages: 4, exitIntent: true }),
  ]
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
        content: formTestDocument(id),
      })
    }),
    http.post('/forms/audience', () => HttpResponse.json([])),
    http.post('*/collect/*', () => HttpResponse.error()),
  )
  initTracking({ collectKey: 'ck_form_triggers', baseUrl: '', formUrl: location.origin })
  await advance(0)

  // On a phone exit intent never fires, and the delay shows the form on its own.
  openPage('phone')
  leavePage()
  await advance(9)
  expect(requested).toEqual([])
  await advance(1)
  await expectShownThenClose('phone')

  fine.mockReturnValue(true)
  openPage('desktop')
  leavePage()
  await expectShownThenClose('desktop')

  openPage('scroll-first')
  scrollToEnd()
  await expectShownThenClose('scroll-first')

  openPage('delay-first')
  await advance(5)
  await expectShownThenClose('delay-first')

  openPage('plain')
  await expectShownThenClose('plain')

  await openPageAndLeave('excluded')
  await openPageAndLeave('phone-only')
  await openPageAndLeave('scheduled')
  await openPageAndLeave('subscribers')

  // Without Tracker consent the Event never fires; the other triggers still do.
  openPage('event-only')
  track('added_to_cart')
  await advance(1)
  openPage('event-delay')
  track('added_to_cart')
  await advance(5)
  await expectShownThenClose('event-delay')

  openPage('on-click')
  await advance(2)
  openPage('by-call')
  leavePage()
  await advance(2)
  window.dispatchEvent(new CustomEvent('sphericon:show-form', { detail: 'by-call' }))
  await expectShownThenClose('by-call')

  setTrackerConsent('granted')
  openPage('event-consented')
  track('added_to_cart')
  await expectShownThenClose('event-consented')

  // The visit's third page since the consent is one short of the condition, the fourth meets it.
  await openPageAndLeave('fourth-page')
  openPage('fourth-page-again')
  leavePage()
  await expectShownThenClose('fourth-page')

  expect(requested).toEqual([
    'phone',
    'desktop',
    'scroll-first',
    'delay-first',
    'plain',
    'event-delay',
    'by-call',
    'event-consented',
    'fourth-page',
  ])
})
