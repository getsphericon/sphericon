import { range, throttle } from 'es-toolkit'
import Cookies from 'js-cookie'
import { v4 as uuid } from 'uuid'
import { assign, assertEvent, createActor, fromPromise, setup } from 'xstate'

import { CollectEventsMaxItems } from './bounds.gen.ts'
import { createClient } from './generated/collect/client/index.ts'
import type { Client } from './generated/collect/client/index.ts'
import {
  collectEventsCreate,
  collectIdentifyCreate,
  collectLinkIdentitiesCreate,
  collectTelegramStartLinksCreate,
} from './generated/collect/sdk.gen.ts'
import type {
  CollectEventInput,
  CollectIdentifyInput,
  EmailAddress,
  JsonObject,
} from './generated/collect/types.gen.ts'

const VISITOR_COOKIE_NAME = 'om_vid'
const FLUSH_DELAY_MS = 200
const QUEUE_KEY = 'om_q'
// The offline queue is sent whole in one request, so it holds at most what one request may carry.
const QUEUE_LIMIT = CollectEventsMaxItems
const RETRY_BASE_MS = 1000
const RETRY_MAX_MS = 60_000

// SSR guard: the package is imported on the server (Next/Remix/TanStack Start).
// `typeof window` never throws when undefined, so this is safe at module load,
// and every exported entry point below short-circuits to a no-op on the server.
const isBrowser = typeof window !== 'undefined'

/** Where the tracker sends: the Workspace's collect key and the host that serves its tracking. */
export interface TrackerConfig {
  /** The Workspace's collect key, from **Settings → Tracking**. It is public: it sits in the page. */
  collectKey: string
  /**
   * The origin the tracker sends to, without `/collect`: the Workspace's Tracking domain while it
   * serves, the instance's origin otherwise, e.g. `https://sphericon.example.com`.
   */
  baseUrl: string
}

// Public payload shapes are derived from the generated collect contract;
// visitorId and the browser's context are supplied internally, so consumers never pass them.

/** Who the visitor is: the alias keys, the traits and an optional Identity token. */
// An interface rather than an alias of the Omit, so the reference lists its fields and their
// descriptions, which come from the collect contract.
export interface IdentifyInput extends Omit<CollectIdentifyInput, 'visitorId' | 'context'> {}
/** The properties of a tracked event: any JSON object, kept as sent. */
export type EventProperties = JsonObject | null
export type { EmailAddress, JsonObject }

type QueueCommand =
  | ['init', Partial<TrackerConfig>]
  | ['identify', IdentifyInput?]
  | ['track', string, EventProperties | undefined]
  | ['reset']

type QueueApi = QueueCommand[] & {
  push: (...items: QueueCommand[]) => number
}

interface Runtime {
  client: Client
  visitorId: string
}

declare global {
  interface Window {
    _omq?: QueueCommand[]
  }
}

function normalizeConfig(config: Partial<TrackerConfig> | null | undefined): TrackerConfig | null {
  const collectKey = config?.collectKey?.trim()

  if (!collectKey) {
    return null
  }

  const baseUrl = (config?.baseUrl?.trim() || '').replace(/\/$/, '')

  return { collectKey, baseUrl }
}

function findConfigInQueue(commands: QueueCommand[]): TrackerConfig | null {
  for (const command of commands) {
    if (command[0] === 'init') {
      const normalized = normalizeConfig(command[1])

      if (normalized) {
        return normalized
      }
    }
  }

  return null
}

// The collect client of one tracker. A batch the instance cannot take now (a network failure, a
// timeout, a 429 or a 5xx) is resent by ky until it is taken: after the wait a Retry-After names,
// or a doubling backoff. Any other refusal is final.
function collectClient(config: TrackerConfig): Client {
  return createClient({
    baseUrl: `${config.baseUrl}/collect`,
    auth: config.collectKey,
    keepalive: true,
    retry: {
      limit: Number.MAX_SAFE_INTEGER,
      methods: ['post'],
      statusCodes: [429, ...range(500, 600)],
      retryOnTimeout: true,
      delay: (attempt) => RETRY_BASE_MS * 2 ** (attempt - 1),
      backoffLimit: RETRY_MAX_MS,
    },
    kyOptions: { throwHttpErrors: true },
  })
}

// newVisitorId starts a visitor of its own on this browser: a fresh id in the cookie.
function newVisitorId(): string {
  const created = uuid()
  Cookies.set(VISITOR_COOKIE_NAME, created, { path: '/', expires: 365, sameSite: 'Lax' })

  return created
}

function getOrCreateVisitorId(): string {
  const existing = Cookies.get(VISITOR_COOKIE_NAME)

  if (existing) {
    return existing
  }

  return newVisitorId()
}

// Unsent events live in localStorage so a restart of the instance, or a page load, never loses them.
function readQueue(): CollectEventInput[] {
  try {
    const stored: CollectEventInput[] | null = JSON.parse(localStorage.getItem(QUEUE_KEY) ?? '[]')

    return Array.isArray(stored) ? stored.slice(-QUEUE_LIMIT) : []
  } catch {
    return []
  }
}

function saveQueue(events: CollectEventInput[]): void {
  try {
    localStorage.setItem(QUEUE_KEY, JSON.stringify(events))
  } catch {
    // storage is full or blocked: the in-memory queue still retries
  }
}

// The existing throttle schedules flush requests independently of an active submission.
const flushSoon = throttle(requestFlush, FLUSH_DELAY_MS, {
  edges: ['trailing'],
})

// A fulfilled client call can mean acceptance, a final refusal, or no HTTP response. Only
// the first two settle the batch; an unconfirmed result leaves the recoverable queue intact.
type SubmissionOutcome = 'accepted' | 'refused' | 'unconfirmed'

interface DeliveryContext {
  runtime: Runtime | null
  pendingEvents: CollectEventInput[]
  batch: CollectEventInput[]
}

type DeliveryEvent =
  | { type: 'initialize'; runtime: Runtime; events: CollectEventInput[] }
  | { type: 'track'; event: CollectEventInput }
  | { type: 'reset'; visitorId: string }
  | { type: 'flush' }

interface Submission {
  client: Client
  events: CollectEventInput[]
}

const deliveryTypes: { context?: DeliveryContext; events?: DeliveryEvent } = {}

const deliveryMachine = setup({
  types: deliveryTypes,
  actors: {
    submitBatch: fromPromise<SubmissionOutcome, Submission>(async ({ input }) => {
      // Ky owns all retry attempts for this one captured submission.
      const { response } = await collectEventsCreate({
        client: input.client,
        body: { events: input.events },
      })
      if (!response) {
        return 'unconfirmed'
      }
      return response.ok ? 'accepted' : 'refused'
    }),
  },
  guards: {
    hasPendingEvents: ({ context }) => context.pendingEvents.length > 0,
  },
  actions: {
    initialize: assign(({ event }) => {
      assertEvent(event, 'initialize')
      return { runtime: event.runtime, pendingEvents: event.events }
    }),
    resetVisitor: assign(({ context, event }) => {
      assertEvent(event, 'reset')
      return { runtime: context.runtime && { ...context.runtime, visitorId: event.visitorId } }
    }),
    appendEvent: assign(({ context, event }) => {
      assertEvent(event, 'track')
      return { pendingEvents: [...context.pendingEvents, event.event].slice(-QUEUE_LIMIT) }
    }),
    captureBatch: assign(({ context }) => ({ batch: [...context.pendingEvents] })),
    settleBatch: assign(({ context }) => ({
      pendingEvents: context.pendingEvents.filter((event) => !context.batch.includes(event)),
      batch: [],
    })),
    releaseBatch: assign({ batch: () => [] }),
    persistQueue: ({ context }) => saveQueue(context.pendingEvents),
    scheduleFlush: () => flushSoon(),
  },
}).createMachine({
  id: 'analyticsDelivery',
  initial: 'uninitialized',
  context: { runtime: null, pendingEvents: [], batch: [] },
  states: {
    uninitialized: {
      on: { initialize: { target: 'running', actions: 'initialize' } },
    },
    running: {
      initial: 'idle',
      on: {
        // Targetless: appending never exits sending or restarts its invoked submission.
        track: { actions: ['appendEvent', 'persistQueue', 'scheduleFlush'] },
        // Targetless as well: events queued before it keep the visitor they were made for.
        reset: { actions: 'resetVisitor' },
      },
      states: {
        idle: {
          on: { flush: { guard: 'hasPendingEvents', target: 'sending', actions: 'captureBatch' } },
        },
        sending: {
          on: { flush: {} },
          invoke: {
            src: 'submitBatch',
            input: ({ context }) => {
              if (!context.runtime) {
                throw new Error('analytics delivery has no initialized runtime')
              }
              return { client: context.runtime.client, events: context.batch }
            },
            onDone: [
              {
                // Final refusals intentionally discard this batch, unlike an unconfirmed result.
                guard: ({ event }) => event.output === 'accepted' || event.output === 'refused',
                target: 'idle',
                actions: ['settleBatch', 'persistQueue', 'scheduleFlush'],
              },
              { target: 'idle', actions: 'releaseBatch' },
            ],
            onError: { target: 'idle', actions: 'releaseBatch' },
          },
        },
      },
    },
  },
})

const delivery = createActor(deliveryMachine).start()

function requestFlush(): void {
  delivery.send({ type: 'flush' })
}

function flushEventsOnPageHide(): void {
  flushSoon.cancel()
  requestFlush()
}

function processQueueCommand(command: QueueCommand): void {
  if (command[0] === 'init') {
    // Config is resolved during initTracking; ignore late init commands.
    return
  }

  if (command[0] === 'identify') {
    void identify(command[1] ?? {})
    return
  }

  if (command[0] === 'reset') {
    reset()
    return
  }

  track(command[1], command[2] ?? null)
}

function createQueueApi(initial: QueueCommand[]): QueueApi {
  const push = (...items: QueueCommand[]) => {
    for (const item of items) {
      processQueueCommand(item)
    }

    return initial.length
  }

  return Object.assign(initial, { push })
}

/**
 * Starts the tracker in this page: gives the browser a visitor id, sends the events queued on
 * `window._omq` and those an earlier page could not send. A later call does nothing, and so does a
 * call on the server.
 *
 * @param config Where to send. Without it the tracker takes the `init` command queued on
 * `window._omq`, and without that it does not start.
 */
export function initTracking(config?: TrackerConfig): void {
  const current = delivery.getSnapshot().context.runtime
  if (!isBrowser || current) {
    return
  }

  const initialQueue = Array.isArray(window._omq) ? [...window._omq] : []

  window._omq = createQueueApi([])

  const resolved = normalizeConfig(config) ?? findConfigInQueue(initialQueue)

  if (!resolved) {
    return
  }

  const client = collectClient(resolved)
  const visitorId = getOrCreateVisitorId()
  const events = readQueue()
  delivery.send({ type: 'initialize', runtime: { client, visitorId }, events })

  for (const command of initialQueue) {
    processQueueCommand(command)
  }

  window.addEventListener('pagehide', flushEventsOnPageHide)
  flushSoon()
  presentLinkIdentityOnInteraction()
}

// The query parameter a tracked link's click adds a Link identity token in (ADR 0160): the server's
// messagetoken.LinkIdentityParam.
const LINK_IDENTITY_PARAM = 'sph_lit'
// The interactions only a person makes: a scanner that loads the page and runs this script makes
// none, so it binds no one.
const INTERACTIONS = ['pointerdown', 'keydown', 'touchstart'] as const

// The Link identity token of this page, kept in memory only and for this page only, until it is
// presented or reset forgets it.
let linkIdentityToken: string | null = null

// takeLinkIdentityToken removes the token from the address, so a copied URL does not carry it on,
// and returns it. The rest of the address stays as it was written.
function takeLinkIdentityToken(): string | null {
  const prefix = `${LINK_IDENTITY_PARAM}=`
  const params = window.location.search.replace(/^\?/, '').split('&')
  const found = params.find((param) => param.startsWith(prefix))
  if (found === undefined) {
    return null
  }
  const rest = params.filter((param) => param !== found).join('&')
  const { pathname, hash } = window.location
  history.replaceState(history.state, '', `${pathname}${rest ? `?${rest}` : ''}${hash}`)

  try {
    return decodeURIComponent(found.slice(prefix.length)) || null
  } catch {
    // A token no link of ours could carry (a broken escape): there is nothing to present.
    return null
  }
}

// presentLinkIdentityOnInteraction takes the page's token and sends it with the visitor on the
// person's first pointer press, key press or touch, once: the request outlives a click that leaves
// the page (keepalive).
function presentLinkIdentityOnInteraction(): void {
  linkIdentityToken = takeLinkIdentityToken()
  if (!linkIdentityToken) {
    return
  }
  const present = () => {
    for (const interaction of INTERACTIONS) {
      window.removeEventListener(interaction, present, true)
    }
    const runtime = delivery.getSnapshot().context.runtime
    const token = linkIdentityToken
    linkIdentityToken = null
    if (!runtime || !token) {
      return
    }
    void collectLinkIdentitiesCreate({
      client: runtime.client,
      retry: 0,
      body: { visitorId: runtime.visitorId, token },
    }).catch(() => undefined)
  }
  for (const interaction of INTERACTIONS) {
    window.addEventListener(interaction, present, { capture: true, passive: true })
  }
}

// The Identity token of the page's latest identify (ADR 0171), kept in memory only: the start link
// asks for it so a chat started after a proven sign-in is the person's. A page that signs no one in
// has none.
let identityToken: string | null = null

/**
 * Tells Sphericon who the visitor is: binds the visitor to the contact its keys name and writes its
 * traits. Without an Identity token it is a claim, which fills only what the contact lacks; with
 * one your server signed it is proven. Called before {@link initTracking}, it waits in the queue.
 *
 * A failed identify is dropped, not retried: the returned promise always resolves.
 */
export async function identify(payload: IdentifyInput): Promise<void> {
  identityToken = payload.identityToken ?? identityToken
  const runtime = delivery.getSnapshot().context.runtime
  if (!runtime) {
    if (isBrowser) {
      window._omq ??= []
      Array.prototype.push.call(window._omq, ['identify', payload])
    }

    return
  }

  // An identify is sent once: a failure is dropped, not retried.
  await collectIdentifyCreate({
    client: runtime.client,
    retry: 0,
    body: {
      visitorId: runtime.visitorId,
      email: payload.email ?? null,
      phone: payload.phone ?? null,
      subjectId: payload.subjectId ?? null,
      identityToken: payload.identityToken ?? null,
      traits: payload.traits ?? null,
      context: browserContext(),
    },
  }).catch(() => undefined)
}

/**
 * Call it when the person signs out. The browser forgets the Identity token of the page's latest
 * identify, so a chat started next is not theirs, and the Link identity token of the page not yet
 * presented, and starts a visitor of its own, so what the next person does here is not stitched
 * onto them. Events queued before it keep the visitor they were made for.
 */
export function reset(): void {
  identityToken = null
  linkIdentityToken = null
  if (!isBrowser) {
    return
  }
  const runtime = delivery.getSnapshot().context.runtime
  if (!runtime) {
    window._omq ??= []
    Array.prototype.push.call(window._omq, ['reset'])
    return
  }
  delivery.send({ type: 'reset', visitorId: newVisitorId() })
}

/**
 * A Telegram start link for the current visitor, for a "Get updates in Telegram" button the site
 * draws. Whoever presses Start in the bot with it binds their chat to this browser; after a proven
 * {@link identify} on this page, to the person its Identity token proves.
 *
 * @returns The link, or `null` when there is nothing to link to: the tracker is not started, the
 * Workspace has no enabled default Telegram bot, or the call failed.
 */
export async function telegramStartLink(): Promise<string | null> {
  const runtime = delivery.getSnapshot().context.runtime
  if (!runtime) {
    return null
  }

  try {
    const { data } = await collectTelegramStartLinksCreate({
      client: runtime.client,
      retry: 0,
      body: { visitorId: runtime.visitorId, identityToken },
    })

    return data?.url ?? null
  } catch {
    return null
  }
}

// The browser's time zone and language: guesses the server uses only for a Contact that has none.
function browserContext(): NonNullable<CollectIdentifyInput['context']> {
  return {
    timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone || null,
    locale: navigator.language || null,
  }
}

/**
 * Records something the visitor did. The event is queued and sent in a batch shortly after, and
 * when the page is hidden; an event the instance could not take is kept and sent again later.
 * Called before {@link initTracking}, it waits in the queue.
 *
 * @param action The event's name, e.g. `viewed_pricing`. Names starting with `email.`,
 * `marketing.` or `contact.` belong to Sphericon and are refused.
 * @param properties Any JSON object, kept as sent.
 */
export function track(action: string, properties?: EventProperties): void {
  const runtime = delivery.getSnapshot().context.runtime
  if (!runtime) {
    if (isBrowser) {
      window._omq ??= []
      Array.prototype.push.call(window._omq, ['track', action, properties])
    }

    return
  }

  delivery.send({
    type: 'track',
    event: {
      visitorId: runtime.visitorId,
      action,
      properties: properties ?? null,
      occurredAt: new Date().toISOString(),
      clientEventId: uuid(),
    },
  })
}

/**
 * Records a `page.view`. Call it when the page loads and on every navigation of a single-page app.
 */
export function trackPageView(input: {
  path: string
  url: string
  title: string
  referrer: string
  locale: string
}): void {
  track('page.view', input)
}
