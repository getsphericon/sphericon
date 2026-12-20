// PROTOTYPE — throwaway, never merged (getsphericon/sphericon#3045).
//
// Question: on a desktop and a narrow screen, what makes an offer noticeable without interrupting
// checkout, and easy to find again? Plan: three Inbox variants (`?variant=A|B|C`) on the real
// Brightpath pages, two device frames (laptop and phone) side by side on /prototype/site-messages,
// both reading one fake server. Each Display Format is chosen per send, as an author would.
//
// This file is the fake server: it stands in for the Form host's personal read and writes
// (ADRs 0320–0323, 0328, 0329). It lives in localStorage under a "wipe me" key only so the two
// device frames, which are separate documents, see one server. A device frame never listens to it:
// it reads once per page view, as ADR 0329 says.

export type Device = 'laptop' | 'phone'
export type Format = 'popup' | 'slide-in' | 'bar' | 'embedded'
export type Placement = 'courses-top' | 'cart-top'
export type Priority = 'high' | 'normal' | 'low'

export interface SiteMessage {
  id: string
  title: string
  body: string
  buttonLabel: string
  link: string
  // null: an Inbox item only, no Display.
  format: Format | null
  placement: Placement
  inbox: boolean
  priority: Priority
  // Page rules: a URL path to exclude (a checkout, say). Where, never whom (ADR 0328).
  excludePaths: string[]
  sentAt: number
  expiresAt: number
  endEvents: string[]
  display: 'live' | 'closed' | 'clicked'
  read: boolean
  // The visit of the last popup or slide-in show (ADR 0328), by device: a visit is a browser's.
  lastShownVisit: Partial<Record<Device, string>>
  ended: null | 'expired' | 'end event' | 'removed' | 'opt-out'
}

interface State {
  clockOffset: number
  seq: number
  messages: SiteMessage[]
  signedIn: Record<Device, boolean>
  log: string[]
}

const KEY = 'PROTOTYPE-site-messages-wipe-me'
const DAY = 24 * 60 * 60 * 1000

function load(): State {
  const raw = localStorage.getItem(KEY)
  if (raw) {
    return JSON.parse(raw) as State
  }
  return { clockOffset: 0, seq: 0, messages: [], signedIn: { laptop: true, phone: true }, log: [] }
}

function save(state: State): void {
  localStorage.setItem(KEY, JSON.stringify(state))
}

function mutate(fn: (state: State) => void, line?: string): void {
  const state = load()
  fn(state)
  if (line) {
    state.log = [`${new Date(serverNow(state)).toLocaleString()}  ${line}`, ...state.log].slice(0, 40)
  }
  save(state)
}

function serverNow(state: State): number {
  return Date.now() + state.clockOffset
}

// The server alone ends a message: an Expiry passed is ended at the read (ADR 0329).
function expire(state: State): void {
  const now = serverNow(state)
  for (const message of state.messages) {
    if (!message.ended && now >= message.expiresAt) {
      message.ended = 'expired'
    }
  }
}

// --- Harness side: what a Broadcast, the clock and the operator do.

export type Draft = Omit<
  SiteMessage,
  'id' | 'sentAt' | 'expiresAt' | 'display' | 'read' | 'lastShownVisit' | 'ended'
> & { expiryDays: number }

export function send(draft: Draft): void {
  mutate((state) => {
    const now = serverNow(state)
    state.seq += 1
    const { expiryDays, ...rest } = draft
    state.messages.push({
      ...rest,
      id: `m${state.seq}`,
      sentAt: now,
      expiresAt: now + expiryDays * DAY,
      display: 'live',
      read: false,
      lastShownVisit: {},
      ended: null,
    })
  }, `sent "${draft.title}" (${draft.format ?? 'Inbox only'}${draft.inbox && draft.format ? ' + Inbox' : ''})`)
}

export function advanceClock(days: number): void {
  mutate((state) => {
    state.clockOffset += days * DAY
    expire(state)
  }, `server clock +${days} day(s)`)
}

export function wipe(): void {
  localStorage.removeItem(KEY)
}

export function snapshot(): State & { now: number } {
  const state = load()
  return { ...state, now: serverNow(state) }
}

export const STORE_KEY = KEY

// --- Device side: the personal read and writes (ADR 0321: only a signed-in browser).

export function isSignedIn(device: Device): boolean {
  return load().signedIn[device]
}

export function setSignedIn(device: Device, signedIn: boolean): void {
  mutate((state) => {
    state.signedIn[device] = signedIn
  }, `${device}: ${signedIn ? 'signed in' : 'signed out (reset)'}`)
}

// One read returns everything live (ADR 0329).
export function read(device: Device): SiteMessage[] | null {
  const state = load()
  if (!state.signedIn[device]) {
    return null
  }
  expire(state)
  save(state)
  return state.messages.filter((message) => !message.ended)
}

function write(device: Device, id: string, fn: (message: SiteMessage) => void, what: string): void {
  mutate((state) => {
    const message = state.messages.find((candidate) => candidate.id === id)
    // A write on an ended message records nothing (ADR 0329).
    if (message && !message.ended) {
      fn(message)
    }
  }, `${device}: ${what} ${id}`)
}

export const writes = {
  shown: (device: Device, id: string, visit: string) => {
    write(device, id, (message) => (message.lastShownVisit[device] = visit), 'showed')
  },
  close: (device: Device, id: string) => {
    write(device, id, (message) => (message.display = 'closed'), 'closed Display of')
  },
  click: (device: Device, id: string) => {
    write(device, id, (message) => (message.display = 'clicked'), 'clicked Display of')
  },
  setRead: (device: Device, id: string, value: boolean) => {
    write(device, id, (message) => (message.read = value), value ? 'read' : 'marked unread')
  },
  remove: (device: Device, id: string) => {
    write(device, id, (message) => (message.ended = 'removed'), 'removed')
  },
  // An `everything` Unsubscribe of (`site`, Contact) ends every live message (ADR 0323).
  optOut: (device: Device) => {
    mutate((state) => {
      for (const message of state.messages) {
        message.ended ??= 'opt-out'
      }
    }, `${device}: unsubscribed from site messages`)
  },
  // The Contact's Event: an End event matching it ends the message (ADR 0322).
  event: (device: Device, name: string) => {
    mutate((state) => {
      for (const message of state.messages) {
        if (!message.ended && message.endEvents.includes(name)) {
          message.ended = 'end event'
        }
      }
    }, `${device}: event "${name}"`)
  },
}
