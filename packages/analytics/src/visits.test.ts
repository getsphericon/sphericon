import { http, HttpResponse } from 'msw'
import { afterEach, beforeEach, expect, onTestFinished, test, vi } from 'vitest'

import { formHostUrl } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import type { CollectEventInput, CollectEventsInput } from './generated/collect/models.ts'

type Tracker = typeof import('./index.ts')

const MINUTE_MS = 60_000
const OPENED_AT = new Date('2026-12-11T10:00:00.000Z')
const PAGE = location.origin + location.pathname
const PAGE_URL = location.href

beforeEach(() => {
  // The timers stay the browser's own, and the clock moves only where a test moves it.
  vi.useFakeTimers({ toFake: ['Date'], now: OPENED_AT })
  const visibility = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('visible')
  onTestFinished(() => visibility.mockRestore())
})

// The trackers stop before the clock and the address come back: to one still running, that is a page
// opened weeks later, a new visit, which could reach the next test.
const tabs: Tracker[] = []
afterEach(() => {
  for (const tracker of tabs.splice(0)) {
    tracker.setTrackerConsent('denied')
  }
  vi.useRealTimers()
  history.replaceState(history.state, '', PAGE_URL)
})

// A tracker keeps its runtime in module state, so a tab is a fresh copy of it. The tabs share the
// cookie and localStorage, as those of one browser do.
let loads = 0
async function openTab(key: string, search = '', from = ''): Promise<Tracker> {
  history.replaceState(history.state, '', location.pathname + search)
  const referrer = vi.spyOn(document, 'referrer', 'get').mockReturnValue(from)
  loads += 1
  const tracker: Tracker = await import(/* @vite-ignore */ `./index.ts?visit=${loads}`)
  tracker.initTracking({ collectKey: key, baseUrl: location.origin })
  referrer.mockRestore()
  tabs.push(tracker)
  return tracker
}

async function openGrantedTab(...page: Parameters<typeof openTab>): Promise<Tracker> {
  const tracker = await openTab(...page)
  await expect.poll(tracker.getTrackerConsent).toBe('granted')
  return tracker
}

// The browser gives a page it opens again the address and the referrer of its first load.
async function openAgain(
  type: NavigationTimingType,
  ...page: Parameters<typeof openTab>
): Promise<Tracker> {
  const navigation = {
    name: PAGE,
    entryType: 'navigation',
    startTime: 0,
    duration: 0,
    type,
    toJSON: () => ({}),
  }
  const timing = vi.spyOn(performance, 'getEntriesByType').mockReturnValue([navigation])
  const tracker = await openTab(...page)
  timing.mockRestore()
  return tracker
}

async function openGrantedAgain(...page: Parameters<typeof openAgain>): Promise<Tracker> {
  const tracker = await openAgain(...page)
  await expect.poll(tracker.getTrackerConsent).toBe('granted')
  return tracker
}

// The collector keeps an Event once: a tab that opens sends what another has queued as well.
function serve(requireTrackerConsent: boolean) {
  const stored = new Map<string, CollectEventInput>()
  const configured: string[] = []
  worker.use(
    http.get('/forms/config', ({ request }) => {
      configured.push(request.url)
      return HttpResponse.json({ requireTrackerConsent, sites: [], forms: [] })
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
  return { events, actions: () => events().map(({ action }) => action), configured }
}

test('a visit starts after half an hour without activity, on an entry from another site and with another campaign', async () => {
  const { events } = serve(false)
  const key = 'ck_visit_starts'
  const search = 'https://search.example/'

  await openGrantedTab(key, '?utm_source=news&gclid=g1', search)
  await openGrantedTab(key, '?page=further', PAGE)
  await openGrantedTab(key, '?page=again', search)
  vi.setSystemTime(OPENED_AT.getTime() + 29 * MINUTE_MS)
  await openGrantedTab(key, '?page=active')
  vi.setSystemTime(OPENED_AT.getTime() + 59 * MINUTE_MS)
  await openGrantedTab(key, '?page=idle', PAGE)
  await openGrantedTab(key, '?page=entered', 'https://blog.example/post?id=7')
  await openGrantedTab(key, '?utm_source=social')
  const last = await openGrantedTab(key, '?utm_source=social&page=reloaded')
  last.track('done')

  await expect
    .poll(() => events().map(({ action, properties }) => [action, properties]))
    .toEqual([
      ['visit.started', { url: `${PAGE}?utm_source=news&gclid=g1`, referrer: search }],
      ['visit.started', { url: PAGE, referrer: PAGE }],
      ['visit.started', { url: PAGE, referrer: 'https://blog.example/post' }],
      ['visit.started', { url: `${PAGE}?utm_source=social` }],
      ['done', null],
    ])
})

test('two tabs opened within a visit send one Event', async () => {
  const { actions } = serve(false)
  const key = 'ck_visit_tabs'
  const [, second] = await Promise.all([
    openGrantedTab(key, '?utm_source=news'),
    openGrantedTab(key, '?utm_source=news'),
  ])

  second.track('done')

  await expect.poll(() => actions().toSorted()).toEqual(['done', 'visit.started'])
})

test('consent given later sends the entry as it was, and nothing is sent or stored before it', async () => {
  const { events, configured } = serve(true)
  const key = 'ck_visit_pending'
  const tracker = await openTab(
    key,
    '?token=t0ken&utm_source=news&email=ann%40example.com&utm_my=x&fbclid=f1#access',
    'https://ann:secret@mail.example/inbox?q=ann%40example.com#m1',
  )
  await expect.poll(() => configured).toEqual([formHostUrl('config', { key })])
  history.pushState(history.state, '', '?utm_source=route')
  vi.setSystemTime(OPENED_AT.getTime() + MINUTE_MS / 2)

  expect(events()).toEqual([])
  expect(JSON.stringify(localStorage)).not.toContain(key)
  expect(document.cookie).not.toContain(key)
  tracker.setTrackerConsent('granted')

  await expect.poll(events).toEqual([
    expect.objectContaining({
      action: 'visit.started',
      occurredAt: OPENED_AT.toISOString(),
      properties: {
        url: `${PAGE}?utm_source=news&utm_my=x&fbclid=f1`,
        referrer: 'https://mail.example/inbox',
      },
    }),
  ])
})

test('a refusal sends no visit, and consent given after it starts one from then on', async () => {
  const { events, configured } = serve(true)
  const key = 'ck_visit_denied'
  const tracker = await openTab(key, '?utm_source=news')
  await expect.poll(() => configured).toEqual([formHostUrl('config', { key })])
  tracker.setTrackerConsent('denied')
  const grantedAt = new Date(OPENED_AT.getTime() + MINUTE_MS / 2)
  vi.setSystemTime(grantedAt)
  expect(events()).toEqual([])
  expect(JSON.stringify(localStorage)).not.toContain(key)

  tracker.setTrackerConsent('granted')

  await expect
    .poll(() => events().map(({ action, occurredAt }) => [action, occurredAt]))
    .toEqual([['visit.started', grantedAt.toISOString()]])
})

test('navigation inside a single-page app starts no visit', async () => {
  const { actions } = serve(false)
  const tracker = await openGrantedTab('ck_visit_routes', '', 'https://search.example/')

  history.pushState(history.state, '', '?page=pricing')
  history.pushState(history.state, '', '?utm_source=route')
  tracker.track('done')

  await expect.poll(actions).toEqual(['visit.started', 'done'])
})

test('what the visitor does on a page keeps the visit on', async () => {
  const { actions } = serve(false)
  const key = 'ck_visit_activity'
  const first = await openGrantedTab(key)
  vi.setSystemTime(OPENED_AT.getTime() + 20 * MINUTE_MS)
  first.track('played')
  document.dispatchEvent(new Event('visibilitychange'))
  await expect.poll(actions).toEqual(['visit.started', 'played'])

  vi.setSystemTime(OPENED_AT.getTime() + 45 * MINUTE_MS)
  const second = await openGrantedTab(key, '?page=next', PAGE)
  second.track('done')

  await expect.poll(actions).toEqual(['visit.started', 'played', 'done'])
})

test('an Event after half an hour without activity brings no visit back', async () => {
  const { actions } = serve(false)
  const key = 'ck_visit_woken'
  const search = 'https://search.example/'
  const old = await openGrantedTab(key, '', search)
  vi.setSystemTime(OPENED_AT.getTime() + 24 * 60 * MINUTE_MS)
  old.track('woken')
  document.dispatchEvent(new Event('visibilitychange'))
  await expect.poll(actions).toEqual(['visit.started', 'woken'])

  vi.setSystemTime(OPENED_AT.getTime() + (24 * 60 + 5) * MINUTE_MS)
  await openGrantedTab(key, '', search)

  await expect.poll(actions).toEqual(['visit.started', 'woken', 'visit.started'])
})

test.each(['reload', 'back_forward'] as const)(
  'a %s after a counted visit enters none, and after half an hour starts one with neither campaign nor referrer',
  async (type) => {
    const { events } = serve(false)
    const key = `ck_visit_${type}`
    const search = 'https://search.example/'
    const started = () => events().map(({ properties }) => properties)
    await openGrantedTab(key, '?utm_source=news', search)
    await openGrantedTab(key, '?utm_source=social')
    await openGrantedAgain(type, key, '?utm_source=news', search)
    const visits = [
      { url: `${PAGE}?utm_source=news`, referrer: search },
      { url: `${PAGE}?utm_source=social` },
    ]
    await expect.poll(started).toEqual(visits)

    vi.setSystemTime(OPENED_AT.getTime() + 31 * MINUTE_MS)
    await openGrantedAgain(type, key, '?utm_source=news', search)

    await expect.poll(started).toEqual([...visits, { url: PAGE }])
  },
)

test('a reset ends the visit in every tab, and the next page starts one of the new Visitor by its own entry', async () => {
  const { events } = serve(false)
  const key = 'ck_visit_reset'
  const entry = ['?utm_source=news', 'https://search.example/'] as const
  const tracker = await openGrantedTab(key, ...entry)
  const second = await openGrantedTab(key, ...entry)

  tracker.reset()
  second.track('elsewhere')
  await openGrantedAgain('reload', key, ...entry)

  const visits = () => events().filter(({ action }) => action === 'visit.started')
  await expect
    .poll(() => visits().map(({ properties }) => properties))
    .toEqual([{ url: `${PAGE}?utm_source=news`, referrer: entry[1] }, { url: PAGE }])
  const [former, next] = visits().map(({ visitorId }) => visitorId)
  expect(next).not.toBe(former)
})

test.each(['reload', 'back_forward'] as const)(
  'a %s before the first visit is counted keeps the entry',
  async (type) => {
    const { events, configured } = serve(true)
    const key = `ck_visit_accepted_${type}`
    const entry = ['?utm_source=news', 'https://search.example/'] as const
    await openTab(key, ...entry)
    await expect.poll(() => configured).toEqual([formHostUrl('config', { key })])

    const tracker = await openAgain(type, key, ...entry)
    tracker.setTrackerConsent('granted')

    await expect
      .poll(() => events().map(({ properties }) => properties))
      .toEqual([{ url: `${PAGE}?utm_source=news`, referrer: entry[1] }])
  },
)

test('a reset before consent leaves the entry of the person who signed out untold', async () => {
  const { events, configured } = serve(true)
  const key = 'ck_visit_reset_pending'
  const tracker = await openTab(key, '?utm_source=news', 'https://search.example/')
  await expect.poll(() => configured).toEqual([formHostUrl('config', { key })])

  tracker.reset()
  expect(JSON.stringify(localStorage)).not.toContain(key)
  tracker.setTrackerConsent('granted')
  history.pushState(history.state, '', '?utm_source=news&page=next')

  await expect
    .poll(() => events().map(({ properties }) => properties))
    .toEqual([{ url: PAGE, referrer: PAGE }])
})

test('a page loaded ahead starts its visit when it is shown', async () => {
  const { events } = serve(false)
  const key = 'ck_visit_ahead'
  const prerendering = vi.spyOn(document, 'prerendering', 'get').mockReturnValue(true)
  onTestFinished(() => prerendering.mockRestore())
  await openGrantedTab(key, '?utm_source=news')
  expect(JSON.stringify(localStorage)).not.toContain(`sph_visit_${key}`)
  const shownAt = new Date(OPENED_AT.getTime() + MINUTE_MS / 2)
  vi.setSystemTime(shownAt)

  prerendering.mockReturnValue(false)
  document.dispatchEvent(new Event('prerenderingchange'))

  await expect
    .poll(() => events().map(({ action, occurredAt }) => [action, occurredAt]))
    .toEqual([['visit.started', shownAt.toISOString()]])
})

test('the visit of the forms goes on through an entry from another site', async () => {
  const { actions } = serve(false)
  const key = 'ck_visit_forms'
  await openGrantedTab(key, '?utm_source=news', 'https://search.example/')

  await openGrantedTab(key, '?code=c0de', 'https://sign-in.example/')

  await expect.poll(actions).toEqual(['visit.started', 'visit.started'])
  const forms: unknown = JSON.parse(localStorage.getItem(`sph_v_${key}`) ?? '')
  // The first tab is in the same document here, so it counts the address of the second one as well.
  expect(forms).toEqual([
    expect.any(Number),
    expect.any(Number),
    3,
    false,
    '?utm_source=news',
    expect.any(String),
  ])
})
