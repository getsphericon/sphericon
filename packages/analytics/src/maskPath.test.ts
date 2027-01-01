import { http, HttpResponse } from 'msw'
import { afterEach, beforeEach, expect, onTestFinished, test, vi } from 'vitest'

import { worker } from '../../../src/test/worker.ts'
import type { CollectEventInput, CollectEventsInput } from './generated/collect/models.ts'

type Tracker = typeof import('./index.ts')

const MINUTE_MS = 60_000
const OPENED_AT = new Date('2026-12-11T10:00:00.000Z')
const ORIGIN = location.origin
const PAGE_URL = location.href
const SEARCH = 'https://search.example/invitations/theirs'
const NO_PATH = 'maskPath must return a path that starts with "/", with no query or fragment'

const maskPath = (url: URL) => url.pathname.replace(/^\/invitations\/[^/]+/, '/invitations/:token')

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['Date'], now: OPENED_AT })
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
async function loadTracker(address: string, from = ''): Promise<Tracker> {
  history.replaceState(history.state, '', address)
  const referrer = vi.spyOn(document, 'referrer', 'get').mockReturnValue(from)
  onTestFinished(() => referrer.mockRestore())
  loads += 1
  const tracker: Tracker = await import(/* @vite-ignore */ `./index.ts?mask=${loads}`)
  tabs.push(tracker)
  return tracker
}

async function openTab(
  key: string,
  {
    address,
    from,
    mask = maskPath,
  }: { address: string; from?: string; mask?: (url: URL) => string },
): Promise<Tracker> {
  const tracker = await loadTracker(address, from)
  tracker.initTracking({ collectKey: key, baseUrl: ORIGIN, maskPath: mask })
  await expect.poll(tracker.getTrackerConsent).toBe('granted')
  return tracker
}

// The collector, with everything every request carried and the page each named in its Referer.
function serve() {
  const stored = new Map<string, CollectEventInput>()
  const referrers: string[] = []
  worker.use(
    http.get('/forms/config', () =>
      HttpResponse.json({ requireTrackerConsent: false, sites: [], forms: [] }),
    ),
    http.post<never, CollectEventsInput>('/collect/events', async ({ request }) => {
      referrers.push(request.referrer)
      const body = await request.json()
      for (const event of body.events) {
        stored.set(event.clientEventId, event)
      }
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const properties = () => [...stored.values()].map((event) => event.properties)
  // What the site's code sent, without the visit the tracker records by itself.
  const recorded = () =>
    [...stored.values()]
      .filter((event) => event.action !== 'visit.started')
      .map((event) => event.properties)
  return { properties, recorded, referrers, sent: () => JSON.stringify([...stored.values()]) }
}

test('a masked path reaches no request and no storage, as the address or as the referrer', async () => {
  const { properties, referrers, sent } = serve()
  await openTab('ck_mask_visit', {
    address: '/invitations/t0ken?utm_source=news&gclid=g1',
    from: SEARCH,
  })
  const visits = [
    { url: `${ORIGIN}/invitations/:token?utm_source=news&gclid=g1`, referrer: SEARCH },
  ]
  await expect.poll(properties).toEqual(visits)
  // The single-page app moves on after the visit has ended.
  vi.setSystemTime(OPENED_AT.getTime() + 31 * MINUTE_MS)
  history.pushState(history.state, '', '/welcome')
  const moved = { url: `${ORIGIN}/welcome`, referrer: `${ORIGIN}/invitations/:token` }
  await expect.poll(properties).toEqual([...visits, moved])
  const storedByFirst = JSON.stringify(localStorage)
  expect(storedByFirst).not.toContain('t0ken')
  tabs.pop()?.setTrackerConsent('denied')

  await openTab('ck_mask_next', { address: '/account', from: `${ORIGIN}/invitations/t0ken` })

  const next = { url: `${ORIGIN}/account`, referrer: `${ORIGIN}/invitations/:token` }
  await expect.poll(properties).toEqual([...visits, moved, next])
  const requested = sent()
  const stored = JSON.stringify(localStorage)
  const named = referrers.join()
  expect(requested).not.toContain('t0ken')
  expect(stored).not.toContain('t0ken')
  expect(named).not.toContain('t0ken')
})

test('a page view takes the masked addresses, also one recorded before the tracker started', async () => {
  const { recorded } = serve()
  const tracker = await loadTracker('/invitations/t0ken')
  const view = {
    url: `${ORIGIN}/invitations/t0ken?utm_source=news`,
    path: '/invitations/t0ken',
    title: 'Invitation',
    referrer: `${ORIGIN}/invitations/0ther`,
    locale: 'en',
  }
  tracker.trackPageView(view)
  tracker.initTracking({ collectKey: 'ck_mask_views', baseUrl: ORIGIN, maskPath })
  await expect.poll(tracker.getTrackerConsent).toBe('granted')
  tracker.trackPageView({ ...view, path: 'invitations/t0ken', referrer: SEARCH })
  tracker.track('done', { url: view.url })

  const written = {
    url: `${ORIGIN}/invitations/:token?utm_source=news`,
    path: '/invitations/:token',
    title: 'Invitation',
    locale: 'en',
  }
  await expect
    .poll(recorded)
    .toEqual([
      { ...written, referrer: `${ORIGIN}/invitations/:token` },
      { ...written, referrer: SEARCH },
      { url: view.url },
    ])
})

test('a page view made before the tracker started is read against the page it was made on', async () => {
  const { recorded } = serve()
  const tracker = await loadTracker('/invitations/start')
  tracker.trackPageView({
    url: 't0ken',
    path: '/invitations/t0ken',
    title: 'Invitation',
    referrer: '',
    locale: 'en',
  })
  history.pushState(history.state, '', '/public/')

  tracker.initTracking({
    collectKey: 'ck_mask_moved',
    baseUrl: ORIGIN,
    maskPath: (url) => url.pathname.replace('t0ken', ':token'),
  })

  await expect
    .poll(recorded)
    .toEqual([expect.objectContaining({ url: '/invitations/:token', path: '/invitations/:token' })])
})

test.each([
  [
    'throws',
    () => {
      throw new Error('no path')
    },
    'no path',
  ],
  ['returns nothing', () => '', NO_PATH],
  ['returns a whole address', (url: URL) => url.href, NO_PATH],
  ['returns a query with the path', (url: URL) => `/${url.search}`, NO_PATH],
])(
  'a mask that %s leaves the path as /, and the error is reported',
  async (name, mask, message) => {
    const { properties } = serve()
    const report = vi.spyOn(window, 'reportError').mockImplementation(() => undefined)
    onTestFinished(() => report.mockRestore())

    await openTab(`ck_mask_${name.replaceAll(' ', '_')}`, {
      address: '/invitations/t0ken?utm_source=news',
      mask,
    })

    await expect.poll(properties).toEqual([{ url: `${ORIGIN}/?utm_source=news` }])
    expect(report).toHaveBeenCalledWith(expect.objectContaining({ message }))
  },
)

test('a plain tag takes the mask from the queued init command', async () => {
  const { properties } = serve()
  const tracker = await loadTracker('/invitations/t0ken')
  window._spq = [['init', { maskPath }]]

  tracker.initTracking({ collectKey: 'ck_mask_tag', baseUrl: ORIGIN })

  await expect.poll(properties).toEqual([{ url: `${ORIGIN}/invitations/:token` }])
})
