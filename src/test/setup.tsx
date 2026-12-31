// Global setup for Vitest Browser Mode tests. Loaded once per test file via
// `test.setupFiles` in vite.config.ts.
//
// - Mantine styles so rendered components look/behave like the real app.
// - i18n init so `t(($) => $.x)` translation keys resolve to English strings.
import '@mantine/core/styles.css'
import '@mantine/notifications/styles.css'
import '@mantine/tiptap/styles.css'
import '@mantine/data-grid/styles.css'
import '@xyflow/react/dist/style.css'
import '../i18n.ts'
import { faker } from '@faker-js/faker'
import { QueryClient } from '@tanstack/react-query'
import { createMemoryHistory } from '@tanstack/react-router'
import { http, HttpResponse } from 'msw'
import { afterEach, beforeAll, beforeEach } from 'vitest'
import { cleanup } from 'vitest-browser-react'
import { page, userEvent } from 'vitest/browser'

import { createAppRouter } from '../router.ts'
import { takeUnplanned } from './answers.ts'
import { checkMockExchange } from './mockContract.ts'
import { settled } from './queryClients.ts'
import { worker } from './worker.ts'

// A route object gets its `to`, `fullPath` and parent when a router is built over the generated
// tree (the app builds one in src/main.tsx); tests read them off the routes they import.
createAppRouter(new QueryClient(), createMemoryHistory())

// A native dialog blocks the page, so Vitest answers it with a default (confirm is false) and only
// warns. The app asks through Mantine modals; one that does not fails the test that opened it.
for (const name of ['alert', 'confirm', 'prompt', 'print'] as const) {
  window[name] = () => {
    throw new Error(`window.${name}() blocks the page: the app asks through a Mantine modal`)
  }
}

// MSW answers a request without a handler with a 500 and only logs it, which the app may
// swallow. Record each one and fail the test that made it; handlers are dropped after every test.
const unhandled: string[] = []
const recording: Promise<void>[] = []

async function recordUnhandled(frame: { getUnhandledMessage: () => Promise<string> }) {
  unhandled.push(await frame.getUnhandledMessage())
}

function isApiFrame({ data }: { data: unknown }) {
  if (typeof data !== 'object' || data === null || !('request' in data)) {
    return false
  }
  const { request } = data
  if (!(request instanceof Request)) {
    return false
  }
  const { pathname } = new URL(request.url)
  return pathname.startsWith('/ui/') || pathname.startsWith('/ui-staff/')
}

// MSW supplies fresh copies of both messages, even when the handler read the body.
// Record failures here so a component that handles a failed request cannot swallow one.
const violations: string[] = []
worker.events.on('response:mocked', ({ request, response }) => {
  recording.push(
    checkMockExchange(request, response).catch((error: unknown) => {
      violations.push(String(error))
    }),
  )
})

// The generated factories fill the fields a test does not name. The same seed and the same "now" give
// the same values on every run, so a failure repeats.
faker.setDefaultRefDate('2026-01-01T00:00:00Z')
beforeEach(() => {
  faker.seed(1)
})

beforeAll(async () =>
  worker.start({
    quiet: true,
    onUnhandledFrame: ({ frame, defaults }) => {
      // Page assets and the analytics package's own traffic are not the app's API.
      if (!isApiFrame(frame)) {
        frame.passthrough()
        return
      }
      recording.push(recordUnhandled(frame))
      defaults.error()
    },
  }),
)
// A test may end before its own requests have reached the worker. The worker takes requests in
// the order the page made them, so a request answered by a handler of its own has passed every
// earlier one: wait for that, then for the unmocked ones to be recorded, while the test's handlers
// are still installed (or they would be answered by the next test's handlers and reported there).
// The page is unmounted first: vitest-browser-react only does it before the next test, and a page
// still mounted makes new requests on its own (a cleared query cache reads everything again),
// which would reach the worker after its handlers are reset.
const FLUSH_PATH = '/__flush'
// The viewport the file starts at. A test that needs another width sets it; it is put back after
// the test, so no later test runs at the size an earlier one left.
const VIEWPORT = { width: window.innerWidth, height: window.innerHeight }
afterEach(async () => {
  await cleanup()
  // Playwright's pointer stays where the last test left it. A hover (a tooltip's) would then
  // open on whatever the next test renders under it, and a link would load its page ahead, so the
  // pointer goes back to the corner. `unhover` leaves it in the middle of the body, where a wider
  // page has its menu.
  // Forced: the body needs no actionability checks, which cost a round trip each.
  await userEvent.hover(document.body, { force: true, position: { x: 0, y: 0 } })
  if (window.innerWidth !== VIEWPORT.width || window.innerHeight !== VIEWPORT.height) {
    await page.viewport(VIEWPORT.width, VIEWPORT.height)
  }
  // What a test left in the browser's storage (a sidebar it hid or resized) is not the next one's.
  localStorage.clear()
  await settled()
  worker.use(http.get(FLUSH_PATH, () => new HttpResponse(null)))
  await fetch(FLUSH_PATH)
  await Promise.all(recording.splice(0))
  worker.resetHandlers()
  const messages = unhandled.splice(0).map((message) => `unmocked request:\n${message}`)
  messages.push(...violations.splice(0))
  // A request a fake planned no answer for (src/test/answers.ts) fails the test the same way.
  messages.push(...takeUnplanned().map((message) => `unplanned request: ${message}`))
  if (messages.length > 0) {
    throw new Error(messages.join('\n'))
  }
})

// The worker is never stopped: `worker.stop()` hangs while a never-resolving request (the
// loading-state tests) is pending, and the page teardown drops the worker anyway.
