import Cookies from 'js-cookie'
import { v4 as uuid } from 'uuid'
import { assign, createActor, createMachine, fromPromise } from 'xstate'

import { CollectEventsMaxItems } from './bounds.gen.ts'
import { clearGrantedFormHistory } from './formHistory.ts'
import { replaceLinkIdentityURL } from './formNavigation.ts'
import { forcedLiveFormID, takeFormPreview } from './formPreviewLink.ts'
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
import { loadFormPreview } from './loadFormDisplay.ts'
import { formOrigin, observeWorkspaceConfig } from './workspaceConfig.ts'

const FLUSH_DELAY_MS = 200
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
  /** The Form host origin. Defaults to baseUrl when the instance uses one origin. */
  formUrl?: string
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

/** Permission for this browser to use the tracker. */
// contractcopy-ignore-next-line -- The site's browser consent is independent of the consent recorded by the API.
export type TrackerConsent = 'granted' | 'pending' | 'denied'

type DeferredCommand =
  | ['identify', IdentifyInput?]
  | ['track', string, EventProperties | undefined]
  | ['reset']

type QueueCommand =
  | DeferredCommand
  | ['setTrackerConsent', TrackerConsent]
  | ['init', Partial<TrackerConfig>]
interface WorkspaceConsentPolicy {
  requireTrackerConsent: boolean
}

interface Runtime {
  client: Client
  visitorId: string
  requests: AbortController
  queueKey: string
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

  return { collectKey, baseUrl, formUrl: config?.formUrl?.trim() ?? '' }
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
      statusCodes: [429, ...Array.from({ length: 100 }, (_, index) => 500 + index)],
      retryOnTimeout: true,
      delay: (attempt) => RETRY_BASE_MS * 2 ** (attempt - 1),
      backoffLimit: RETRY_MAX_MS,
    },
    kyOptions: { throwHttpErrors: true },
  })
}

function visitorCookieName(collectKey: string): string {
  return `om_vid_${collectKey}`
}

function eventQueueKey(collectKey: string): string {
  return `om_q_${collectKey}`
}

// newVisitorId starts a visitor of its own on this browser: a fresh id in the cookie.
function newVisitorId(collectKey: string): string {
  const created = uuid()
  Cookies.set(visitorCookieName(collectKey), created, { path: '/', expires: 365, sameSite: 'Lax' })

  return created
}

function getOrCreateVisitorId(collectKey: string): string {
  const existing = Cookies.get(visitorCookieName(collectKey))

  if (existing) {
    return existing
  }

  return newVisitorId(collectKey)
}

// Unsent events live in localStorage so a restart of the instance, or a page load, never loses them.
function readQueue(queueKey: string): CollectEventInput[] {
  try {
    const stored: CollectEventInput[] | null = JSON.parse(localStorage.getItem(queueKey) ?? '[]')

    return Array.isArray(stored) ? stored.slice(-QUEUE_LIMIT) : []
  } catch {
    return []
  }
}

function saveQueue(queueKey: string, events: CollectEventInput[]): void {
  try {
    localStorage.setItem(queueKey, JSON.stringify(events))
  } catch {
    // storage is full or blocked: the in-memory queue still retries
  }
}

// The tracker only needs one trailing flush per interval. A browser timer avoids shipping a
// general-purpose throttle with the standalone snippet.
let flushTimer: number | undefined
let flushPending = false

function flushSoon(): void {
  flushPending = true
  flushTimer ??= window.setTimeout(onFlushWindowEnd, FLUSH_DELAY_MS)
}

function onFlushWindowEnd(): void {
  flushTimer = undefined
  if (flushPending) {
    flushSoon()
    flushPending = false
    requestFlush()
  }
}

function cancelScheduledFlush(): void {
  window.clearTimeout(flushTimer)
  flushTimer = undefined
  flushPending = false
}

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

// Use the machine's built-in provider so the standalone tracker ships only the
// XState features used by delivery.
const deliveryMachine = createMachine({
  types: deliveryTypes,
  id: 'analyticsDelivery',
  initial: 'uninitialized',
  context: { runtime: null, pendingEvents: [], batch: [] },
  states: {
    uninitialized: {
      on: {
        initialize: {
          target: 'running',
          actions: assign(({ event }) => ({ runtime: event.runtime, pendingEvents: event.events })),
        },
      },
    },
    running: {
      initial: 'idle',
      on: {
        // Targetless: appending never exits sending or restarts its invoked submission.
        track: {
          actions: [
            assign(({ context, event }) => ({
              pendingEvents: [...context.pendingEvents, event.event].slice(-QUEUE_LIMIT),
            })),
            'persistQueue',
            'scheduleFlush',
          ],
        },
        // Targetless as well: events queued before it keep the visitor they were made for.
        reset: {
          actions: assign(({ context, event }) => ({
            runtime: context.runtime && { ...context.runtime, visitorId: event.visitorId },
          })),
        },
      },
      states: {
        idle: {
          on: {
            flush: {
              guard: ({ context }) => context.pendingEvents.length > 0,
              target: 'sending',
              actions: assign(({ context }) => ({ batch: [...context.pendingEvents] })),
            },
          },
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
                guard: ({ event }) => event.output,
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
}).provide({
  actors: {
    submitBatch: fromPromise<boolean, Submission>(async ({ input, signal }) => {
      // Ky owns all retry attempts for this one captured submission.
      const { response } = await collectEventsCreate({
        client: input.client,
        signal,
        body: { events: input.events },
      })
      // Acceptance and a final HTTP refusal both settle the batch.
      return response !== undefined
    }),
  },
  actions: {
    settleBatch: assign(({ context }) => ({
      pendingEvents: context.pendingEvents.filter((event) => !context.batch.includes(event)),
      batch: [],
    })),
    releaseBatch: assign({ batch: () => [] }),
    persistQueue: ({ context }) => {
      if (context.runtime) {
        saveQueue(context.runtime.queueKey, context.pendingEvents)
      }
    },
    scheduleFlush: flushSoon,
  },
})

let delivery = createActor(deliveryMachine).start()
let trackerConfig: TrackerConfig | null = null
let siteChoice: TrackerConsent | undefined
let previewPage = false
let workspacePolicy: WorkspaceConsentPolicy | null | undefined = undefined
let policyExpiresAt = Infinity
let configObserver: ReturnType<typeof observeWorkspaceConfig> | undefined
let suspendedEvents: CollectEventInput[] | undefined
let initializing = false
let resetOnResume = false
let discardStoredEvents = false
let withdrawalChannel: BroadcastChannel | undefined
const deferredCommands: { command: DeferredCommand; explicitlyGranted: boolean }[] = []
let notifiedConsent: TrackerConsent = 'pending'
const consentListeners = new Set<(state: TrackerConsent) => void>()
let stopLinkInteraction: (() => void) | undefined
// The page keeps its Link identity token until presentation or reset. The Identity token from its
// latest Identify is also memory-only (ADR 0171).
let linkIdentityToken: string | null = null
let identityToken: string | null = null

/** Returns the current permission to track. */
export function getTrackerConsent(): TrackerConsent {
  if (siteChoice === 'denied') {
    return 'denied'
  }
  if (!workspacePolicy) {
    return 'pending'
  }
  return siteChoice ?? (workspacePolicy.requireTrackerConsent ? 'pending' : 'granted')
}

/** Observes effective consent changes. Returns a function that removes the listener. */
export function onTrackerConsentChange(callback: (state: TrackerConsent) => void): () => void {
  if (isBrowser) {
    consentListeners.add(callback)
  }
  return () => {
    consentListeners.delete(callback)
  }
}

function pauseDelivery(): void {
  const { runtime, pendingEvents } = delivery.getSnapshot().context
  if (!runtime) {
    return
  }
  suspendedEvents = pendingEvents
  cancelScheduledFlush()
  stopLinkInteraction?.()
  delivery.stop()
  runtime.requests.abort()
  delivery = createActor(deliveryMachine).start()
}

function applySiteChoice(state: TrackerConsent): void {
  siteChoice = state
  if (state !== 'granted') {
    deferredCommands.length = 0
    pauseDelivery()
  }
  if (state === 'denied') {
    suspendedEvents = undefined
    identityToken = null
    linkIdentityToken = null
    resetOnResume = true
    removeLinkIdentityParam()
    if (trackerConfig) {
      Cookies.remove(visitorCookieName(trackerConfig.collectKey), { path: '/' })
      discardStoredEvents = !removeStoredEvents(eventQueueKey(trackerConfig.collectKey))
      clearGrantedFormHistory(trackerConfig.collectKey)
    }
  }
  if (!initializing) {
    resumeDelivery()
    notifyConsent()
  }
}

/**
 * @internal
 * Supplies the live Workspace policy. Undefined is the initial load, and null is an unavailable or
 * expired configuration. Only the initial load can defer tracking calls.
 */
export function configureTrackerConsent(
  policy: WorkspaceConsentPolicy | null | undefined,
  expiresAt = Infinity,
): void {
  workspacePolicy = policy
  policyExpiresAt = expiresAt
  if (getTrackerConsent() !== 'granted') {
    pauseDelivery()
  }
  if (policy === null) {
    deferredCommands.length = 0
  }
  replayDeferredCommands()
  resumeDelivery()
  notifyConsent()
}

// Storage can be blocked during withdrawal. Before resuming, discard the old queue without reading
// it if the previous removal could not complete.
function removeStoredEvents(queueKey: string): boolean {
  try {
    localStorage.removeItem(queueKey)
    return true
  } catch {
    return false
  }
}

function notifyConsent(): void {
  const effective = getTrackerConsent()
  if (effective === notifiedConsent) {
    return
  }
  notifiedConsent = effective
  configObserver?.consentChanged(effective)
  for (const callback of consentListeners) {
    try {
      callback(effective)
    } catch (error) {
      window.reportError(error)
    }
  }
}

function hasLiveGrant(): boolean {
  return getTrackerConsent() === 'granted' && Date.now() < policyExpiresAt
}

function resumeDelivery(): Runtime | null {
  if (!trackerConfig || !hasLiveGrant()) {
    return null
  }
  const current = delivery.getSnapshot().context.runtime
  if (current) {
    return current
  }
  const { collectKey } = trackerConfig
  const queueKey = eventQueueKey(collectKey)
  const runtime = {
    client: collectClient(trackerConfig),
    visitorId: resetOnResume ? newVisitorId(collectKey) : getOrCreateVisitorId(collectKey),
    queueKey,
    requests: new AbortController(),
  }
  if (resetOnResume) {
    resetOnResume = false
    removeLinkIdentityParam()
  }
  const events = discardStoredEvents ? [] : (suspendedEvents ?? readQueue(queueKey))
  suspendedEvents = undefined
  if (discardStoredEvents) {
    discardStoredEvents = !removeStoredEvents(queueKey)
  }
  delivery.send({ type: 'initialize', runtime, events })
  flushSoon()
  presentLinkIdentityOnInteraction()
  return runtime
}

/** Reports the site's Tracker consent choice for this page. */
export function setTrackerConsent(state: TrackerConsent): void {
  // contractcopy-ignore-next-line -- Validate the site's browser consent, independent of the consent recorded by the API.
  if (!isBrowser || previewPage || !['granted', 'pending', 'denied'].includes(state)) {
    return
  }
  if (!trackerConfig) {
    enqueue(['setTrackerConsent', state])
  }
  const wasDenied = siteChoice === 'denied'
  applySiteChoice(state)
  if (state === 'denied' && !wasDenied) {
    // BroadcastChannel messages already stay on the sender's origin.
    // oxlint-disable-next-line unicorn/require-post-message-target-origin
    withdrawalChannel?.postMessage('denied')
  }
}

/** Resolves to `unavailable` while the tracker has no web push service. */
export async function subscribeToPush(): Promise<'unavailable'> {
  return Promise.resolve('unavailable')
}

function requestFlush(): void {
  if (Date.now() < policyExpiresAt) {
    delivery.send({ type: 'flush' })
  }
}

function flushEventsOnPageHide(): void {
  cancelScheduledFlush()
  requestFlush()
}

function enqueue(command: QueueCommand): void {
  window._omq ??= []
  Array.prototype.push.call(window._omq, command)
}

function deferCommand(command: DeferredCommand): boolean {
  if (!initializing && workspacePolicy !== undefined) {
    return false
  }
  if (
    workspacePolicy !== null &&
    (siteChoice === 'granted' ||
      (siteChoice === undefined && workspacePolicy?.requireTrackerConsent !== true))
  ) {
    deferredCommands.push({ command, explicitlyGranted: siteChoice === 'granted' })
  }
  return true
}

function runtimeForCommand(command: DeferredCommand): Runtime | null {
  if (!isBrowser || previewPage || forcedLiveFormID()) {
    return null
  }
  if (!trackerConfig) {
    if (siteChoice !== 'pending' && siteChoice !== 'denied') {
      enqueue(command)
    }
    return null
  }
  if (deferCommand(command)) {
    return null
  }
  return resumeDelivery()
}

function replayDeferredCommands(): void {
  if (!workspacePolicy) {
    return
  }
  const commands = deferredCommands.splice(0)
  if (getTrackerConsent() !== 'granted') {
    return
  }
  for (const { command, explicitlyGranted } of commands) {
    if (explicitlyGranted || !workspacePolicy.requireTrackerConsent) {
      processQueueCommand(command)
    }
  }
}

function processQueueCommand(command: QueueCommand): void {
  if (command[0] === 'setTrackerConsent') {
    setTrackerConsent(command[1])
    return
  }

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

/**
 * Starts the tracker for this page. With Tracker consent it gives the browser a Visitor id and
 * sends eligible Events from `window._omq` and the durable queue. Start it once in the browser.
 *
 * @param config Where to send. Without it the tracker takes the `init` command queued on
 * `window._omq`, and without that it does not start.
 */
export function initTracking(config?: TrackerConfig, scriptOrigin?: string): void {
  if (!isBrowser || trackerConfig || previewPage) {
    return
  }

  const initialQueue = Array.isArray(window._omq) ? [...window._omq] : []

  const resolved = normalizeConfig(config) ?? findConfigInQueue(initialQueue)

  if (!resolved) {
    return
  }

  const preview = takeFormPreview()
  if (preview) {
    previewPage = true
    window._omq = []
    window._omq.push = () => 0
    void loadFormPreview(formOrigin(resolved, scriptOrigin), resolved.collectKey, preview)
    return
  }

  trackerConfig = resolved
  window._omq = []
  window._omq.push = (...commands) => {
    for (const command of commands) {
      processQueueCommand(command)
    }
    return 0
  }
  // Direct pre-init setters were also placed in the queue. Evaluate their order with other calls.
  siteChoice = undefined
  initializing = true
  if (typeof BroadcastChannel !== 'undefined') {
    withdrawalChannel = new BroadcastChannel(`sphericon-tracker-consent:${resolved.collectKey}`)
    withdrawalChannel.addEventListener('message', (message: MessageEvent<unknown>) => {
      if (message.data === 'denied') {
        applySiteChoice('denied')
      }
    })
  }
  for (const command of initialQueue) {
    processQueueCommand(command)
  }
  initializing = false

  window.addEventListener('pagehide', flushEventsOnPageHide)
  if (workspacePolicy === undefined) {
    configObserver = observeWorkspaceConfig(resolved, scriptOrigin, {
      apply: configureTrackerConsent,
      suspend: pauseDelivery,
      granted: hasLiveGrant,
      tracker: resumeDelivery,
    })
  }
  replayDeferredCommands()
  resumeDelivery()
  notifyConsent()
}

// The parameter matches the server's messagetoken.LinkIdentityParam (ADR 0160).
const LINK_IDENTITY_PARAM = 'sph_lit'

// The interactions only a person makes: a scanner that loads the page and runs this script makes
// none, so it binds no one.
const INTERACTIONS = ['pointerdown', 'keydown', 'touchstart'] as const

// Remove the token from the address without changing the encoding, order or spelling of the other
// parameters. A withdrawal discards this value without decoding or keeping it.
function removeLinkIdentityParam(): string | null {
  const prefix = `${LINK_IDENTITY_PARAM}=`
  const params = window.location.search.replace(/^\?/, '').split('&')
  const found = params.find((param) => param.startsWith(prefix))
  if (found === undefined) {
    return null
  }
  const rest = params.filter((param) => param !== found).join('&')
  const { pathname, hash } = window.location
  replaceLinkIdentityURL(`${pathname}${rest ? `?${rest}` : ''}${hash}`)

  return found.slice(prefix.length)
}

function takeLinkIdentityToken(): string | null {
  const encoded = removeLinkIdentityParam()
  if (!encoded) {
    return null
  }
  try {
    return decodeURIComponent(encoded) || null
  } catch {
    // A token no link of ours could carry (a broken escape): there is nothing to present.
    return null
  }
}

// presentLinkIdentityOnInteraction takes the page's token and sends it with the visitor on the
// person's first pointer press, key press or touch, once: the request outlives a click that leaves
// the page (keepalive).
function presentLinkIdentityOnInteraction(): void {
  linkIdentityToken ??= takeLinkIdentityToken()
  if (!linkIdentityToken) {
    return
  }
  const present = () => {
    if (Date.now() >= policyExpiresAt) {
      return
    }
    stopLinkInteraction?.()
    const runtime = delivery.getSnapshot().context.runtime
    const token = linkIdentityToken
    linkIdentityToken = null
    if (!runtime || !token) {
      return
    }
    void collectLinkIdentitiesCreate({
      client: runtime.client,
      signal: runtime.requests.signal,
      retry: 0,
      body: { visitorId: runtime.visitorId, token },
    })
      .then((answer) => {
        if (answer.response?.ok && !runtime.requests.signal.aborted) {
          configObserver?.refreshAudience()
        }
        return answer
      })
      .catch(() => undefined)
  }
  for (const interaction of INTERACTIONS) {
    window.addEventListener(interaction, present, { capture: true, passive: true })
  }
  stopLinkInteraction = () => {
    for (const interaction of INTERACTIONS) {
      window.removeEventListener(interaction, present, true)
    }
    stopLinkInteraction = undefined
  }
}

/**
 * Tells Sphericon who the visitor is: binds the visitor to the contact its keys name and writes its
 * traits. Without an Identity token it is a claim, which fills only what the contact lacks; with
 * one your server signed it is proven. The tracker sends Identify only with Tracker consent.
 *
 * The returned promise always resolves. An Identify that fails is discarded.
 */
export async function identify(payload: IdentifyInput): Promise<void> {
  const runtime = runtimeForCommand(['identify', payload])
  if (!runtime) {
    return
  }
  identityToken = payload.identityToken ?? identityToken

  // An identify is sent once: a failure is dropped, not retried.
  const answer = await collectIdentifyCreate({
    client: runtime.client,
    signal: runtime.requests.signal,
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
  if (answer?.response?.ok && !runtime.requests.signal.aborted) {
    configObserver?.refreshAudience()
  }
}

/**
 * Call it when the person signs out. The browser forgets the Identity token of the page's latest
 * identify, so a chat started next is not theirs, and the Link identity token of the page not yet
 * presented, and starts a visitor of its own, so what the next person does here is not stitched
 * onto them. Events queued before it keep the Visitor they were made for. Tracker consent
 * stays in effect.
 */
export function reset(): void {
  if (previewPage) {
    return
  }
  identityToken = null
  linkIdentityToken = null
  if (!isBrowser) {
    return
  }
  stopLinkInteraction?.()
  if (!trackerConfig) {
    enqueue(['reset'])
    return
  }
  if (siteChoice === 'pending' || workspacePolicy === null) {
    resetOnResume = true
    return
  }
  if (deferCommand(['reset'])) {
    return
  }
  const runtime = resumeDelivery()
  if (runtime) {
    delivery.send({ type: 'reset', visitorId: newVisitorId(trackerConfig.collectKey) })
    configObserver?.refreshAudience()
  } else {
    resetOnResume = true
  }
}

/**
 * A Telegram start link for the current visitor, for a "Get updates in Telegram" button the site
 * draws. Whoever presses Start in the bot with it binds their chat to this browser; after a proven
 * {@link identify} on this page, to the person its Identity token proves.
 *
 * @returns The link, or `null` if Tracker consent is absent, the tracker has yet to start,
 * the Workspace has no enabled default Telegram bot, or the call failed.
 */
export async function telegramStartLink(): Promise<string | null> {
  const runtime = delivery.getSnapshot().context.runtime
  if (!runtime || Date.now() >= policyExpiresAt) {
    return null
  }

  try {
    const { data } = await collectTelegramStartLinksCreate({
      client: runtime.client,
      signal: runtime.requests.signal,
      retry: 0,
      body: { visitorId: runtime.visitorId, identityToken },
    })

    return runtime.requests.signal.aborted ? null : (data?.url ?? null)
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
 * The tracker accepts Events only with Tracker consent.
 *
 * @param action The event's name, e.g. `viewed_pricing`. Names starting with `email.`,
 * `marketing.` or `contact.` belong to Sphericon and are refused.
 * @param properties Any JSON object, kept as sent.
 */
export function track(action: string, properties?: EventProperties): void {
  const runtime = runtimeForCommand(['track', action, properties])
  if (!runtime) {
    return
  }

  configObserver?.track(action)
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
  configObserver?.check()
  track('page.view', input)
}
