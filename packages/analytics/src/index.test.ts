import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import type { TrackerConsent } from './index.ts'

type Tracker = typeof import('./index.ts')

const CONFIG = { collectKey: 'ck_test', baseUrl: 'https://collect.example/' }

// The tracker keeps its runtime in module state, so every test loads a fresh copy.
// Browser mode has no working vi.resetModules, so a unique query string forces a re-evaluation.
let loads = 0
async function loadTracker(policyResolved = true): Promise<Tracker> {
  loads += 1
  const tracker: Tracker = await import(/* @vite-ignore */ `./index.ts?load=${loads}`)
  if (policyResolved) {
    tracker.configureTrackerConsent({ requireTrackerConsent: false, sites: [] })
  }
  return tracker
}

function clearVisitorCookie() {
  document.cookie = 'sph_vid_ck_test=; Path=/; Max-Age=0'
}

type FetchStub = ReturnType<typeof vi.fn<typeof fetch>>

interface SentBody {
  sentAt: string
  visitorId: string
  email?: string | null
  phone?: string | null
  subjectId?: string | null
  identityToken?: string | null
  traits?: unknown
  context?: unknown
  events: { visitorId: string; action: string; properties: unknown; clientEventId?: string }[]
}

// Every request the tracker made, copied as fetch got it: the client hands fetch a Request, and
// ky reads its body, so the copy is what a test reads.
let sentRequests: Request[]

async function sentBodies(path: string): Promise<SentBody[]> {
  return Promise.all(
    sentRequests
      .filter((request) => request.url.endsWith(path))
      .map(async (request) => {
        const body: SentBody = JSON.parse((await request.clone().text()) || '{}')
        return body
      }),
  )
}

async function sentBody(path: string): Promise<SentBody> {
  const [body] = await sentBodies(path)
  if (!body) {
    throw new Error(`no request sent to ${path}`)
  }
  return body
}

// firstCall returns the URL and the collect key of the first request the tracker made.
function firstCall() {
  const [request] = sentRequests
  return { url: request?.url, collectKey: request?.headers.get('x-collect-key') }
}

let fetchStub: FetchStub

beforeEach(() => {
  localStorage.clear()
  vi.useFakeTimers()
  // The browser is in a visit already, so only the calls of a test make Events.
  localStorage.setItem('sph_visit_ck_test', JSON.stringify([Date.now(), '', '']))
  fetchStub = vi.fn<typeof fetch>(async () => Promise.resolve(new Response(null, { status: 204 })))
  sentRequests = []
  vi.stubGlobal('fetch', async (input: RequestInfo | URL, init?: RequestInit) => {
    // Constructing a Request from another Request transfers its body. Copy first so the
    // collector still receives a readable body, just as a real fetch implementation would.
    const copy = input instanceof Request ? input.clone() : input
    sentRequests.push(new Request(copy, init))
    return fetchStub(input, init)
  })
  clearVisitorCookie()
  document.cookie = 'sph_vid_ck_other=; Path=/; Max-Age=0'
  delete window._spq
})

// The address the test page was opened at, which a test that lands on a tracked link puts back.
const PAGE_URL = window.location.href

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
  history.replaceState(history.state, '', PAGE_URL)
})

// landFromTrackedLink puts the page at the address a tracked link's click redirects to.
function landFromTrackedLink(search: string, hash = '') {
  history.replaceState(history.state, '', `${window.location.pathname}${search}${hash}`)
}

test('batches tracked events into one authenticated POST after the flush delay', async () => {
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)

  track('signup', { plan: 'pro' })
  track('click')
  expect(fetchStub).not.toHaveBeenCalled()

  await vi.advanceTimersByTimeAsync(200)

  const requests = sentRequests.map((request) => ({
    url: request.url,
    method: request.method,
    collectKey: request.headers.get('x-collect-key'),
  }))
  expect(requests).toEqual([
    { url: 'https://collect.example/collect/events', method: 'POST', collectKey: 'ck_test' },
  ])
  const { events } = await sentBody('/collect/events')
  expect(events.map((e) => e.action)).toEqual(['signup', 'click'])
  expect(events[0]?.properties).toEqual({ plan: 'pro' })
  expect(events[1]?.properties).toBeNull()
})

test('reuses the visitor id from the cookie and persists a new one', async () => {
  document.cookie = 'sph_vid_ck_test=existing-visitor; Path=/'
  const first = await loadTracker()
  first.initTracking(CONFIG)
  first.track('a')
  await vi.advanceTimersByTimeAsync(200)
  const { events: firstEvents } = await sentBody('/collect/events')
  expect(firstEvents[0]?.visitorId).toBe('existing-visitor')

  clearVisitorCookie()
  const second = await loadTracker()
  second.initTracking(CONFIG)
  expect(document.cookie).toMatch(/sph_vid_ck_test=[^;]+/)
})

test('identify posts the visitor id with nulls for missing fields', async () => {
  const { initTracking, identify } = await loadTracker()
  initTracking(CONFIG)

  await identify({ email: 'a@example.com' })

  const body = await sentBody('/collect/identify')
  expect(body).toMatchObject({
    email: 'a@example.com',
    phone: null,
    subjectId: null,
    identityToken: null,
    traits: null,
  })
  expect(body.visitorId).toEqual(expect.any(String))
})

const START_LINK = { url: 'https://t.me/acme_bot?start=tok', expiresAt: '2026-12-02T00:00:00Z' }

function answerStartLink(status: number, body: unknown) {
  fetchStub.mockImplementation(async () =>
    Promise.resolve(
      Response.json(body, { status, headers: { 'content-type': 'application/json' } }),
    ),
  )
}

test('telegramStartLink asks for a link for the current visitor and returns its url', async () => {
  document.cookie = 'sph_vid_ck_test=existing-visitor; Path=/'
  answerStartLink(200, START_LINK)
  const { initTracking, telegramStartLink } = await loadTracker()
  initTracking(CONFIG)

  await expect(telegramStartLink()).resolves.toBe(START_LINK.url)

  const request = sentRequests.find((r) => r.url.endsWith('/collect/telegram-start-links'))
  expect(request?.method).toBe('POST')
  expect(request?.headers.get('x-collect-key')).toBe('ck_test')
  expect(await sentBody('/collect/telegram-start-links')).toMatchObject({
    visitorId: 'existing-visitor',
  })
})

test("telegramStartLink carries the Identity token of the page's latest identify", async () => {
  const { initTracking, identify, telegramStartLink } = await loadTracker()
  initTracking(CONFIG)
  await identify({ identityToken: 'signed.by.server' })
  answerStartLink(200, START_LINK)

  await telegramStartLink()

  expect(await sentBody('/collect/telegram-start-links')).toMatchObject({
    identityToken: 'signed.by.server',
  })
})

test('telegramStartLink is null when the workspace has no bot to link to', async () => {
  answerStartLink(422, { title: 'Unprocessable Entity', status: 422 })
  const { initTracking, telegramStartLink } = await loadTracker()
  initTracking(CONFIG)

  await expect(telegramStartLink()).resolves.toBeNull()
})

test('telegramStartLink is null when the request fails, and when tracking never started', async () => {
  const started = await loadTracker()
  started.initTracking(CONFIG)
  fetchStub.mockRejectedValue(new TypeError('Failed to fetch'))
  await expect(started.telegramStartLink()).resolves.toBeNull()

  const idle = await loadTracker()
  await expect(idle.telegramStartLink()).resolves.toBeNull()
})

test("identify sends the browser's time zone and language, and what sent it", async () => {
  const { initTracking, identify } = await loadTracker()
  initTracking(CONFIG)

  await identify({ email: 'a@example.com' })

  const body = await sentBody('/collect/identify')
  expect(body.context).toEqual({
    timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    locale: navigator.language,
    library: { name: '@sphericon/analytics', version: expect.any(String) },
  })
})

test('identify gives up on an instance that stays unreachable, and resolves', async () => {
  fetchStub.mockRejectedValue(new TypeError('Failed to fetch'))
  const { initTracking, identify } = await loadTracker()
  initTracking(CONFIG)

  const identified = identify({ email: 'a@example.com' })
  await vi.advanceTimersByTimeAsync(60_000)

  await expect(identified).resolves.toBeUndefined()
})

test('an identify the instance could not take is sent again, before the one made after it', async () => {
  fetchStub.mockResolvedValueOnce(new Response(null, { status: 503 }))
  const { initTracking, identify } = await loadTracker()
  initTracking(CONFIG)

  const first = identify({ subjectId: 'first' })
  const second = identify({ subjectId: 'second' })
  await vi.advanceTimersByTimeAsync(1000)
  await Promise.all([first, second])

  const bodies = await sentBodies('/collect/identify')
  const sent = bodies.map(({ subjectId }) => subjectId)
  expect(sent).toEqual(['first', 'first', 'second'])
})

test('an identify being sent again survives a refresh of the workspace settings', async () => {
  fetchStub.mockResolvedValueOnce(new Response(null, { status: 503 }))
  const { configureTrackerConsent, initTracking, identify } = await loadTracker()
  initTracking(CONFIG)

  const identified = identify({ subjectId: 'kept' })
  await vi.advanceTimersByTimeAsync(100)
  configureTrackerConsent(null)
  await vi.advanceTimersByTimeAsync(5000)
  configureTrackerConsent({ requireTrackerConsent: false, sites: [] })
  await identified

  const bodies = await sentBodies('/collect/identify')
  const sent = bodies.map(({ subjectId }) => subjectId)
  expect(sent).toEqual(['kept', 'kept'])
})

test('a withdrawal drops an identify that has not landed', async () => {
  fetchStub.mockResolvedValue(new Response(null, { status: 503 }))
  const { initTracking, identify, setTrackerConsent } = await loadTracker()
  initTracking(CONFIG)

  const identified = identify({ subjectId: 'withdrawn' })
  await vi.advanceTimersByTimeAsync(100)
  setTrackerConsent('denied')
  await identified
  setTrackerConsent('granted')
  await vi.advanceTimersByTimeAsync(60_000)

  const bodies = await sentBodies('/collect/identify')
  const sent = bodies.map(({ subjectId }) => subjectId)
  expect(sent).toEqual(['withdrawn'])
})

test('pagehide sends an identify that waits for the one before it', async () => {
  fetchStub.mockResolvedValueOnce(new Response(null, { status: 503 }))
  const { initTracking, identify } = await loadTracker()
  initTracking(CONFIG)
  const identified = [identify({ subjectId: 'first' }), identify({ subjectId: 'second' })]
  await vi.advanceTimersByTimeAsync(100)

  window.dispatchEvent(new Event('pagehide'))
  await flushMicrotasks()
  const bodies = await sentBodies('/collect/identify')
  // Later tests share the page: this tracker is left with nothing to send.
  await vi.advanceTimersByTimeAsync(1000)
  await Promise.all(identified)

  const sent = bodies.map(({ subjectId }) => subjectId)
  expect(sent).toEqual(['first', 'first', 'second'])
})

test('an identify the instance refuses is not sent again', async () => {
  fetchStub.mockResolvedValue(new Response(null, { status: 400 }))
  const { initTracking, identify } = await loadTracker()
  initTracking(CONFIG)

  await identify({ subjectId: 'refused' })
  await vi.advanceTimersByTimeAsync(60_000)

  const bodies = await sentBodies('/collect/identify')
  const sent = bodies.map(({ subjectId }) => subjectId)
  expect(sent).toEqual(['refused'])
})

const QUEUE_KEY = 'sph_q_ck_test'

interface Sent {
  clientEventId?: string
  action: string
}

async function sentEvents(): Promise<Sent[][]> {
  const bodies = await sentBodies('/collect/events')
  return bodies.map((b) => b.events)
}

async function sentActions(): Promise<string[][]> {
  const batches = await sentEvents()
  return batches.map((batch) => batch.map((event) => event.action))
}

function storedQueue(): Sent[] {
  const raw: Sent[] = JSON.parse(localStorage.getItem(QUEUE_KEY) ?? '[]')
  return raw
}

// The collector records accepted Events by their id, as the real collector does. A deferred
// response keeps a submission unresolved while the browser accepts more Events or hides the page.
function collector(...responses: Promise<Response>[]) {
  const received = Promise.withResolvers<undefined>()
  const firstFinished = Promise.withResolvers<undefined>()
  const nextFinished = Promise.withResolvers<undefined>()
  const accepted = new Map<string | undefined, Sent>()
  let next = 0
  fetchStub.mockImplementation(async (input, init) => {
    const request = new Request(input, init)
    const body: SentBody = await request.json()
    const sequence = next++
    if (sequence === 0) {
      received.resolve(undefined)
    }
    try {
      const response = await (responses[sequence] ??
        Promise.resolve(new Response(null, { status: 204 })))
      if (response.ok) {
        for (const event of body.events) {
          accepted.set(event.clientEventId, event)
        }
      }
      return response
    } finally {
      const finished = sequence === 0 ? firstFinished : nextFinished
      finished.resolve(undefined)
    }
  })
  return {
    accepted,
    received: received.promise,
    firstFinished: firstFinished.promise,
    nextFinished: nextFinished.promise,
  }
}

test('every event carries a clientEventId, generated once and reused on a retry', async () => {
  fetchStub.mockRejectedValueOnce(new TypeError('Failed to fetch'))
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)

  track('first')
  await vi.advanceTimersByTimeAsync(200)
  await vi.advanceTimersByTimeAsync(1000)

  const [first, retry] = await sentEvents()
  expect(first?.[0]?.clientEventId).toEqual(expect.any(String))
  expect(retry?.[0]?.clientEventId).toBe(first?.[0]?.clientEventId)
})

test('every attempt of a batch says when it was sent and what sent it', async () => {
  vi.setSystemTime('2026-03-01T10:00:00.000Z')
  fetchStub.mockResolvedValueOnce(new Response(null, { status: 503 }))
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)

  track('first')
  await vi.advanceTimersByTimeAsync(1200)

  const library = { name: '@sphericon/analytics', version: expect.any(String) }
  const occurredAt = '2026-03-01T10:00:00.000Z'
  expect(await sentBodies('/collect/events')).toMatchObject([
    { sentAt: '2026-03-01T10:00:00.200Z', context: { library }, events: [{ occurredAt }] },
    { sentAt: '2026-03-01T10:00:01.200Z', context: { library }, events: [{ occurredAt }] },
  ])
})

test('an event the instance answers as failed is not sent again', async () => {
  const error = { status: 400, code: 'validation_failed' }
  fetchStub.mockResolvedValue(
    Response.json({ results: [{ index: 0, status: 'failed', error }] }, { status: 200 }),
  )
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)

  track('refused')
  await vi.advanceTimersByTimeAsync(60_000)

  expect(await sentActions()).toEqual([['refused']])
  expect(storedQueue()).toEqual([])
})

test('an event whose properties are not JSON is reported to the page and holds up no other', async () => {
  const reported = vi.spyOn(window, 'reportError').mockReturnValue()
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)
  const circular: Record<string, unknown> = {}
  circular['self'] = circular

  track('bad', circular)
  track('good')
  await vi.advanceTimersByTimeAsync(200)

  expect(reported).toHaveBeenCalledExactlyOnceWith(expect.any(TypeError))
  expect(await sentActions()).toEqual([['good']])
})

// An instance that refuses a whole batch for the Event named bad and accepts any other.
async function refuseBad(request: Request, status: number, accepted: string[]): Promise<Response> {
  const { events }: SentBody = await request.json()
  const actions = events.map((event) => event.action)
  if (actions.includes('bad')) {
    return new Response(null, { status })
  }
  accepted.push(...actions)
  return Response.json({ results: [] })
}

test.each([400, 413])('a batch answered %i loses only the event at fault', async (status) => {
  const accepted: string[] = []
  fetchStub.mockImplementation(async (input, init) =>
    refuseBad(new Request(input, init), status, accepted),
  )
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)

  for (const action of ['a', 'b', 'bad', 'c', 'd']) {
    track(action)
  }

  await vi.waitFor(() => expect(storedQueue()).toEqual([]))
  expect(accepted).toEqual(['a', 'b', 'c', 'd'])
})

test('an event that failed to send stays in the browser queue until it is accepted', async () => {
  fetchStub.mockRejectedValueOnce(new TypeError('Failed to fetch'))
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)

  track('first')
  await vi.advanceTimersByTimeAsync(200)
  expect(storedQueue().map((e) => e.action)).toEqual(['first'])

  await vi.advanceTimersByTimeAsync(1000)
  expect(storedQueue()).toEqual([])
})

test('429 and 5xx are retried, honouring Retry-After', async () => {
  fetchStub.mockResolvedValueOnce(
    new Response(null, { status: 503, headers: { 'retry-after': '5' } }),
  )
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)

  track('first')
  await vi.advanceTimersByTimeAsync(200)
  await vi.advanceTimersByTimeAsync(4000)
  const duringRetryAfter = await sentActions()
  expect(duringRetryAfter).toEqual([['first']])

  await vi.advanceTimersByTimeAsync(1000)
  const afterRetry = await sentActions()
  expect(afterRetry).toEqual([['first'], ['first']])
  expect(storedQueue()).toEqual([])
})

test('the backoff grows while the instance keeps failing', async () => {
  fetchStub.mockResolvedValue(new Response(null, { status: 500 }))
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)

  track('first')
  await vi.advanceTimersByTimeAsync(200)
  await vi.advanceTimersByTimeAsync(1000)
  const firstRetry = await sentActions()
  expect(firstRetry).toEqual([['first'], ['first']])

  await vi.advanceTimersByTimeAsync(1999)
  const duringBackoff = await sentActions()
  expect(duringBackoff).toEqual([['first'], ['first']])
  await vi.advanceTimersByTimeAsync(1)
  const secondRetry = await sentActions()
  expect(secondRetry).toEqual([['first'], ['first'], ['first']])
})

test('a 4xx other than 429 drops the batch instead of retrying it', async () => {
  fetchStub.mockResolvedValueOnce(new Response(null, { status: 400 }))
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)

  track('bad')
  await vi.advanceTimersByTimeAsync(200)
  await vi.advanceTimersByTimeAsync(60_000)

  const attempts = await sentActions()
  expect(attempts).toEqual([['bad']])
  expect(storedQueue()).toEqual([])
})

test('events left in the browser queue are sent on the next page load', async () => {
  localStorage.setItem(
    QUEUE_KEY,
    JSON.stringify([
      {
        visitorId: 'v',
        action: 'left over',
        properties: null,
        occurredAt: '2026-01-01T00:00:00.000Z',
        clientEventId: 'id-1',
      },
    ]),
  )
  const { initTracking } = await loadTracker()
  initTracking(CONFIG)
  await vi.advanceTimersByTimeAsync(200)

  expect(await sentEvents()).toEqual([
    [expect.objectContaining({ action: 'left over', clientEventId: 'id-1' })],
  ])
  expect(storedQueue()).toEqual([])
})

test('the queue never grows past its bound and drops the oldest first', async () => {
  fetchStub.mockResolvedValue(new Response(null, { status: 503 }))
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)

  for (let i = 0; i < 150; i += 1) {
    track(`e${i}`)
  }
  await vi.advanceTimersByTimeAsync(200)

  const actions = storedQueue().map((e) => e.action)
  const newestActions = Array.from({ length: 100 }, (_, i) => `e${i + 50}`)
  expect(actions).toEqual(newestActions)
})

test('a corrupt stored queue is ignored', async () => {
  localStorage.setItem(QUEUE_KEY, '{not json')
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)

  track('ok')
  await vi.advanceTimersByTimeAsync(200)

  expect(await sentEvents()).toEqual([[expect.objectContaining({ action: 'ok' })]])
})

test('calls made before init are queued on window._spq and replayed by init', async () => {
  const { initTracking, track, identify } = await loadTracker()

  track('early', { a: 1 })
  await identify({ subjectId: 's1' })
  const commands = window._spq
  expect(commands).toEqual([
    ['track', 'early', { a: 1 }],
    ['identify', { subjectId: 's1' }],
  ])

  initTracking(CONFIG)
  await vi.advanceTimersByTimeAsync(200)

  const { subjectId } = await sentBody('/collect/identify')
  const { events } = await sentBody('/collect/events')
  expect(subjectId).toBe('s1')
  expect(events[0]?.action).toBe('early')
})

test('resolves the config from an init command in the async stub queue', async () => {
  window._spq = [
    ['init', { collectKey: '   ', baseUrl: '' }],
    ['init', { collectKey: ' ck_queue ', baseUrl: 'https://q.example' }],
    ['track', 'from-stub', undefined],
  ]
  const { initTracking } = await loadTracker()

  initTracking()
  await vi.advanceTimersByTimeAsync(200)

  const { url, collectKey } = firstCall()
  expect(url).toBe('https://q.example/collect/events')
  expect(collectKey).toBe('ck_queue')
})

test('commands pushed to window._spq after init are processed immediately', async () => {
  const { initTracking } = await loadTracker()
  initTracking(CONFIG)

  window._spq?.push(
    ['init', CONFIG],
    ['identify', { email: 'p@example.com' }],
    ['track', 'pushed', undefined],
  )
  await vi.advanceTimersByTimeAsync(200)

  const { email } = await sentBody('/collect/identify')
  const { events } = await sentBody('/collect/events')
  expect(email).toBe('p@example.com')
  expect(events[0]?.action).toBe('pushed')
})

test('init without a usable collect key does not start tracking', async () => {
  const { initTracking, track } = await loadTracker()

  initTracking({ collectKey: ' ', baseUrl: '' })
  track('ignored')
  await vi.advanceTimersByTimeAsync(200)

  expect(fetchStub).not.toHaveBeenCalled()
})

test('a second init is ignored', async () => {
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)
  initTracking({ collectKey: 'other', baseUrl: 'https://other.example' })

  track('x')
  await vi.advanceTimersByTimeAsync(200)

  expect(firstCall().url).toBe('https://collect.example/collect/events')
})

// Settles the promise chains queued so far, letting no timer run.
async function flushMicrotasks(rounds = 20): Promise<void> {
  if (rounds > 0) {
    await Promise.resolve()
    await flushMicrotasks(rounds - 1)
  }
}

test('pagehide flushes pending events without waiting for the timer', async () => {
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)
  track('leaving')

  window.dispatchEvent(new Event('pagehide'))
  // The request starts before any timer may run: a page that is unloading runs none.
  await flushMicrotasks()

  // Trackers loaded by earlier tests keep their pagehide listeners, so look for this event only.
  const batches = await sentEvents()
  const sent = batches.flat().filter((e) => e.action === 'leaving')
  expect(sent).toMatchObject([{ action: 'leaving' }])
})

test('appending during a submission preserves its batch and delivers the newer events afterward', async () => {
  const first = Promise.withResolvers<Response>()
  const server = collector(first.promise)
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)
  track('first')
  await vi.advanceTimersByTimeAsync(200)
  await server.received

  track('newer')
  await vi.advanceTimersByTimeAsync(200)

  const awaiting = storedQueue().map((event) => event.action)
  const acceptedBeforeResponse = [...server.accepted.values()]
  expect(awaiting).toEqual(['first', 'newer'])
  expect(acceptedBeforeResponse).toEqual([])

  first.resolve(new Response(null, { status: 204 }))
  await server.firstFinished
  await vi.advanceTimersByTimeAsync(200)
  await server.nextFinished
  await vi.advanceTimersByTimeAsync(0)

  const delivered = [...server.accepted.values()].map((event) => event.action)
  const remaining = storedQueue()
  expect(delivered).toEqual(['first', 'newer'])
  expect(remaining).toEqual([])
})

test('a final refusal discards only the refused batch and preserves newer events', async () => {
  const first = Promise.withResolvers<Response>()
  const server = collector(first.promise)
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)
  track('refused')
  await vi.advanceTimersByTimeAsync(200)
  await server.received
  track('newer')
  await vi.advanceTimersByTimeAsync(200)

  first.resolve(new Response(null, { status: 400 }))
  await server.firstFinished
  await vi.advanceTimersByTimeAsync(0)

  const awaiting = storedQueue().map((event) => event.action)
  const acceptedBeforeNextFlush = [...server.accepted.values()]
  expect(awaiting).toEqual(['newer'])
  expect(acceptedBeforeNextFlush).toEqual([])

  await vi.advanceTimersByTimeAsync(200)
  await server.nextFinished
  await vi.advanceTimersByTimeAsync(0)

  const delivered = [...server.accepted.values()].map((event) => event.action)
  const remaining = storedQueue()
  expect(delivered).toEqual(['newer'])
  expect(remaining).toEqual([])
})

test('a result without an HTTP response retains the queue for a later flush', async () => {
  const first = Promise.withResolvers<Response>()
  const server = collector(first.promise)
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)
  track('unconfirmed')
  await vi.advanceTimersByTimeAsync(200)
  await server.received

  // An error Ky cannot retry settles the generated client without an HTTP response.
  first.reject(new Error('request could not be prepared'))
  await server.firstFinished
  await vi.advanceTimersByTimeAsync(1000)

  const awaiting = storedQueue().map((event) => event.action)
  const acceptedBeforeTrigger = [...server.accepted.values()]
  expect(awaiting).toEqual(['unconfirmed'])
  expect(acceptedBeforeTrigger).toEqual([])

  track('later')
  await vi.advanceTimersByTimeAsync(200)
  await server.nextFinished
  await vi.advanceTimersByTimeAsync(0)

  const delivered = [...server.accepted.values()].map((event) => event.action)
  const remaining = storedQueue()
  expect(delivered).toEqual(['unconfirmed', 'later'])
  expect(remaining).toEqual([])
})

test('pagehide during a submission leaves it active and keeps newer events recoverable', async () => {
  const first = Promise.withResolvers<Response>()
  const server = collector(first.promise)
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)
  track('first')
  await vi.advanceTimersByTimeAsync(200)
  await server.received
  track('newer')

  window.dispatchEvent(new Event('pagehide'))
  await vi.advanceTimersByTimeAsync(1000)

  const awaiting = storedQueue().map((event) => event.action)
  const acceptedBeforeResponse = [...server.accepted.values()]
  expect(awaiting).toEqual(['first', 'newer'])
  expect(acceptedBeforeResponse).toEqual([])

  first.resolve(new Response(null, { status: 204 }))
  await server.firstFinished
  await vi.advanceTimersByTimeAsync(200)
  await server.nextFinished
  await vi.advanceTimersByTimeAsync(0)

  const delivered = [...server.accepted.values()].map((event) => event.action)
  const remaining = storedQueue()
  expect(delivered).toEqual(['first', 'newer'])
  expect(remaining).toEqual([])
})

test('queue overflow does not change the batch already being submitted', async () => {
  const first = Promise.withResolvers<Response>()
  const server = collector(first.promise)
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)
  track('in flight')
  await vi.advanceTimersByTimeAsync(200)
  await server.received

  const newer = Array.from({ length: 100 }, (_, index) => `newer ${index}`)
  for (const action of newer) {
    track(action)
  }
  await vi.advanceTimersByTimeAsync(200)

  const awaiting = storedQueue().map((event) => event.action)
  expect(awaiting).toEqual(newer)

  first.resolve(new Response(null, { status: 204 }))
  await server.firstFinished
  await vi.advanceTimersByTimeAsync(200)
  await server.nextFinished
  await vi.advanceTimersByTimeAsync(0)

  const delivered = [...server.accepted.values()].map((event) => event.action)
  const remaining = storedQueue()
  expect(delivered).toEqual(['in flight', ...newer])
  expect(remaining).toEqual([])
})

// Fetch fails a keepalive request over 64 KiB, counted with the page's others in flight, as if the
// network were down.
const KEEPALIVE_LIMIT = 64 * 1024

// Each request to /collect/events, by its size, its keepalive and the actions it carried.
async function eventRequests() {
  const requests = sentRequests.filter((request) => request.url.endsWith('/collect/events'))
  return Promise.all(
    requests.map(async (request) => {
      const text = await request.clone().text()
      const { events }: SentBody = JSON.parse(text)
      return {
        bytes: new TextEncoder().encode(text).length,
        keepalive: request.keepalive,
        actions: events.map((event) => event.action),
      }
    }),
  )
}

test('a stored queue over the keepalive limit is delivered in order over several requests', async () => {
  // Two bytes a character in UTF-8, so a count of characters would let a request over the limit.
  const stored = Array.from({ length: 100 }, (_, index) => ({
    visitorId: 'v',
    action: `stored ${index}`,
    properties: { title: 'é'.repeat(500) },
    occurredAt: '2026-01-01T00:00:00.000Z',
    clientEventId: `id-${index}`,
  }))
  localStorage.setItem(QUEUE_KEY, JSON.stringify(stored))
  const { initTracking } = await loadTracker()
  initTracking(CONFIG)
  await vi.advanceTimersByTimeAsync(5000)

  const requests = await eventRequests()
  const remaining = storedQueue()
  expect(Math.max(...requests.map(({ bytes }) => bytes))).toBeLessThan(KEEPALIVE_LIMIT)
  expect(requests.every(({ keepalive }) => keepalive)).toBe(true)
  expect(requests.flatMap(({ actions }) => actions)).toEqual(stored.map(({ action }) => action))
  expect(remaining).toEqual([])
})

test('an event over the keepalive limit goes alone and without keepalive', async () => {
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)
  track('before')
  track('large', { text: 'a'.repeat(KEEPALIVE_LIMIT) })
  track('after')
  await vi.advanceTimersByTimeAsync(1000)

  const requests = await eventRequests()
  const remaining = storedQueue()
  expect(requests).toMatchObject([
    { keepalive: true, actions: ['before'] },
    { keepalive: false, actions: ['large'] },
    { keepalive: true, actions: ['after'] },
  ])
  expect(remaining).toEqual([])
})

test('trackPageView sends a page.view event with the page details', async () => {
  const { initTracking, trackPageView } = await loadTracker()
  initTracking(CONFIG)
  const page = { path: '/p', url: 'https://x/p', title: 'P', referrer: '', locale: 'en' }

  trackPageView(page)
  await vi.advanceTimersByTimeAsync(200)

  const { events } = await sentBody('/collect/events')
  expect(events[0]).toMatchObject({ action: 'page.view', properties: page })
})

test('a new visitor id is a UUID kept in the visitor cookie', async () => {
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)
  track('a')
  await vi.advanceTimersByTimeAsync(200)

  const { events } = await sentBody('/collect/events')
  const visitorId = events[0]?.visitorId
  expect(visitorId).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/)
  expect(document.cookie).toContain(`sph_vid_ck_test=${visitorId}`)
})

test('an empty visitor cookie is replaced by a new id', async () => {
  document.cookie = 'sph_vid_ck_test=; Path=/'
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)
  track('a')
  await vi.advanceTimersByTimeAsync(200)

  const { events } = await sentBody('/collect/events')
  expect(events[0]?.visitorId).toMatch(/.+/)
})

test('an untyped snippet queue may omit the config base url and the identify payload', async () => {
  // The inline snippet is plain JS, so its queue is not checked against the command types.
  window._spq = JSON.parse('[["init", {"collectKey": "ck_snippet"}], ["identify"]]')
  const { initTracking } = await loadTracker()

  initTracking()
  await vi.advanceTimersByTimeAsync(200)

  const { url } = firstCall()
  expect(url).toBe(`${location.origin}/collect/identify`)
  expect(await sentBody('/collect/identify')).toMatchObject({ email: null, traits: null })
})

// reset (ADR 0171) is a site's sign-out: the browser forgets the Identity token, so the next start
// link asks for the visitor's, and starts a visitor of its own.
test('reset forgets the identity token and starts a new visitor', async () => {
  document.cookie = 'sph_vid_ck_test=signed-in-visitor; Path=/'
  const { initTracking, identify, reset, telegramStartLink } = await loadTracker()
  initTracking(CONFIG)
  await identify({ identityToken: 'signed.by.server' })

  reset()
  answerStartLink(200, START_LINK)
  await telegramStartLink()

  const body = await sentBody('/collect/telegram-start-links')
  expect(body).toMatchObject({ identityToken: null })
  expect(body.visitorId).not.toBe('signed-in-visitor')
  expect(document.cookie).toContain(`sph_vid_ck_test=${body.visitorId}`)
})

test('reset through the queue before the tracker starts applies once it does', async () => {
  document.cookie = 'sph_vid_ck_test=earlier-visitor; Path=/'
  window._spq = [['reset']]
  const { initTracking, identify } = await loadTracker()
  initTracking(CONFIG)

  await identify({ email: 'a@example.com' })

  const body = await sentBody('/collect/identify')
  expect(body.visitorId).not.toBe('earlier-visitor')
})

test('a Link identity token is taken off the address on load, the rest of it kept as it was', async () => {
  landFromTrackedLink('?utm_source=mail&sph_lit=tok.en.sig&q=a%20b', '#top')
  const { initTracking } = await loadTracker()

  initTracking(CONFIG)
  const address = `${window.location.search}${window.location.hash}`
  window.dispatchEvent(new Event('keydown'))
  await vi.advanceTimersByTimeAsync(0)

  expect(address).toBe('?utm_source=mail&q=a%20b#top')
  expect(await sentBodies('/collect/link-identities')).toMatchObject([{ token: 'tok.en.sig' }])
})

test.each(['pointerdown', 'keydown', 'touchstart'])(
  'the token is sent with the visitor on the first %s, and only once',
  async (interaction) => {
    document.cookie = 'sph_vid_ck_test=clicking-visitor; Path=/'
    landFromTrackedLink('?sph_lit=tok.en.sig')
    const { initTracking } = await loadTracker()
    initTracking(CONFIG)
    await vi.advanceTimersByTimeAsync(1000)
    const beforeInteraction = await sentBodies('/collect/link-identities')

    window.dispatchEvent(new Event(interaction))
    window.dispatchEvent(new Event('pointerdown'))
    await vi.advanceTimersByTimeAsync(0)

    expect(beforeInteraction).toEqual([])
    expect(await sentBodies('/collect/link-identities')).toEqual([
      { visitorId: 'clicking-visitor', token: 'tok.en.sig' },
    ])
  },
)

test('a page without a token sends none on an interaction', async () => {
  const { initTracking } = await loadTracker()
  initTracking(CONFIG)

  window.dispatchEvent(new Event('keydown'))
  await vi.advanceTimersByTimeAsync(0)

  expect(await sentBodies('/collect/link-identities')).toEqual([])
})

test('reset forgets the token before it is sent', async () => {
  landFromTrackedLink('?sph_lit=tok.en.sig')
  const { initTracking, reset } = await loadTracker()
  initTracking(CONFIG)

  reset()
  window.dispatchEvent(new Event('keydown'))
  await vi.advanceTimersByTimeAsync(0)

  expect(await sentBodies('/collect/link-identities')).toEqual([])
})

test('a broken token is taken off the address and starts nothing', async () => {
  landFromTrackedLink('?sph_lit=%E0&utm_source=mail')
  const { initTracking } = await loadTracker()

  initTracking(CONFIG)
  const address = window.location.search
  window.dispatchEvent(new Event('keydown'))
  await vi.advanceTimersByTimeAsync(0)

  expect(address).toBe('?utm_source=mail')
  expect(await sentBodies('/collect/link-identities')).toEqual([])
})

test('an early pending choice protects prior storage and drops calls before grant in the same queue', async () => {
  document.cookie = 'sph_vid_ck_test=returning-visitor; Path=/'
  const previous = JSON.stringify([
    {
      visitorId: 'returning-visitor',
      action: 'earlier-page',
      properties: null,
      occurredAt: '2026-01-01T00:00:00.000Z',
      clientEventId: 'prior-event',
    },
  ])
  localStorage.setItem(QUEUE_KEY, previous)
  const storageRead = vi.spyOn(Storage.prototype, 'getItem')
  landFromTrackedLink('?sph_lit=link-token')
  window._spq = [
    ['setTrackerConsent', 'pending'],
    ['identify', { identityToken: 'unconsented' }],
    ['track', 'before-grant', undefined],
  ]
  const tracker = await loadTracker()
  const changes: TrackerConsent[] = []
  const unsubscribe = tracker.onTrackerConsentChange((state) => {
    changes.push(state)
  })
  tracker.initTracking(CONFIG)

  await vi.advanceTimersByTimeAsync(200)
  const state = tracker.getTrackerConsent()
  const link = await tracker.telegramStartLink()
  expect(state).toBe('pending')
  expect(storageRead).not.toHaveBeenCalledWith(QUEUE_KEY)
  storageRead.mockRestore()
  expect(localStorage.getItem(QUEUE_KEY)).toBe(previous)
  expect(document.cookie).toContain('sph_vid_ck_test=returning-visitor')
  expect(window.location.search).toBe('?sph_lit=link-token')
  expect(link).toBeNull()
  expect(sentRequests).toEqual([])

  window._spq.push(
    ['track', 'still-pending', undefined],
    ['setTrackerConsent', 'granted'],
    ['track', 'after-grant', undefined],
  )
  tracker.setTrackerConsent('granted')
  await vi.advanceTimersByTimeAsync(200)

  const actions = await sentActions()
  const identifies = await sentBodies('/collect/identify')
  expect(actions).toEqual([['earlier-page', 'after-grant']])
  expect(identifies).toEqual([])
  expect(window.location.search).toBe('')
  expect(changes).toEqual(['pending', 'granted'])
  unsubscribe()
})

function currentPageView() {
  return {
    path: location.pathname,
    url: location.href,
    title: document.title,
    referrer: document.referrer,
    locale: navigator.language,
  }
}

test('a custom banner queues a returning visitor’s saved grant and current page view at startup', async () => {
  landFromTrackedLink('?journey=returning')
  window._spq = [
    ['setTrackerConsent', 'granted'],
    ['track', 'page.view', currentPageView()],
  ]
  fetchStub.mockResolvedValueOnce(
    Response.json({ requireTrackerConsent: true, sites: [], forms: [] }),
  )
  const tracker = await loadTracker(false)
  tracker.initTracking(CONFIG)
  await vi.waitFor(() => expect(tracker.getTrackerConsent()).toBe('granted'))
  await vi.advanceTimersByTimeAsync(200)

  const { events } = await sentBody('/collect/events')
  expect(events).toEqual([
    expect.objectContaining({
      action: 'page.view',
      properties: expect.objectContaining({ url: expect.stringContaining('?journey=returning') }),
    }),
  ])
})

test('a custom banner reports the current page after a first-time grant without replaying earlier activity', async () => {
  landFromTrackedLink('?journey=entry')
  window._spq = [['setTrackerConsent', 'pending']]
  fetchStub.mockResolvedValueOnce(
    Response.json({ requireTrackerConsent: true, sites: [], forms: [] }),
  )
  const tracker = await loadTracker(false)
  tracker.initTracking(CONFIG)
  await vi.waitFor(() => expect(tracker.getTrackerConsent()).toBe('pending'))

  window._spq.push(['track', 'earlier.activity', undefined])
  await vi.advanceTimersByTimeAsync(200)
  expect(await sentActions()).toEqual([])

  landFromTrackedLink('?journey=current')
  window._spq.push(['setTrackerConsent', 'granted'], ['track', 'page.view', currentPageView()])
  await vi.advanceTimersByTimeAsync(200)

  const { events } = await sentBody('/collect/events')
  expect(await sentActions()).toEqual([['page.view']])
  expect(events[0]?.properties).toMatchObject({ url: expect.stringContaining('?journey=current') })
})

test('withdrawal cancels retries and a regrant uses a fresh Visitor without the prior Identity token', async () => {
  document.cookie = 'sph_vid_ck_test=prior-visitor; Path=/'
  const tracker = await loadTracker()
  tracker.initTracking(CONFIG)
  await tracker.identify({ identityToken: 'old.identity.token' })
  fetchStub.mockResolvedValueOnce(new Response(null, { status: 503 }))
  tracker.track('awaiting-retry')
  await vi.advanceTimersByTimeAsync(200)

  tracker.setTrackerConsent('denied')
  tracker.reset()
  tracker.track('after-withdrawal')
  const push = await tracker.subscribeToPush()
  const denied = tracker.getTrackerConsent()
  expect(denied).toBe('denied')
  expect(push).toBe('unavailable')
  expect(document.cookie).not.toContain('sph_vid_ck_test=')
  expect(localStorage.getItem(QUEUE_KEY)).toBeNull()

  await vi.advanceTimersByTimeAsync(1000)
  tracker.setTrackerConsent('granted')
  tracker.track('after-regrant')
  await vi.advanceTimersByTimeAsync(200)
  answerStartLink(200, START_LINK)
  await tracker.telegramStartLink()

  const events = await sentEvents()
  expect(events).toMatchObject([[{ action: 'awaiting-retry' }], [{ action: 'after-regrant' }]])
  const link = await sentBody('/collect/telegram-start-links')
  expect(link.visitorId).not.toBe('prior-visitor')
  expect(link.identityToken).toBeNull()
})

test('the off default replays initial tracking calls in order after the Form host responds', async () => {
  const tracker = await loadTracker(false)
  const policy = Promise.withResolvers<Response>()
  fetchStub.mockImplementationOnce(async () => policy.promise)
  window._spq = [['track', 'queued-before-installation', undefined]]
  tracker.initTracking(CONFIG)
  tracker.track('queued-during-lookup')
  await vi.advanceTimersByTimeAsync(200)

  expect(document.cookie).not.toContain('sph_vid_ck_test=')
  expect(localStorage.getItem(QUEUE_KEY)).toBeNull()
  expect(sentRequests.map(({ url }) => url)).toEqual([
    'https://collect.example/forms/config?key=ck_test',
  ])

  policy.resolve(Response.json({ requireTrackerConsent: false, sites: [], forms: [] }))
  await vi.waitFor(() => expect(tracker.getTrackerConsent()).toBe('granted'))
  await vi.advanceTimersByTimeAsync(200)

  expect(await sentActions()).toEqual([['queued-before-installation', 'queued-during-lookup']])
})

test('a Workspace policy refresh pauses tracking without overwriting a later site choice', async () => {
  const tracker = await loadTracker()
  const changes: TrackerConsent[] = []
  tracker.initTracking(CONFIG)
  const unsubscribe = tracker.onTrackerConsentChange((state) => {
    changes.push(state)
  })

  tracker.configureTrackerConsent({ requireTrackerConsent: true, sites: [] })
  tracker.track('workspace-requires-consent')
  tracker.setTrackerConsent('granted')
  tracker.configureTrackerConsent({ requireTrackerConsent: true, sites: [] })
  tracker.track('site-granted')
  await vi.advanceTimersByTimeAsync(200)

  expect(changes).toEqual(['pending', 'granted'])
  unsubscribe()
  tracker.configureTrackerConsent(null)
  tracker.track('configuration-expired')
  await vi.advanceTimersByTimeAsync(200)
  expect(await sentActions()).toEqual([['site-granted']])
  tracker.configureTrackerConsent({ requireTrackerConsent: false, sites: [] })
  await vi.advanceTimersByTimeAsync(200)

  const actions = await sentActions()
  expect(actions).toEqual([['site-granted'], ['configuration-expired']])
  expect(changes).toEqual(['pending', 'granted'])
})

test('calls held for the configuration leave in order, each for the person of its moment', async () => {
  document.cookie = 'sph_vid_ck_test=first-visitor; Path=/'
  const { configureTrackerConsent, initTracking, identify, reset, track } = await loadTracker()
  initTracking(CONFIG)
  configureTrackerConsent(null)

  const cart = { items: 1 }
  void identify({ subjectId: 'ada' })
  track('ada-added', cart)
  cart.items = 2
  const addedAt = new Date().toISOString()
  reset()
  void identify({ subjectId: 'grace' })
  track('grace-added')
  reset()
  void identify({ subjectId: 'joan' })
  await vi.advanceTimersByTimeAsync(5000)
  expect(sentRequests).toEqual([])
  configureTrackerConsent({ requireTrackerConsent: false, sites: [] })
  await vi.advanceTimersByTimeAsync(200)

  const identifies = await sentBodies('/collect/identify')
  expect(identifies.map(({ subjectId }) => subjectId)).toEqual(['ada', 'grace', 'joan'])
  const [ada, grace, joan] = identifies
  expect(ada?.visitorId).toBe('first-visitor')
  expect(grace?.visitorId).not.toBe(ada?.visitorId)
  expect(joan?.visitorId).not.toBe(ada?.visitorId)
  expect(joan?.visitorId).not.toBe(grace?.visitorId)
  const { events } = await sentBody('/collect/events')
  expect(events).toMatchObject([
    {
      action: 'ada-added',
      visitorId: 'first-visitor',
      properties: { items: 1 },
      occurredAt: addedAt,
    },
    { action: 'grace-added', visitorId: grace?.visitorId, occurredAt: addedAt },
  ])
  expect(document.cookie).toContain(`sph_vid_ck_test=${joan?.visitorId}`)
})

test.each(['denied', 'pending'] as const)(
  'drops the calls held for the configuration once the site reports %s',
  async (choice) => {
    const tracker = await loadTracker()
    tracker.initTracking(CONFIG)
    tracker.setTrackerConsent('granted')
    tracker.configureTrackerConsent(null)

    void tracker.identify({ subjectId: 'held' })
    tracker.track('held')
    expect(localStorage.getItem(QUEUE_KEY)).toBeNull()
    tracker.setTrackerConsent(choice)
    void tracker.identify({ subjectId: 'without-a-grant' })
    tracker.track('without-a-grant')
    tracker.setTrackerConsent('granted')
    tracker.track('after-a-new-grant')
    tracker.configureTrackerConsent({ requireTrackerConsent: false, sites: [] })
    expect(storedQueue()).toMatchObject([{ action: 'after-a-new-grant' }])
    await vi.advanceTimersByTimeAsync(200)

    expect(await sentActions()).toEqual([['after-a-new-grant']])
    expect(await sentBodies('/collect/identify')).toEqual([])
  },
)

test('a withdrawal in another tab drops the calls held for the configuration', async () => {
  const tracker = await loadTracker()
  const sibling = await loadTracker()
  tracker.initTracking(CONFIG)
  sibling.initTracking(CONFIG)
  tracker.configureTrackerConsent(null)

  tracker.track('held')
  sibling.setTrackerConsent('denied')
  await vi.waitFor(() => expect(tracker.getTrackerConsent()).toBe('denied'))
  tracker.setTrackerConsent('granted')
  tracker.track('after-a-new-grant')
  tracker.configureTrackerConsent({ requireTrackerConsent: false, sites: [] })
  await vi.advanceTimersByTimeAsync(200)

  expect(await sentActions()).toEqual([['after-a-new-grant']])
})

test('a refreshed configuration that requires consent drops the calls its default had allowed', async () => {
  const tracker = await loadTracker()
  tracker.initTracking(CONFIG)
  tracker.configureTrackerConsent(null)

  void tracker.identify({ subjectId: 'held' })
  tracker.track('held')
  tracker.configureTrackerConsent({ requireTrackerConsent: true, sites: [] })
  expect(localStorage.getItem(QUEUE_KEY)).toBeNull()
  tracker.setTrackerConsent('granted')
  tracker.track('after-a-new-grant')
  await vi.advanceTimersByTimeAsync(200)

  expect(await sentActions()).toEqual([['after-a-new-grant']])
  expect(await sentBodies('/collect/identify')).toEqual([])
})

test('an identify held for the configuration leaves its Identity token to nobody after a sign-out', async () => {
  const tracker = await loadTracker()
  tracker.initTracking(CONFIG)
  tracker.configureTrackerConsent(null)
  // The visitor cleared the site's cookies, so the call finds no Visitor to name.
  clearVisitorCookie()

  void tracker.identify({ identityToken: 'signed.out.token' })
  tracker.reset()
  tracker.configureTrackerConsent({ requireTrackerConsent: false, sites: [] })
  await flushMicrotasks()
  answerStartLink(200, START_LINK)
  await tracker.telegramStartLink()

  const identified = await sentBody('/collect/identify')
  const link = await sentBody('/collect/telegram-start-links')
  expect(identified.identityToken).toBe('signed.out.token')
  expect(link.identityToken).toBeNull()
  expect(link.visitorId).not.toBe(identified.visitorId)
})

test('calls held for the configuration are bounded, and the oldest Events give way first', async () => {
  const { configureTrackerConsent, initTracking, identify, track } = await loadTracker()
  initTracking(CONFIG)
  configureTrackerConsent(null)

  void identify({ subjectId: 'ada' })
  const actions = Array.from({ length: 101 }, (_, index) => `event-${index}`)
  for (const action of actions) {
    track(action)
  }
  configureTrackerConsent({ requireTrackerConsent: false, sites: [] })
  await vi.advanceTimersByTimeAsync(200)

  const identified = await sentBody('/collect/identify')
  expect(identified.subjectId).toBe('ada')
  // The 99 beside the Identify make the 100 calls that are held.
  expect(await sentActions()).toEqual([actions.slice(2)])
})

test('withdrawal clears a sibling tab and leaves another Workspace tracking on the same site', async () => {
  const tracker = await loadTracker()
  const sibling = await loadTracker()
  const otherWorkspace = await loadTracker()
  const otherConfig = { ...CONFIG, collectKey: 'ck_other' }
  tracker.initTracking(CONFIG)
  sibling.initTracking(CONFIG)
  otherWorkspace.initTracking(otherConfig)
  const trackerChanges: TrackerConsent[] = []
  const siblingChanges: TrackerConsent[] = []
  const otherChanges: TrackerConsent[] = []
  const withdrawn = Promise.withResolvers<TrackerConsent>()
  const unsubscribeTracker = tracker.onTrackerConsentChange((state) => {
    trackerChanges.push(state)
  })
  const unsubscribeSibling = sibling.onTrackerConsentChange((state) => {
    siblingChanges.push(state)
    withdrawn.resolve(state)
  })
  const unsubscribeOther = otherWorkspace.onTrackerConsentChange((state) => {
    otherChanges.push(state)
  })

  await tracker.identify({ subjectId: 'first-tab' })
  await sibling.identify({ identityToken: 'old.identity.token' })
  await otherWorkspace.identify({ subjectId: 'other-workspace' })
  const [first, second, distinct] = await sentBodies('/collect/identify')
  expect(first?.visitorId).toBe(second?.visitorId)
  expect(distinct?.visitorId).not.toBe(second?.visitorId)

  tracker.reset()
  expect(tracker.getTrackerConsent()).toBe('granted')
  expect(sibling.getTrackerConsent()).toBe('granted')

  fetchStub.mockResolvedValueOnce(new Response(null, { status: 503 }))
  sibling.track('awaiting-retry')
  await vi.advanceTimersByTimeAsync(200)
  expect(await sentActions()).toEqual([['awaiting-retry']])
  otherWorkspace.track('keep-this-event')

  tracker.setTrackerConsent('denied')
  expect(await withdrawn.promise).toBe('denied')
  tracker.setTrackerConsent('denied')
  sibling.track('after-withdrawal')
  expect(await sibling.telegramStartLink()).toBeNull()
  expect(localStorage.getItem(QUEUE_KEY)).toBeNull()
  expect(localStorage.getItem('sph_q_ck_other')).toContain('keep-this-event')
  expect(document.cookie).not.toContain('sph_vid_ck_test=')
  expect(document.cookie).toContain(`sph_vid_ck_other=${distinct?.visitorId}`)

  await vi.advanceTimersByTimeAsync(1000)
  expect(await sentActions()).toEqual([['awaiting-retry'], ['keep-this-event']])
  expect(trackerChanges).toEqual(['denied'])
  expect(siblingChanges).toEqual(['denied'])
  expect(otherChanges).toEqual([])
  expect(otherWorkspace.getTrackerConsent()).toBe('granted')

  sibling.setTrackerConsent('granted')
  sibling.track('after-regrant')
  await vi.advanceTimersByTimeAsync(200)
  answerStartLink(200, START_LINK)
  await sibling.telegramStartLink()

  const link = await sentBody('/collect/telegram-start-links')
  expect(link.visitorId).not.toBe(second?.visitorId)
  expect(link.identityToken).toBeNull()
  expect(await sentActions()).toEqual([['awaiting-retry'], ['keep-this-event'], ['after-regrant']])
  // contractcopy-ignore-next-line -- These are browser consent changes, independent of the consent recorded by the API.
  expect(siblingChanges).toEqual(['denied', 'granted'])
  expect(tracker.getTrackerConsent()).toBe('denied')
  unsubscribeTracker()
  unsubscribeSibling()
  unsubscribeOther()
})

test('tracker startup loads the Form host policy before tracking and filters calls made before a grant', async () => {
  const tracker = await loadTracker(false)
  const policy = Promise.withResolvers<Response>()
  fetchStub.mockImplementationOnce(async () => policy.promise)
  window._spq = [
    ['track', 'before-site-choice', undefined],
    ['setTrackerConsent', 'granted'],
    ['track', 'after-site-choice', undefined],
  ]
  tracker.initTracking({ ...CONFIG, formUrl: 'https://forms.example/' })
  await vi.advanceTimersByTimeAsync(200)

  expect(sentRequests.map(({ url }) => url)).toEqual([
    'https://forms.example/forms/config?key=ck_test',
  ])
  expect(sentRequests[0]?.credentials).toBe('omit')
  expect(sentRequests[0]?.referrerPolicy).toBe('no-referrer')
  expect(document.cookie).not.toContain('sph_vid_ck_test=')

  policy.resolve(Response.json({ requireTrackerConsent: true, sites: [], forms: [] }))
  await vi.waitFor(() => expect(document.cookie).toContain('sph_vid_ck_test='))
  await vi.advanceTimersByTimeAsync(200)

  expect(await sentActions()).toEqual([['after-site-choice']])
  expect(tracker.getTrackerConsent()).toBe('granted')
})

test('a refusal during lookup wins over the off default and discards buffered activity', async () => {
  const tracker = await loadTracker(false)
  const policy = Promise.withResolvers<Response>()
  fetchStub.mockImplementationOnce(async () => policy.promise)
  tracker.initTracking(CONFIG)
  tracker.track('before-refusal')
  tracker.setTrackerConsent('denied')

  const response = Response.json({ requireTrackerConsent: false, sites: [], forms: [] })
  policy.resolve(response)
  await vi.waitFor(() => expect(response.bodyUsed).toBe(true))
  await vi.advanceTimersByTimeAsync(200)

  expect(tracker.getTrackerConsent()).toBe('denied')
  expect(document.cookie).not.toContain('sph_vid_ck_test=')
  expect(sentRequests.map(({ url }) => url)).toEqual([
    'https://collect.example/forms/config?key=ck_test',
  ])
  tracker.setTrackerConsent('granted')
  tracker.track('after-grant')
  await vi.advanceTimersByTimeAsync(200)
  expect(await sentActions()).toEqual([['visit.started', 'after-grant']])
})

test('a timed-out policy fails closed and never replays startup calls', async () => {
  const tracker = await loadTracker(false)
  const policy = Promise.withResolvers<Response>()
  fetchStub.mockImplementationOnce(async () => policy.promise)
  tracker.initTracking(CONFIG)
  tracker.track('before-timeout')
  await vi.advanceTimersByTimeAsync(5000)
  expect(sentRequests[0]?.signal.aborted).toBe(true)

  policy.resolve(Response.json({ requireTrackerConsent: false, sites: [], forms: [] }))
  await vi.advanceTimersByTimeAsync(200)
  expect(tracker.getTrackerConsent()).toBe('pending')
  expect(document.cookie).not.toContain('sph_vid_ck_test=')
  expect(sentRequests.map(({ url }) => url)).toEqual([
    'https://collect.example/forms/config?key=ck_test',
  ])

  tracker.configureTrackerConsent({ requireTrackerConsent: false, sites: [] })
  tracker.track('after-recovery')
  await vi.advanceTimersByTimeAsync(200)
  expect(await sentActions()).toEqual([['after-recovery']])
})
