import { v4 as uuid } from 'uuid'

import { CollectEventsMaxItems } from './bounds.gen.ts'
import { collectClient, LIBRARY, submitEvents } from './collectClient.ts'
import type { CollectClient } from './collectClient.ts'
import type { FormObservation, FormSubmitter } from './formDisplay.ts'
import { clearGrantedFormHistory } from './formHistory.ts'
import { replaceLinkIdentityURL } from './formNavigation.ts'
import { forcedLiveFormID, takeFormPreview } from './formPreviewLink.ts'
import type {
  CollectEventInput,
  CollectIdentifyInput,
  EmailAddress,
  JsonObject,
} from './generated/collect/models.ts'
import type { FormConfig } from './generated/forms/models.ts'
import { loadFormPreview } from './loadFormDisplay.ts'
import { isOtherSite, maskAddress, maskPageView } from './pageAddress.ts'
import type { MaskPath } from './pageAddress.ts'
import { read, write } from './storage.ts'
import { forgetVisit } from './visit.ts'
import type { PageEntry } from './visitEntry.ts'
import { readVisitorCookie, removeVisitorCookie, writeVisitorCookie } from './visitorCookie.ts'
import {
  addHandOver,
  observeFollowedLinks,
  observeHandOvers,
  openedAt,
  takeHandOver,
  withoutHandOver,
} from './visitorHandOver.ts'
import { formOrigin, observeWorkspaceConfig } from './workspaceConfig.ts'

const FLUSH_DELAY_MS = 200
// A site may await its Identify, so one the instance does not take is given up this long after the call.
const IDENTIFY_LIFETIME_MS = 30_000
// The offline queue holds at most the Events one request may carry.
const QUEUE_LIMIT = CollectEventsMaxItems

// SSR guard: the package is imported on the server (Next/Remix/TanStack Start).
// `typeof window` never throws when undefined, so this is safe at module load,
// and every exported entry point below short-circuits to a no-op on the server.
const isBrowser = typeof window !== 'undefined'

/** Where the tracker sends: the Workspace's collect key and the host that serves its tracking. */
export interface TrackerConfig {
  /** The Workspace's collect key, from **Settings → Data sources → Website**. It is public: it sits in the page. */
  collectKey: string
  /**
   * The origin the tracker sends to, without `/collect`: the Workspace's Tracking domain while it
   * serves, the instance's origin otherwise, e.g. `https://sphericon.example.com`.
   */
  baseUrl: string
  /** The Form host origin. Defaults to baseUrl when the instance uses one origin. */
  formUrl?: string
  /**
   * Writes the path of a page of the site before the tracker stores or sends its address, for a path
   * that holds a token or a name:
   * `(url) => url.pathname.startsWith('/invitations/') ? '/invitations' : url.pathname`.
   *
   * It is called for an address of the site itself, its subdomains included: the address and the referrer
   * of a visit, those of a Form's observations and responses, and `url`, `path` and `referrer` of
   * {@link trackPageView}. It is given the address to write, which is not always the current page's.
   * The origin, the query and another site's address stay as they are. When it throws or returns no path
   * that starts with `/`, the path is `/` and the error is reported to the page.
   *
   * The properties of {@link track}, the page title and the other scripts of the page are not covered,
   * and what was stored before it was set is not rewritten.
   */
  maskPath?: ((url: URL) => string) | undefined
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

type PageView = Parameters<typeof trackPageView>[0]

type EventCommand =
  | ['track', string, EventProperties | undefined]
  // A command of its own, so that its addresses are masked however long the call waits, against the
  // address of the page the call was made on.
  | ['pageView', PageView, string]

type DeferredCommand = ['identify', IdentifyInput?] | EventCommand | ['reset']

type QueueCommand =
  | DeferredCommand
  | ['setTrackerConsent', TrackerConsent]
  | ['init', Partial<TrackerConfig>?]
type WorkspacePolicy = Pick<FormConfig, 'requireTrackerConsent' | 'sites'>

interface Runtime {
  client: CollectClient
  visitorId: string
  requests: AbortController
  queueKey: string
  /** The Events the collector has not settled, oldest first. */
  pendingEvents: CollectEventInput[]
  sending: boolean
  identifying: boolean
}

interface PendingIdentify {
  body: CollectIdentifyInput
  /** Aborted when the page stops waiting for the Identify. */
  expired: AbortController
  /** Takes it out of the queue and resolves the site's call. */
  settle: (landed: boolean) => void
}

interface PendingObservation {
  observation: FormObservation
  /** Absent until it is first sent when no Visitor was known at its moment. */
  visitorId: string | undefined
}

/** Whose call it was, and when, for one that waits for the configuration. */
interface CallMoment {
  /** Absent when no Visitor was known at its moment. */
  visitorId: string | undefined
  occurredAt: string
  /** The page it was made on: an Event opens a form on that page only. */
  url: string
}

declare global {
  interface Window {
    _spq?: QueueCommand[]
  }
}

function normalizeConfig(config: Partial<TrackerConfig> | null | undefined): TrackerConfig | null {
  const collectKey = config?.collectKey?.trim()

  if (!collectKey) {
    return null
  }

  const baseUrl = (config?.baseUrl?.trim() || '').replace(/\/$/, '')

  return {
    collectKey,
    baseUrl,
    formUrl: config?.formUrl?.trim() ?? '',
    maskPath: config?.maskPath,
  }
}

// A plain tag takes the rest of the configuration from its attributes, and the function from here.
function findMaskPathInQueue(commands: QueueCommand[]): MaskPath | undefined {
  for (const command of commands) {
    if (command[0] === 'init' && command[1]?.maskPath) {
      return command[1].maskPath
    }
  }

  return undefined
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

function eventQueueKey(collectKey: string): string {
  return `sph_q_${collectKey}`
}

// newVisitorId starts a visitor of its own on this browser: a fresh id in the cookie.
function newVisitorId(collectKey: string): string {
  return keepVisitor(collectKey, uuid())
}

function keepVisitor(collectKey: string, visitorId: string): string {
  writeVisitorCookie(collectKey, visitorId)

  return visitorId
}

// The browser keeps the Visitor it has here, and one another site handed over comes before a new one.
function getOrCreateVisitorId(collectKey: string): string {
  const existing = readVisitorCookie(collectKey)

  // An empty cookie names nobody.
  return existing || keepVisitor(collectKey, visitorHandedOver() ?? uuid())
}

// Unsent events live in localStorage so a restart of the instance, or a page load, never loses them.
function readQueue(queueKey: string): CollectEventInput[] {
  const stored = read<CollectEventInput[]>(() => localStorage, queueKey, [])

  return Array.isArray(stored) ? stored.slice(-QUEUE_LIMIT) : []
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
    flushPending = false
    flushTimer = window.setTimeout(onFlushWindowEnd, FLUSH_DELAY_MS)
    requestFlush()
  }
}

function cancelScheduledFlush(): void {
  window.clearTimeout(flushTimer)
  flushTimer = undefined
  flushPending = false
}

function persistQueue({ queueKey, pendingEvents }: Runtime): void {
  // When storage is full or blocked, the in-memory queue still retries.
  write(() => localStorage, queueKey, pendingEvents)
}

// One batch is out at a time (ADR 0046). An Event tracked meanwhile joins the queue and waits for the
// next one, and only the Events the collector settled leave the queue.
async function sendBatch(runtime: Runtime): Promise<void> {
  if (runtime.sending || runtime.pendingEvents.length === 0) {
    return
  }
  const { signal } = runtime.requests
  runtime.sending = true
  const settled = await submitEvents(runtime.client, runtime.pendingEvents, signal)
  runtime.sending = false
  // A paused runtime has handed its queue over.
  if (settled.length === 0 || signal.aborted) {
    return
  }
  runtime.pendingEvents = runtime.pendingEvents.filter((event) => !settled.includes(event))
  persistQueue(runtime)
  flushSoon()
}

// The Identifies the collector has not settled, oldest first. They outlive a paused runtime, as Events
// do, and are never stored: one may carry an Identity token.
let pendingIdentifies: PendingIdentify[] = []

// One Identify is out at a time, so one sent again never lands after a later one.
async function sendIdentifies(runtime: Runtime): Promise<void> {
  const [next] = pendingIdentifies
  if (runtime.identifying || !next) {
    return
  }
  const { signal } = runtime.requests
  runtime.identifying = true
  const landed = await runtime.client
    .collectIdentifyCreate(next.body, { signal: AbortSignal.any([signal, next.expired.signal]) })
    .then(() => true)
    .catch(() => false)
  runtime.identifying = false
  // A paused runtime leaves it to the next one.
  if (landed || !signal.aborted) {
    next.settle(landed)
  }
  if (!signal.aborted) {
    void sendIdentifies(runtime)
  }
}

// The Form observations the collector has not settled. As Identifies do, they outlive a paused runtime
// and are never stored: a refresh of the configuration pauses it while a form is open.
let pendingObservations: PendingObservation[] = []

// What an open form does once the refreshed configuration confirms the grant: keep a close in localStorage,
// send a submit.
const awaitingGrant: (() => void)[] = []

// The calls made while there is no live configuration, oldest first.
const deferredCommands: {
  command: DeferredCommand
  explicitlyGranted: boolean
  moment: CallMoment
}[] = []

// Aborted once the grant of this moment ends: one given later is another grant, with a controller of its own.
let grantEnded = new AbortController()

// Without a grant, neither a call nor what a form saw or would keep outlives the pause, and a submit on its
// way names no Visitor.
function dropWaiting(): void {
  grantEnded.abort()
  grantEnded = new AbortController()
  deferredCommands.length = 0
  pendingObservations = []
  awaitingGrant.length = 0
}

// Each leaves on its own, and one sent again keeps its ID, so it counts once.
async function sendObservation(runtime: Runtime, pending: PendingObservation): Promise<void> {
  const { signal } = runtime.requests
  pending.visitorId ??= runtime.visitorId
  await runtime.client
    .collectOnsiteFormObservationsCreate(
      {
        ...pending.observation,
        visitorId: pending.visitorId,
        sentAt: new Date().toISOString(),
      },
      { signal },
    )
    .catch(() => undefined)
  // A paused runtime leaves it to the next one.
  if (!signal.aborted) {
    pendingObservations = pendingObservations.filter((other) => other !== pending)
  }
}

// The page's runtime while the tracker may send, null before it starts and while it is paused.
let activeRuntime: Runtime | null = null
let trackerConfig: TrackerConfig | null = null
let siteChoice: TrackerConsent | undefined
let previewPage = false
let workspacePolicy: WorkspacePolicy | null | undefined = undefined
// The last policy the Form host answered. A refresh that fails is not a withdrawal, so a call made and
// what an open form saw meanwhile are kept under it, and sent only under the next one.
let lastPolicy: WorkspacePolicy | undefined
let policyExpiresAt = Infinity
let configObserver: ReturnType<typeof observeWorkspaceConfig> | undefined
let suspendedEvents: CollectEventInput[] | undefined
let initializing = false
// The Visitor made while nothing may be stored, by a reset, a withdrawal or the first submit: the next
// runtime starts it.
let nextVisitorId: string | undefined
// The Visitor another site of the Workspace handed over in the page's address. It waits here, in memory
// only, for the grant that starts the first runtime.
let handedOverVisitorId: string | undefined
// Whether a runtime has started on this page. Then the page has had a Visitor and takes none from another
// site, also while it is paused and where the browser refuses the cookie.
let hadVisitor = false
let discardStoredEvents = false
let withdrawalChannel: BroadcastChannel | undefined
let notifiedConsent: TrackerConsent = 'pending'
const consentListeners = new Set<(state: TrackerConsent) => void>()
let stopLinkInteraction: (() => void) | undefined
// The page keeps its Link identity token until presentation or reset. The Identity token from its
// latest Identify is also memory-only (ADR 0171).
let linkIdentityToken: string | null = null
let identityToken: string | null = null

/** Returns the current permission to track. */
export function getTrackerConsent(): TrackerConsent {
  return consentUnder(workspacePolicy)
}

function consentUnder(
  policy: Pick<WorkspacePolicy, 'requireTrackerConsent'> | null | undefined,
): TrackerConsent {
  if (siteChoice === 'denied') {
    return 'denied'
  }
  if (!policy) {
    return 'pending'
  }
  return siteChoice ?? (policy.requireTrackerConsent ? 'pending' : 'granted')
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
  if (!activeRuntime) {
    return
  }
  suspendedEvents = activeRuntime.pendingEvents
  cancelScheduledFlush()
  stopLinkInteraction?.()
  activeRuntime.requests.abort()
  activeRuntime = null
}

// The next runtime starts a Visitor of its own, whoever the page's address names.
function startNextVisitorAnew(): void {
  nextVisitorId = uuid()
  handedOverVisitorId = undefined
  removeLinkIdentityParam()
}

function applySiteChoice(state: TrackerConsent): void {
  siteChoice = state
  if (state !== 'granted') {
    dropWaiting()
    pauseDelivery()
  }
  if (state === 'denied') {
    suspendedEvents = undefined
    for (const { settle } of pendingIdentifies) {
      settle(false)
    }
    identityToken = null
    linkIdentityToken = null
    startNextVisitorAnew()
    if (trackerConfig) {
      removeVisitorCookie(trackerConfig.collectKey)
      discardStoredEvents = !removeStoredEvents(eventQueueKey(trackerConfig.collectKey))
      clearGrantedFormHistory(trackerConfig.collectKey)
      forgetVisit(trackerConfig.collectKey)
    }
  }
  if (!initializing) {
    resumeDelivery()
    notifyConsent()
  }
}

/**
 * @internal
 * Supplies the live Workspace policy. Undefined is the initial load, and null is a configuration that
 * could not be loaded.
 */
export function configureTrackerConsent(
  policy: WorkspacePolicy | null | undefined,
  expiresAt = Infinity,
): void {
  workspacePolicy = policy
  lastPolicy = policy ?? lastPolicy
  policyExpiresAt = expiresAt
  if (getTrackerConsent() !== 'granted') {
    pauseDelivery()
  }
  if (consentUnder(lastPolicy) !== 'granted') {
    dropWaiting()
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
  if (activeRuntime) {
    return activeRuntime
  }
  const { collectKey } = trackerConfig
  const queueKey = eventQueueKey(collectKey)
  const runtime: Runtime = {
    client: collectClient(trackerConfig),
    visitorId: nextVisitorId ?? getOrCreateVisitorId(collectKey),
    queueKey,
    requests: new AbortController(),
    pendingEvents: discardStoredEvents ? [] : (suspendedEvents ?? readQueue(queueKey)),
    sending: false,
    identifying: false,
  }
  if (nextVisitorId) {
    writeVisitorCookie(collectKey, nextVisitorId)
    nextVisitorId = undefined
  }
  handedOverVisitorId = undefined
  hadVisitor = true
  suspendedEvents = undefined
  if (discardStoredEvents) {
    discardStoredEvents = !removeStoredEvents(queueKey)
  }
  activeRuntime = runtime
  flushSoon()
  void sendIdentifies(runtime)
  for (const pending of pendingObservations) {
    void sendObservation(runtime, pending)
  }
  presentLinkIdentityOnInteraction()
  return runtime
}

// Anyone can write a link with a Visitor in it, so a Workspace that lists no site on this domain takes none.
function visitorHandedOver(): string | undefined {
  const isOurs =
    handedOverVisitorId && lastPolicy?.sites.some((site) => !isOtherSite(`https://${site}`))
  return isOurs ? handedOverVisitorId : undefined
}

// Whose a call, an observation or a submit is, also while the configuration is refreshed: after a reset, the
// Visitor the next runtime starts. None is stored meanwhile.
function visitorOfNow({ collectKey }: TrackerConfig): string | undefined {
  return (
    nextVisitorId ??
    activeRuntime?.visitorId ??
    readVisitorCookie(collectKey) ??
    visitorHandedOver()
  )
}

// While the configuration is refreshed the observation waits for the answer.
function observeForm(observation: FormObservation): boolean {
  if (!trackerConfig || consentUnder(lastPolicy) !== 'granted') {
    return false
  }
  const runtime = resumeDelivery()
  const pending = { observation, visitorId: visitorOfNow(trackerConfig) }
  pendingObservations = [...pendingObservations, pending]
  if (runtime) {
    void sendObservation(runtime, pending)
  }
  return true
}

// A submit names one Visitor whatever happens while it waits. The first grant may come during a refresh,
// before any Visitor is known.
function submitterOfNow(): FormSubmitter | undefined {
  if (!trackerConfig || consentUnder(lastPolicy) !== 'granted') {
    return undefined
  }
  const known = visitorOfNow(trackerConfig)
  const visitorId = known ?? uuid()
  if (!known) {
    nextVisitorId = visitorId
  }
  return { visitorId, withdrawn: grantEnded.signal }
}

// What a form does with a close or a submit made while the configuration is refreshed waits for an answer that
// still grants.
function whenConfirmed(keep: () => void): void {
  if (consentUnder(lastPolicy) === 'granted') {
    awaitingGrant.push(keep)
  }
}

// The configuration calls it once its forms are live, so that the page's visit is counted by then.
function confirmGrant(): void {
  if (hasLiveGrant()) {
    for (const keep of awaitingGrant.splice(0)) {
      keep()
    }
  }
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
  if (activeRuntime && Date.now() < policyExpiresAt) {
    void sendBatch(activeRuntime)
  }
}

// The page may not come back: every Identify leaves now, the one being sent too, since it may be
// waiting for its next attempt. Sending one twice changes nothing.
function flushOnPageHide(): void {
  cancelScheduledFlush()
  requestFlush()
  if (!activeRuntime || Date.now() >= policyExpiresAt) {
    return
  }
  const { client, requests } = activeRuntime
  for (const { body } of pendingIdentifies) {
    client.collectIdentifyOnce(body, { signal: requests.signal }).catch(() => undefined)
  }
}

function enqueue(command: QueueCommand): void {
  window._spq ??= []
  Array.prototype.push.call(window._spq, command)
}

// What the site passed, as it is now: the site may change it before it leaves, and what is not JSON
// would hold up the rest, so it is reported to the page. An address in it may be the page's own from before
// the Visitor handed over was taken out.
function snapshot<T>(value: T): T | undefined {
  try {
    const copy: T = JSON.parse(withoutHandOver(JSON.stringify(value)))
    return copy
  } catch (error) {
    window.reportError(error)
    return undefined
  }
}

function awaitsFirstPolicy(): boolean {
  return initializing || workspacePolicy === undefined
}

// Without a live configuration a call waits for the next one, if consent was granted at its moment, and
// is dropped otherwise.
function deferCommand(command: DeferredCommand, config: TrackerConfig, moment?: CallMoment): void {
  // Before the first policy the replay finds out whether the default is a grant.
  const policy = workspacePolicy === undefined ? { requireTrackerConsent: false } : lastPolicy
  const kept = consentUnder(policy) === 'granted' && snapshot(command)
  if (!kept) {
    return
  }
  if (deferredCommands.length === QUEUE_LIMIT) {
    // An Event gives way before an Identify, which says whose the Events after it are.
    const oldestEvent = deferredCommands.findIndex(
      ({ command: [name] }) => name === 'track' || name === 'pageView',
    )
    deferredCommands.splice(Math.max(oldestEvent, 0), 1)
  }
  deferredCommands.push({
    command: kept,
    explicitlyGranted: siteChoice === 'granted',
    moment: moment ?? {
      // The first policy may yet refuse the cookie.
      visitorId: awaitsFirstPolicy() ? undefined : visitorOfNow(config),
      occurredAt: new Date().toISOString(),
      url: window.location.href,
    },
  })
}

function runtimeForCommand(command: DeferredCommand, moment?: CallMoment): Runtime | null {
  if (!isBrowser || previewPage || forcedLiveFormID()) {
    return null
  }
  if (!trackerConfig) {
    if (siteChoice !== 'pending' && siteChoice !== 'denied') {
      enqueue(command)
    }
    return null
  }
  if (!awaitsFirstPolicy() && hasLiveGrant()) {
    return resumeDelivery()
  }
  deferCommand(command, trackerConfig, moment)
  return null
}

function replayDeferredCommands(): void {
  if (!workspacePolicy) {
    return
  }
  const commands = deferredCommands.splice(0)
  if (getTrackerConsent() !== 'granted') {
    return
  }
  for (const { command, explicitlyGranted, moment } of commands) {
    if (explicitlyGranted || !workspacePolicy.requireTrackerConsent) {
      processQueueCommand(command, moment)
    }
  }
}

function processQueueCommand(command: QueueCommand, moment?: CallMoment): void {
  if (command[0] === 'setTrackerConsent') {
    setTrackerConsent(command[1])
    return
  }

  if (command[0] === 'init') {
    // Config is resolved during initTracking; ignore late init commands.
    return
  }

  if (command[0] === 'identify') {
    void sendIdentify(command[1] ?? {}, moment)
    return
  }

  if (command[0] === 'reset') {
    reset()
    return
  }

  recordEvent(command, moment)
}

/**
 * Starts the tracker for this page. With Tracker consent it gives the browser a Visitor id and
 * sends eligible Events from `window._spq` and the durable queue. Start it once in the browser.
 *
 * @param config Where to send. Without it the tracker takes the `init` command queued on
 * `window._spq`, and without that it does not start.
 */
export function initTracking(config?: TrackerConfig, scriptOrigin?: string): void {
  if (!isBrowser || trackerConfig || previewPage) {
    return
  }

  const initialQueue = Array.isArray(window._spq) ? [...window._spq] : []

  const resolved = normalizeConfig(config) ?? findConfigInQueue(initialQueue)

  if (!resolved) {
    return
  }

  // First of all, so that nothing below reads it in the address.
  const handedOver = takeHandOver(resolved.collectKey, openedAt())
  const preview = takeFormPreview()
  if (preview) {
    previewPage = true
    window._spq = []
    window._spq.push = () => 0
    void loadFormPreview(formOrigin(resolved, scriptOrigin), resolved.collectKey, preview)
    return
  }

  trackerConfig = {
    ...resolved,
    maskPath: resolved.maskPath ?? findMaskPathInQueue(initialQueue),
  }
  handedOverVisitorId = handedOver
  window._spq = []
  window._spq.push = (...commands) => {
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

  window.addEventListener('pagehide', flushOnPageHide)
  observeFollowedLinks(withVisitor)
  // Before the observer of the configuration, which reads the address of each route.
  observeHandOvers(resolved.collectKey, (visitorId) => {
    handedOverVisitorId = hadVisitor ? undefined : visitorId
  })
  if (workspacePolicy === undefined) {
    configObserver = observeWorkspaceConfig(trackerConfig, scriptOrigin, {
      apply: configureTrackerConsent,
      suspend: pauseDelivery,
      granted: hasLiveGrant,
      getVisitorId: () => resumeDelivery()?.visitorId,
      submitterOfNow,
      observe: observeForm,
      maskAddress: (address) => maskAddress(address, trackerConfig?.maskPath),
      whenConfirmed,
      confirm: confirmGrant,
      visitStarted: recordVisit,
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
    const runtime = activeRuntime
    const token = linkIdentityToken
    linkIdentityToken = null
    if (!runtime || !token) {
      return
    }
    void runtime.client
      .collectLinkIdentitiesCreate(
        { visitorId: runtime.visitorId, token },
        { signal: runtime.requests.signal },
      )
      .then((answer) => {
        if (!runtime.requests.signal.aborted) {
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
 * The returned promise always resolves, within half a minute. An Identify the instance cannot take
 * now is sent again until then; one it refuses is discarded at once.
 */
export async function identify(payload: IdentifyInput): Promise<void> {
  return sendIdentify(payload)
}

async function sendIdentify(payload: IdentifyInput, moment?: CallMoment): Promise<void> {
  const runtime = runtimeForCommand(['identify', payload], moment)
  if (!runtime) {
    return
  }
  const visitorId = moment?.visitorId ?? runtime.visitorId
  // The person of a call that waited may have signed out since.
  if (visitorId === runtime.visitorId) {
    identityToken = payload.identityToken ?? identityToken
  }

  const body: CollectIdentifyInput = {
    visitorId,
    email: payload.email ?? null,
    phone: payload.phone ?? null,
    subjectId: payload.subjectId ?? null,
    identityToken: payload.identityToken ?? null,
    traits: snapshot(payload.traits ?? null) ?? null,
    context: browserContext(),
  }
  const landed = await new Promise<boolean>((resolve) => {
    const expired = new AbortController()
    const settle = (result: boolean) => {
      pendingIdentifies = pendingIdentifies.filter((pending) => pending.expired !== expired)
      resolve(result)
    }
    // Once it is settled this changes nothing.
    window.setTimeout(() => {
      expired.abort()
      settle(false)
    }, IDENTIFY_LIFETIME_MS)
    pendingIdentifies = [...pendingIdentifies, { body, expired, settle }]
    void sendIdentifies(runtime)
  })
  if (landed && activeRuntime) {
    configObserver?.refreshAudience()
  }
}

/**
 * Call it when the person signs out. The browser forgets the Identity token of the page's latest
 * identify, so a chat started next is not theirs, and the Link identity token of the page not yet
 * presented, and starts a visitor of its own, so what the next person does here is not stitched
 * onto them. Events queued before it keep the Visitor they were made for. The visit ends too, and
 * the next page starts one by its own entry. Tracker consent stays in effect.
 */
export function reset(): void {
  if (previewPage) {
    return
  }
  identityToken = null
  linkIdentityToken = null
  // Also when the reset waits for the configuration, which may drop it.
  handedOverVisitorId = undefined
  if (!isBrowser) {
    return
  }
  stopLinkInteraction?.()
  if (!trackerConfig) {
    enqueue(['reset'])
    return
  }
  // The calls before it do not name their Visitor yet, so it waits in its place among them.
  if (awaitsFirstPolicy() && siteChoice !== 'pending') {
    deferCommand(['reset'], trackerConfig)
    return
  }
  const runtime = resumeDelivery()
  // A page not counted yet is of the person who signs out.
  configObserver?.endVisit()
  if (runtime) {
    // The Events queued before it keep the Visitor they were made for.
    runtime.visitorId = newVisitorId(trackerConfig.collectKey)
    configObserver?.refreshAudience()
  } else {
    startNextVisitorAnew()
    // A call that found no Visitor to name is not the next person's.
    const former = uuid()
    for (const { moment } of deferredCommands) {
      moment.visitorId ??= former
    }
  }
}

/**
 * The address with the visitor of this browser in its fragment, for a button that opens another site of
 * the Workspace from code: `location.assign(withVisitor('https://app.example.com/signup'))`. The tracker
 * there goes on with the same visitor. Call it as the person leaves: it is good for 2 minutes. A link the
 * browser follows by itself needs no call.
 *
 * @param address An absolute address. The Workspace's sites are listed under **Settings → Data sources →
 * Website**.
 * @returns The same address when there is nothing to add: without Tracker consent, and for an address
 * that is not `https`, not of a listed site or on the domain of this page.
 */
export function withVisitor(address: string): string {
  const runtime = resumeDelivery()
  if (!runtime || !trackerConfig || !workspacePolicy) {
    return address
  }
  return addHandOver(address, {
    collectKey: trackerConfig.collectKey,
    visitorId: runtime.visitorId,
    sites: workspacePolicy.sites,
  })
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
  const runtime = activeRuntime
  if (!runtime || Date.now() >= policyExpiresAt) {
    return null
  }

  try {
    const { data } = await runtime.client.collectTelegramStartLinksCreate(
      { visitorId: runtime.visitorId, identityToken },
      { signal: runtime.requests.signal },
    )

    return runtime.requests.signal.aborted ? null : data.url || null
  } catch {
    return null
  }
}

// The browser's time zone and language are guesses the server uses only for a Contact that has none.
function browserContext(): NonNullable<CollectIdentifyInput['context']> {
  return {
    timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone || null,
    locale: navigator.language || null,
    library: LIBRARY,
  }
}

/**
 * Records something the visitor did. The event is queued and sent in a batch shortly after, and
 * when the page is hidden; an event the instance could not take is kept and sent again later.
 * The tracker accepts Events only with Tracker consent.
 *
 * @param action The event's name, e.g. `viewed_pricing`, at most 255 characters. Names starting with `email.`,
 * `marketing.`, `contact.` or `visit.` belong to Sphericon and are refused.
 * @param properties Any JSON object, read as the call is made. An event whose properties are not JSON
 * is reported to the page as an error and not sent.
 *
 * An order event such as `Order Completed` is an ordinary event here: the collect key is public, so
 * orders and revenue are read only from what your server reports.
 */
export function track(action: string, properties?: EventProperties): void {
  recordEvent(['track', action, properties])
}

// The addresses are masked here, before the Event is stored: the command that waits keeps them in
// memory as the site gave them.
function eventProperties(command: EventCommand): EventProperties | undefined {
  if (command[0] === 'track') {
    return snapshot(command[2] ?? null)
  }
  const view = snapshot(command[1])
  return view && maskPageView(view, trackerConfig?.maskPath, command[2])
}

function recordEvent(command: EventCommand, moment?: CallMoment): void {
  const runtime = runtimeForCommand(command, moment)
  if (!runtime) {
    return
  }

  const action = command[0] === 'track' ? command[1] : 'page.view'
  const sent = eventProperties(command)
  if (sent === undefined) {
    return
  }
  if (!moment || moment.url === window.location.href) {
    configObserver?.track(action)
  }
  queueEvent(runtime, {
    visitorId: moment?.visitorId ?? runtime.visitorId,
    action,
    properties: sent,
    occurredAt: moment?.occurredAt ?? new Date().toISOString(),
  })
}

function queueEvent(runtime: Runtime, event: Omit<CollectEventInput, 'clientEventId'>): void {
  runtime.pendingEvents = [...runtime.pendingEvents, { ...event, clientEventId: uuid() }].slice(
    -QUEUE_LIMIT,
  )
  persistQueue(runtime)
  flushSoon()
}

// The visit starts as its entry page was opened, also when consent came later.
function recordVisit({ url, referrer, campaign, startedAt = Date.now() }: PageEntry): void {
  const runtime = resumeDelivery()
  // A page without a web address (a file, a frame made in place) is no page of the site.
  if (!runtime || !url) {
    return
  }
  queueEvent(runtime, {
    visitorId: runtime.visitorId,
    action: 'visit.started',
    properties: { url: url + (campaign && `?${campaign}`), ...(referrer && { referrer }) },
    occurredAt: new Date(startedAt).toISOString(),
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
  // A server renders no page, and records nothing.
  recordEvent(['pageView', input, isBrowser ? window.location.href : ''])
}
