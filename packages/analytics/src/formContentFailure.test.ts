import { expect, onTestFinished, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { formDisplayHandler, stubPointer } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import type { PublicForm } from './formDisplay.ts'
import { formTestConfig, formTestResponse } from './formTestConfig.ts'
import { formTestDocument } from './formTestDocument.ts'
import { initTracking } from './index.ts'

type Answer = (id: string, signal?: AbortSignal | null) => Promise<Response>

const loaded: Answer = async (id) =>
  Promise.resolve(formTestResponse({ id, version: `${id}-v1`, content: formTestDocument(id) }))
const refused =
  (status: number): Answer =>
  async () =>
    Promise.resolve(formTestResponse({ status, title: 'Refused' }, { status }))
const offline: Answer = async () => Promise.reject(new TypeError('offline'))
const hung: Answer = async (_id, signal) =>
  new Promise((_resolve, reject) => {
    signal?.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')))
  })
const unreadable: Answer = async () =>
  Promise.resolve(formTestResponse({ id: 'another', version: 'another-v1', content: {} }))

// Each form belongs to the page whose URL ends with its name.
function formOn(name: string, rules: PublicForm['rules'] = {}, id = name): PublicForm {
  return {
    id,
    version: `${id}-v1`,
    audience: 'everyone',
    format: 'popup',
    publishedAt: '2026-12-01T00:00:00Z',
    requireVerifiedAddress: false,
    rules: {
      showPopupDirectly: true,
      urlInclude: { operator: 'wildcard', value: `*#${name}` },
      ...rules,
    },
  }
}

// A Form host that gives each form's planned answers in turn, then its content; takeRequested returns
// the forms whose content was asked for since the last call.
function formHost(forms: PublicForm[], answers: Record<string, Answer[]>) {
  let requested: string[] = []
  return {
    fetch: async (url: URL, options?: RequestInit): Promise<Response> => {
      if (url.pathname === '/forms/config') {
        return formTestConfig({ requireTrackerConsent: true, sites: [], forms }, '0')
      }
      // A shown form asks for its challenge; nothing here submits one.
      if (url.pathname !== '/forms/content') {
        return new Response(null, { status: 503 })
      }
      const id = url.searchParams.get('id') ?? ''
      requested.push(id)
      return (answers[id]?.shift() ?? loaded)(id, options?.signal)
    },
    takeRequested: () => {
      const taken = requested
      requested = []
      return taken
    },
  }
}

async function advance(seconds: number): Promise<void> {
  await vi.advanceTimersByTimeAsync(seconds * 1000)
}

async function openPage(name: string): Promise<void> {
  history.pushState(history.state, '', `#${name}`)
  await advance(0)
}

async function scroll(): Promise<void> {
  window.dispatchEvent(new Event('scroll'))
  await advance(0)
}

async function leavePage(): Promise<void> {
  document.dispatchEvent(new MouseEvent('mouseout', { clientY: 0 }))
  await advance(0)
}

async function callForm(id: string): Promise<void> {
  window.dispatchEvent(new CustomEvent('sphericon:show-form', { detail: id }))
  await advance(0)
}

async function expectShownThenClose(name: string): Promise<void> {
  const dialog = page.getByRole('dialog', { name })
  await expect.element(dialog).toBeVisible()
  await dialog.getByRole('button', { name: 'Close' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
}

test('asks once more for content that failed to load, then waits for the next configuration', async () => {
  vi.useFakeTimers()
  stubPointer(true)
  const initialURL = location.href
  const opener = document.createElement('button')
  opener.id = 'opener'
  document.body.append(opener)
  onTestFinished(() => {
    opener.remove()
    history.replaceState(history.state, '', initialURL)
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  const forms = [
    formOn('flaky'),
    formOn('hung'),
    formOn('offline'),
    formOn('busy'),
    formOn('gone', { priority: 'high', exitIntent: true }),
    formOn('gone', { exitIntent: true }, 'gone-next'),
    formOn('unreadable'),
    formOn('click', { clickSelector: '#opener' }),
    formOn('call', { manual: true }),
    formOn('exit', { exitIntent: true }),
  ]
  const answers: Record<string, Answer[]> = {
    flaky: [refused(500)],
    hung: [hung],
    offline: [offline, offline],
    busy: [refused(503)],
    gone: [refused(404)],
    unreadable: [unreadable],
    click: [refused(502), offline],
    call: [refused(429)],
    exit: [offline, offline],
  }
  const { fetch, takeRequested } = formHost(forms, answers)
  vi.stubGlobal('fetch', fetch)
  worker.use(formDisplayHandler)
  initTracking({ collectKey: 'ck_form_failure', baseUrl: '', formUrl: location.origin })
  await advance(0)

  // One failure costs the visitor about a second, however much they scroll meanwhile.
  await openPage('flaky')
  // The display code loads in real time.
  await vi.waitFor(() => expect(takeRequested()).toEqual(['flaky']))
  await scroll()
  expect(takeRequested()).toEqual([])
  await advance(1.5)
  await expectShownThenClose('flaky')
  expect(takeRequested()).toEqual(['flaky'])

  await openPage('hung')
  await advance(4.9)
  expect(takeRequested()).toEqual(['hung'])
  await advance(1.6)
  await expectShownThenClose('hung')
  expect(takeRequested()).toEqual(['hung'])

  // After the second failure only a new configuration asks again.
  await openPage('offline')
  await advance(1.5)
  expect(takeRequested()).toEqual(['offline', 'offline'])
  await scroll()
  await advance(5)
  expect(takeRequested()).toEqual([])
  await advance(60)
  await expectShownThenClose('offline')
  expect(takeRequested()).toEqual(['offline'])

  // An overloaded host is left alone until then.
  await openPage('busy')
  await advance(1.5)
  await scroll()
  expect(takeRequested()).toEqual(['busy'])
  await advance(60)
  await expectShownThenClose('busy')
  expect(takeRequested()).toEqual(['busy'])

  // A refused or unreadable version is not asked for again, and the next form takes its place.
  await openPage('gone')
  await leavePage()
  await expectShownThenClose('gone-next')
  expect(takeRequested()).toEqual(['gone', 'gone-next'])
  await openPage('unreadable')
  await scroll()
  await advance(61)
  await scroll()
  expect(takeRequested()).toEqual(['unreadable'])

  // A form asked for at one moment does not open at a later one: the visitor asks again.
  await openPage('click')
  opener.click()
  await advance(1.5)
  expect(takeRequested()).toEqual(['click', 'click'])
  await advance(61)
  await scroll()
  expect(takeRequested()).toEqual([])
  opener.click()
  await expectShownThenClose('click')

  await openPage('call')
  await callForm('call')
  await advance(1.5)
  expect(takeRequested()).toEqual(['click', 'call'])
  await callForm('call')
  await expectShownThenClose('call')

  await openPage('exit')
  await leavePage()
  await advance(61)
  await scroll()
  expect(takeRequested()).toEqual(['call', 'exit', 'exit'])
  await leavePage()
  await expectShownThenClose('exit')
  expect(takeRequested()).toEqual(['exit'])
})
