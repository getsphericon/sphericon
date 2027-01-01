import { http, HttpResponse } from 'msw'
import { afterEach, beforeEach, expect, onTestFinished, test, vi } from 'vitest'

import { refuseCookiesFor } from '../../../src/test/refusedCookies.ts'
import { requestGate } from '../../../src/test/requestGate.ts'
import { worker } from '../../../src/test/worker.ts'
import type { CollectEventInput, CollectEventsInput } from './generated/collect/models.ts'
import { addHandOver } from './visitorHandOver.ts'

type Tracker = typeof import('./index.ts')

const MINUTE_MS = 60_000
const OPENED_AT = new Date('2026-12-11T10:00:00.000Z')
const NOW = OPENED_AT.getTime()
const ORIGIN = location.origin
const PAGE_URL = location.href
const HERE = location.hostname
const SHOP = 'shop.example'
const SITES = [HERE, SHOP]
const VISITOR = '0b0e7f4e-6a3c-4a53-9c0b-1d1f5a6b7c8d'

beforeEach(() => {
  // The page opens as the test starts.
  vi.useFakeTimers({ toFake: ['Date', 'performance'], now: OPENED_AT })
  const visibility = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('visible')
  onTestFinished(() => visibility.mockRestore())
})

const tabs: Tracker[] = []
afterEach(() => {
  for (const tracker of tabs.splice(0)) {
    tracker.setTrackerConsent('denied')
  }
  vi.useRealTimers()
  history.replaceState(history.state, '', PAGE_URL)
})

// A tracker keeps its runtime in module state, so a tab is a fresh copy of it.
let loads = 0
async function loadTracker(address = '/'): Promise<Tracker> {
  history.replaceState(history.state, '', address)
  const referrer = vi.spyOn(document, 'referrer', 'get').mockReturnValue('')
  onTestFinished(() => referrer.mockRestore())
  loads += 1
  const tracker: Tracker = await import(/* @vite-ignore */ `./index.ts?handover=${loads}`)
  tabs.push(tracker)
  return tracker
}

async function openTab(key: string, address?: string): Promise<Tracker> {
  const tracker = await loadTracker(address)
  tracker.initTracking({ collectKey: key, baseUrl: ORIGIN })
  return tracker
}

async function openGrantedTab(key: string, address?: string): Promise<Tracker> {
  const tracker = await openTab(key, address)
  await expect.poll(tracker.getTrackerConsent).toBe('granted')
  return tracker
}

function cookieOf(key: string): string | undefined {
  return document.cookie.split('; ').find((cookie) => cookie.startsWith(`sph_vid_${key}=`))
}

function giveVisitor(key: string, visitorId: string): void {
  document.cookie = `sph_vid_${key}=${visitorId}; path=/`
}

function handOver(key: string, visitorId = VISITOR, clickedAt = NOW): string {
  return `sph_vid_${key}=${visitorId}.${clickedAt}`
}

function serve({ requireTrackerConsent = false, sites = SITES } = {}) {
  const stored = new Map<string, CollectEventInput>()
  const configured: string[] = []
  worker.use(
    http.get('/forms/config', ({ request }) => {
      configured.push(request.url)
      return HttpResponse.json({ requireTrackerConsent, sites, forms: [] })
    }),
    http.post<never, CollectEventsInput>('/collect/events', async ({ request }) => {
      const body = await request.json()
      for (const event of body.events) {
        stored.set(event.clientEventId, event)
      }
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const events = () => [...stored.values()]
  return {
    events,
    configured,
    visitors: () => [...new Set(events().map(({ visitorId }) => visitorId))],
    actions: () => events().map(({ action }) => action),
  }
}

function addLink(href: string): HTMLAnchorElement {
  const link = document.createElement('a')
  link.setAttribute('href', href)
  link.append(document.createElement('span'))
  document.body.append(link)
  onTestFinished(() => link.remove())
  return link
}

// The address the browser would open. This listener comes after the tracker's, and keeps the test's page.
function follow(link: HTMLAnchorElement, type = 'click', button = 0): string {
  let followed = ''
  const leave = (event: Event) => {
    followed = link.href
    event.preventDefault()
  }
  window.addEventListener(type, leave, { once: true })
  const event = new MouseEvent(type, { bubbles: true, cancelable: true, composed: true, button })
  link.firstElementChild?.dispatchEvent(event)
  return followed
}

test.each([
  ['a click', 'click', 0],
  ['the middle button', 'auxclick', 1],
])(
  'a link followed by %s hands the Visitor over, with its own fragment',
  async (_, type, button) => {
    serve()
    const key = `ck_hand_${type}`
    giveVisitor(key, VISITOR)
    await openGrantedTab(key)
    const link = addLink(`https://${SHOP}/cart?size=m#reviews`)
    // Waiting moves the clock a little.
    vi.setSystemTime(NOW)
    const first = follow(link, type, button)
    const own = () => link.getAttribute('href')
    await expect.poll(own).toBe(`https://${SHOP}/cart?size=m#reviews`)
    vi.setSystemTime(NOW + 30_000)

    const second = follow(link, type, button)

    expect(first).toBe(`https://${SHOP}/cart?size=m#${handOver(key)}&reviews`)
    expect(second).toBe(
      `https://${SHOP}/cart?size=m#${handOver(key, VISITOR, NOW + 30_000)}&reviews`,
    )
  },
)

test('the right button and a link the page follows by itself leave the address as it is', async () => {
  serve()
  const key = 'ck_hand_left'
  await openGrantedTab(key)
  const link = addLink(`https://${SHOP}/cart`)

  const menu = follow(link, 'auxclick', 2)
  link.addEventListener('click', (event) => event.preventDefault())
  const routed = follow(link)

  expect(menu).toBe(`https://${SHOP}/cart`)
  expect(routed).toBe(`https://${SHOP}/cart`)
})

test('without consent a link and an address are unchanged', async () => {
  const { configured } = serve({ requireTrackerConsent: true })
  const key = 'ck_hand_noconsent'
  giveVisitor(key, VISITOR)
  const tracker = await openTab(key)
  await expect.poll(() => configured.map((url) => new URL(url).pathname)).toContain('/forms/config')
  const address = `https://${SHOP}/cart`
  const link = addLink(address)

  const pending = [follow(link), tracker.withVisitor(address)]
  tracker.setTrackerConsent('granted')
  await expect.poll(tracker.getTrackerConsent).toBe('granted')
  vi.setSystemTime(NOW)
  const granted = tracker.withVisitor(address)
  tracker.setTrackerConsent('denied')
  const denied = [follow(link), tracker.withVisitor(address)]

  expect(pending).toEqual([address, address])
  expect(granted).toBe(`${address}#${handOver(key)}`)
  expect(denied).toEqual([address, address])
})

test.each([
  [
    'a listed site on another domain',
    'https://shop.example/a',
    `https://shop.example/a#${handOver('k')}`,
  ],
  [
    'one with an older hand-over',
    `https://shop.example/a#top&${handOver('k', VISITOR, 1)}`,
    `https://shop.example/a#${handOver('k')}&top`,
  ],
  ['a site that is not listed', 'https://other.example/a', 'https://other.example/a'],
  ['a subdomain that is not listed', 'https://eu.shop.example/a', 'https://eu.shop.example/a'],
  ['a listed subdomain of this site', 'https://pay.acme.example/a', 'https://pay.acme.example/a'],
  ['a plain http address', 'http://shop.example/a', 'http://shop.example/a'],
  ['a relative address', '/a', '/a'],
  ['no address', 'https://', 'https://'],
])('the address of %s', (_, address, expected) => {
  refuseCookiesFor(/domain=example(?:;|$)/)
  const sites = ['shop.example', 'www.acme.example', 'pay.acme.example']

  const written = addHandOver(
    address,
    { collectKey: 'k', visitorId: VISITOR, sites },
    'www.acme.example',
  )

  expect(written).toBe(expected)
})

test('a Visitor handed over goes on, and the page keeps its own fragment', async () => {
  const { visitors, actions } = serve()
  const key = 'ck_hand_taken'
  const state = { router: 1 }
  const tracker = await loadTracker(
    `/cart?size=m#${handOver(key, VISITOR, NOW - 2 * MINUTE_MS)}&reviews`,
  )
  history.replaceState(state, '')

  tracker.initTracking({ collectKey: key, baseUrl: ORIGIN })
  const address = location.href
  const kept: unknown = history.state
  await expect.poll(tracker.getTrackerConsent).toBe('granted')
  tracker.track('done')

  await expect.poll(actions).toEqual(['visit.started', 'done'])
  const known = visitors()
  expect(known).toEqual([VISITOR])
  expect(cookieOf(key)).toBe(`sph_vid_${key}=${VISITOR}`)
  expect(address).toBe(`${ORIGIN}/cart?size=m#reviews`)
  expect(kept).toEqual(state)
})

test.each([
  ['older than 2 minutes', `${VISITOR}.${NOW - 2 * MINUTE_MS - 1}`],
  ['from the future', `${VISITOR}.${NOW + 1}`],
  ['with no moment', VISITOR],
  ['with a moment that is no number', `${VISITOR}.soon`],
  ['with no Visitor id', `visitor.${NOW}`],
  ['empty', ''],
  ['with a broken escape', `%E0%A4%A.${NOW}`],
])('a hand-over %s starts a new Visitor', async (name, value) => {
  const { visitors, actions } = serve()
  const key = `ck_hand_${name.replaceAll(' ', '_')}`
  const errors = vi.spyOn(window, 'reportError')
  onTestFinished(() => errors.mockRestore())

  await openGrantedTab(key, `/#sph_vid_${key}=${value}`)

  await expect.poll(actions).toEqual(['visit.started'])
  const [visitorId] = visitors()
  expect(visitorId).toMatch(/^[\da-f-]{36}$/)
  expect(visitorId).not.toBe(VISITOR)
  expect(location.href).toBe(`${ORIGIN}/`)
  expect(errors).not.toHaveBeenCalled()
})

test('the 2 minutes are counted to the opening of the page, not to the start of the tracker', async () => {
  const { visitors } = serve()
  const key = 'ck_hand_late'
  vi.advanceTimersByTime(10 * MINUTE_MS)

  await openGrantedTab(key, `/#${handOver(key, VISITOR, NOW - MINUTE_MS)}`)

  await expect.poll(visitors).toEqual([VISITOR])
})

test('a browser with a Visitor keeps it', async () => {
  const { visitors } = serve()
  const key = 'ck_hand_known'
  const own = '7c9e6679-7425-40de-944b-e07fc1f90ae7'
  giveVisitor(key, own)

  await openGrantedTab(key, `/#${handOver(key)}`)

  await expect.poll(visitors).toEqual([own])
  expect(location.href).toBe(`${ORIGIN}/`)
})

test('a Workspace that lists no site on this domain takes no Visitor', async () => {
  const { visitors, actions } = serve({ sites: [SHOP] })
  const key = 'ck_hand_unlisted'

  await openGrantedTab(key, `/#${handOver(key)}`)

  await expect.poll(actions).toEqual(['visit.started'])
  const known = visitors()
  expect(known).not.toContain(VISITOR)
  expect(location.href).toBe(`${ORIGIN}/`)
})

test('the Visitor waits in the page for consent, and nothing is stored or sent before it', async () => {
  const { events, visitors, configured } = serve({ requireTrackerConsent: true })
  const key = 'ck_hand_waits'
  const clickedAt = NOW - 2 * MINUTE_MS + 1000
  const tracker = await openTab(key, `/#${handOver(key, VISITOR, clickedAt)}`)
  const address = location.href
  await expect.poll(() => configured.map((url) => new URL(url).pathname)).toContain('/forms/config')
  const cookie = cookieOf(key)
  const stored = JSON.stringify([localStorage, sessionStorage])
  const sent = events()
  vi.setSystemTime(NOW + 30_000)

  tracker.setTrackerConsent('granted')

  await expect.poll(visitors).toEqual([VISITOR])
  expect(address).toBe(`${ORIGIN}/`)
  expect(cookie).toBeUndefined()
  expect(stored).not.toContain(VISITOR)
  expect(sent).toEqual([])
})

test('a refusal drops the Visitor handed over, also when consent is given after it', async () => {
  const { visitors, actions } = serve()
  const key = 'ck_hand_refused'
  const tracker = await loadTracker(`/#${handOver(key)}`)
  tracker.setTrackerConsent('denied')
  tracker.initTracking({ collectKey: key, baseUrl: ORIGIN })
  const address = location.href

  tracker.setTrackerConsent('granted')

  await expect.poll(actions).toEqual(['visit.started'])
  const known = visitors()
  expect(known).not.toContain(VISITOR)
  expect(address).toBe(`${ORIGIN}/`)
})

// An address kept in another one, which is kept in a third.
function nested(address: string): string {
  return `/login?to=${encodeURIComponent(`/open?to=${encodeURIComponent(address)}`)}`
}

test('an address read before the tracker started is sent, masked and stored without the Visitor', async () => {
  const { events, actions } = serve()
  const key = 'ck_hand_read'
  const masked: string[] = []
  const tracker = await loadTracker(`/cart#${handOver(key)}&reviews`)
  const landed = location.href
  const view = { url: landed, path: '/cart', title: 'Cart', referrer: '', locale: 'en' }
  tracker.trackPageView(view)
  tracker.track('landed', { on: landed, next: nested(landed) })
  const maskPath = (url: URL) => {
    masked.push(url.href)
    return url.pathname
  }

  tracker.initTracking({ collectKey: key, baseUrl: ORIGIN, maskPath })
  await expect.poll(tracker.getTrackerConsent).toBe('granted')
  tracker.track('later', { on: landed })

  await expect
    .poll(() => actions().toSorted())
    .toEqual(['landed', 'later', 'page.view', 'visit.started'])
  const clean = `${ORIGIN}/cart#reviews`
  const properties = Object.fromEntries(events().map((event) => [event.action, event.properties]))
  expect(properties).toEqual({
    'visit.started': { url: `${ORIGIN}/cart` },
    'page.view': { ...view, url: clean },
    landed: { on: clean, next: nested(clean) },
    later: { on: clean },
  })
  expect(masked).toContain(clean)
  expect(masked.join()).not.toContain(VISITOR)
  // The queue names the Visitor of each Event, and no address in it does.
  expect(JSON.stringify(localStorage)).not.toContain('sph_vid_')
})

test('a reset before the configuration came drops the Visitor handed over', async () => {
  const { visitors, actions, configured } = serve({ requireTrackerConsent: true })
  const key = 'ck_hand_reset'
  const tracker = await openTab(key, `/#${handOver(key)}`)
  tracker.reset()
  await expect.poll(() => configured.map((url) => new URL(url).pathname)).toContain('/forms/config')

  tracker.setTrackerConsent('granted')

  await expect.poll(actions).toEqual(['visit.started'])
  const known = visitors()
  expect(known).not.toContain(VISITOR)
})

test('a link into a tab that shows the page already is cleaned, and the tab keeps its Visitor', async () => {
  const { visitors, actions } = serve()
  const key = 'ck_hand_tab'
  const own = '7c9e6679-7425-40de-944b-e07fc1f90ae7'
  const masked: string[] = []
  giveVisitor(key, own)
  const tracker = await loadTracker('/cart')
  const maskPath = (url: URL) => {
    masked.push(url.href)
    return url.pathname
  }
  tracker.initTracking({ collectKey: key, baseUrl: ORIGIN, maskPath })
  await expect.poll(tracker.getTrackerConsent).toBe('granted')

  location.hash = `${handOver(key)}&reviews`
  const address = location.href
  // A move after the visit has ended starts another from the address of this page.
  vi.setSystemTime(NOW + 31 * MINUTE_MS)
  history.pushState(history.state, '', '/signup')

  await expect.poll(actions).toEqual(['visit.started', 'visit.started'])
  const known = visitors()
  expect(address).toBe(`${ORIGIN}/cart#reviews`)
  expect(known).toEqual([own])
  expect(masked).toContain(`${ORIGIN}/cart#reviews`)
  expect(masked.join()).not.toContain(VISITOR)
})

test('a page that had a Visitor takes none later, in a browser that refuses the cookie', async () => {
  refuseCookiesFor(/./)
  const { visitors, actions } = serve()
  const key = 'ck_hand_no_cookie'
  const duringRefresh = '7c9e6679-7425-40de-944b-e07fc1f90ae7'
  const answer = requestGate()
  const tracker = await openGrantedTab(key)
  await expect.poll(actions).toEqual(['visit.started'])

  location.hash = handOver(key)
  worker.use(
    http.get('/forms/config', async () => {
      await answer.hold()
      return HttpResponse.json({ requireTrackerConsent: false, sites: SITES, forms: [] })
    }),
  )
  vi.setSystemTime(NOW + MINUTE_MS + 1000)
  document.dispatchEvent(new Event('visibilitychange'))
  await answer.received
  location.hash = handOver(key, duringRefresh)
  answer.release()
  await expect.poll(tracker.getTrackerConsent).toBe('granted')
  tracker.track('after.refresh')

  await expect.poll(actions).toEqual(['visit.started', 'after.refresh'])
  const known = visitors()
  expect(known).not.toContain(VISITOR)
  expect(known).not.toContain(duringRefresh)
})

test("a router that listens to the fragment hears of the link's own", async () => {
  serve()
  const key = 'ck_hand_router'
  const routes: string[] = []
  const route = () => {
    routes.push(location.hash)
  }
  const tracker = await loadTracker(`/#${handOver(key)}&/signup`)
  window.addEventListener('hashchange', route)
  onTestFinished(() => window.removeEventListener('hashchange', route))

  tracker.initTracking({ collectKey: key, baseUrl: ORIGIN })

  await expect.poll(() => routes).toEqual(['#/signup'])
})

test('a Visitor is handed over after an Identify', async () => {
  serve()
  const key = 'ck_hand_identified'
  worker.use(http.post('/collect/identify', () => new HttpResponse(null, { status: 204 })))
  giveVisitor(key, VISITOR)
  const tracker = await openGrantedTab(key)
  await tracker.identify({ email: 'ada@example.com' })
  vi.setSystemTime(NOW)

  const address = tracker.withVisitor(`https://${SHOP}/cart`)

  expect(address).toBe(`https://${SHOP}/cart#${handOver(key)}`)
})

test('a form preview beside a hand-over still opens, and no Visitor is made', async () => {
  const requested: unknown[] = []
  const key = 'ck_hand_preview'
  worker.use(
    http.get(
      '/forms/display.js',
      () =>
        new HttpResponse(
          `export const showFormPreview = async (origin, key, preview) => fetch('/forms/preview', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ key, token: preview.token }) })`,
          { headers: { 'Content-Type': 'text/javascript' } },
        ),
    ),
    http.post('/forms/preview', async ({ request }) => {
      requested.push(await request.json())
      return new HttpResponse(null, { status: 404 })
    }),
  )

  await openTab(key, `/#${handOver(key)}&reviews&sph_form_preview=draft`)

  await expect.poll(() => requested).toEqual([{ key, token: 'draft' }])
  expect(location.href).toBe(`${ORIGIN}/#reviews`)
  expect(cookieOf(key)).toBeUndefined()
})
