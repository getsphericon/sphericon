import { afterEach, beforeEach, expect, test, vi } from 'vitest'

type Tracker = typeof import('./index.ts')

const CONFIG = { collectKey: 'ck_test', baseUrl: 'https://collect.example/' }

// The tracker keeps its runtime in module state, so every test loads a fresh copy.
// Browser mode has no working vi.resetModules, so a unique query string forces a re-evaluation.
let loads = 0
async function loadTracker(): Promise<Tracker> {
  loads += 1
  const tracker: Tracker = await import(/* @vite-ignore */ `./index.ts?load=${loads}`)
  return tracker
}

function clearVisitorCookie() {
  document.cookie = 'om_vid=; Path=/; Max-Age=0'
}

type FetchStub = ReturnType<typeof vi.fn<typeof fetch>>

interface SentBody {
  visitorId: string
  email?: string | null
  phone?: string | null
  subjectId?: string | null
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
  vi.useFakeTimers()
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
  delete window._omq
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
  document.cookie = 'om_vid=existing-visitor; Path=/'
  const first = await loadTracker()
  first.initTracking(CONFIG)
  first.track('a')
  await vi.advanceTimersByTimeAsync(200)
  const { events: firstEvents } = await sentBody('/collect/events')
  expect(firstEvents[0]?.visitorId).toBe('existing-visitor')

  clearVisitorCookie()
  const second = await loadTracker()
  second.initTracking(CONFIG)
  expect(document.cookie).toMatch(/om_vid=[^;]+/)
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
  document.cookie = 'om_vid=existing-visitor; Path=/'
  answerStartLink(200, START_LINK)
  const { initTracking, telegramStartLink } = await loadTracker()
  initTracking(CONFIG)

  await expect(telegramStartLink()).resolves.toBe(START_LINK.url)

  const [request] = sentRequests.filter((r) => r.url.endsWith('/collect/telegram-start-links'))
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

test("identify sends the browser's time zone and language", async () => {
  const { initTracking, identify } = await loadTracker()
  initTracking(CONFIG)

  await identify({ email: 'a@example.com' })

  const body = await sentBody('/collect/identify')
  expect(body.context).toEqual({
    timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    locale: navigator.language,
  })
})

test('identify swallows network failures', async () => {
  fetchStub.mockRejectedValue(new TypeError('Failed to fetch'))
  const { initTracking, identify } = await loadTracker()
  initTracking(CONFIG)

  await expect(identify({ email: 'a@example.com' })).resolves.toBeUndefined()
})

const QUEUE_KEY = 'om_q'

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

beforeEach(() => {
  localStorage.clear()
})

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

test('calls made before init are queued on window._omq and replayed by init', async () => {
  const { initTracking, track, identify } = await loadTracker()

  track('early', { a: 1 })
  await identify({ subjectId: 's1' })
  const commands = window._omq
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
  window._omq = [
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

test('commands pushed to window._omq after init are processed immediately', async () => {
  const { initTracking } = await loadTracker()
  initTracking(CONFIG)

  window._omq?.push(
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
  expect(document.cookie).toContain(`om_vid=${visitorId}`)
})

test('an empty visitor cookie is replaced by a new id', async () => {
  document.cookie = 'om_vid=; Path=/'
  const { initTracking, track } = await loadTracker()
  initTracking(CONFIG)
  track('a')
  await vi.advanceTimersByTimeAsync(200)

  const { events } = await sentBody('/collect/events')
  expect(events[0]?.visitorId).toMatch(/.+/)
})

test('an untyped snippet queue may omit the config base url and the identify payload', async () => {
  // The inline snippet is plain JS, so its queue is not checked against the command types.
  window._omq = JSON.parse('[["init", {"collectKey": "ck_snippet"}], ["identify"]]')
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
  document.cookie = 'om_vid=signed-in-visitor; Path=/'
  const { initTracking, identify, reset, telegramStartLink } = await loadTracker()
  initTracking(CONFIG)
  await identify({ identityToken: 'signed.by.server' })

  reset()
  answerStartLink(200, START_LINK)
  await telegramStartLink()

  const body = await sentBody('/collect/telegram-start-links')
  expect(body).toMatchObject({ identityToken: null })
  expect(body.visitorId).not.toBe('signed-in-visitor')
  expect(document.cookie).toContain(`om_vid=${body.visitorId}`)
})

test('reset through the queue before the tracker starts applies once it does', async () => {
  document.cookie = 'om_vid=earlier-visitor; Path=/'
  window._omq = [['reset']]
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
    document.cookie = 'om_vid=clicking-visitor; Path=/'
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
