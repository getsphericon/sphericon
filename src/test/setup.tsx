// Global setup for Vitest Browser Mode tests. Loaded once per test file via
// `test.setupFiles` in vite.config.ts.
//
// - Mantine styles so rendered components look/behave like the real app.
// - i18n init so `t(($) => $.x)` translation keys resolve to English strings.
import '@mantine/core/styles.css'
import '@mantine/notifications/styles.css'
import '@xyflow/react/dist/style.css'
import '../i18n.ts'
import { QueryClient } from '@tanstack/react-query'
import { createMemoryHistory } from '@tanstack/react-router'
import { http, HttpResponse } from 'msw'
import { afterEach, beforeAll, beforeEach } from 'vitest'
import { cleanup } from 'vitest-browser-react'
import { userEvent } from 'vitest/browser'

import { client } from '../generated/site/client.gen.ts'
import {
  handleSiteAuthSigninProviders,
  handleSiteBrandKitGet,
  handleSiteIdentitiesList,
  handleSiteLegalDocumentsSignupItems,
  handleSiteOptionalConsentsList,
  handleSitePasskeyLoginBegin,
  handleSitePasskeysList,
  handleSiteUserGetMe,
} from '../generated/site/msw.gen.ts'
import { client as staffClient } from '../generated/staff/client.gen.ts'
import { client as staffeeClient } from '../generated/staffee/client.gen.ts'
import { createAppRouter } from '../router.ts'
import { TIMESTAMPS, UNSAVED_BRAND_KIT } from './payloads.ts'
import { problem } from './problem.ts'
import { settled } from './queryClients.ts'
import { worker } from './worker.ts'

// The app pins the generated client's base URL in src/main.tsx; mirror it here.
client.setConfig({ baseUrl: '/site' })
staffClient.setConfig({ baseUrl: '/staff' })
staffeeClient.setConfig({ baseUrl: '/staff' })

// A route object gets its `to`, `fullPath` and parent when a router is built over the generated
// tree (the app builds one in src/main.tsx); tests read them off the routes they import.
createAppRouter(new QueryClient(), createMemoryHistory())

// A navigation animates through a View Transition in the app. One still running when a test changes
// the viewport is aborted, and the browser rejects it as an unhandled error that fails the run
// whichever test is current. Tests navigate without it, as the router does in a browser without the
// API (router-core checks that document.startViewTransition is a function).
Object.defineProperty(document, 'startViewTransition', { value: undefined, configurable: true })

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
  return pathname.startsWith('/site/') || pathname.startsWith('/staff/')
}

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
// The default answers of reads many pages make; a test about one installs its own handler over it.
beforeEach(() => {
  worker.use(
    // Every page with a message editor reads the Workspace's Brand kit.
    handleSiteBrandKitGet({ body: UNSAVED_BRAND_KIT }),
    // The login and sign-up pages ask which Sign-in providers are enabled; by default none are.
    handleSiteAuthSigninProviders({ body: { items: [] } }),
    // The sign-up form asks the Sign-up items in effect; by default the Instance has none.
    handleSiteLegalDocumentsSignupItems({ body: { items: [] } }),
    // Account settings list the optional consents in effect; by default the Instance has none.
    handleSiteOptionalConsentsList({ body: { items: [] } }),
    // The account security page lists the User's Linked identities; by default there are none,
    // and a password to prove a link with.
    handleSiteIdentitiesList({
      body: { items: [], passwordSet: true, identityProofFresh: false },
    }),
    // ...and their Passkeys; by default none, and a password to prove with.
    handleSitePasskeysList({
      body: { items: [], available: true, passwordSet: true, identityProofFresh: false },
    }),
    // The header's user menu shows the signed-in User; a test about the User installs its own.
    handleSiteUserGetMe({
      body: {
        id: 'UserDefault01',
        name: 'Test User',
        email: 'user@example.test',
        emailVerified: true,
        timezone: null,
        regionalFormat: null,
        signupSurveyDue: false,
        acceptancesPending: [],
        createdAt: TIMESTAMPS.createdAt,
      },
    }),
    // The login page starts a Passkey ceremony in the background when the browser can autofill
    // one; by default the Instance offers none, so that begin is refused and the page stays quiet.
    handleSitePasskeyLoginBegin(() => problem(404)),
  )
})
// A test may end before its own requests have reached the worker. The worker takes requests in
// the order the page made them, so a request answered by a handler of its own has passed every
// earlier one: wait for that, then for the unmocked ones to be recorded, while the test's handlers
// are still installed (or they would be answered by the next test's handlers and reported there).
// The page is unmounted first: vitest-browser-react only does it before the next test, and a page
// still mounted makes new requests on its own (a cleared query cache reads everything again),
// which would reach the worker after its handlers are reset.
const FLUSH_PATH = '/__flush'
afterEach(async () => {
  await cleanup()
  // Playwright's pointer stays where the last test left it. A hover (a tooltip's) would then
  // open on whatever the next test renders under it, so the pointer goes back to the corner.
  // Forced: the body needs no actionability checks, which cost a round trip each.
  await userEvent.unhover(document.body, { force: true })
  await settled()
  worker.use(http.get(FLUSH_PATH, () => new HttpResponse(null)))
  await fetch(FLUSH_PATH)
  await Promise.all(recording.splice(0))
  worker.resetHandlers()
  const messages = unhandled.splice(0)
  if (messages.length > 0) {
    throw new Error(`unmocked request:\n${messages.join('\n')}`)
  }
})

// The worker is never stopped: `worker.stop()` hangs while a never-resolving request (the
// loading-state tests) is pending, and the page teardown drops the worker anyway.
