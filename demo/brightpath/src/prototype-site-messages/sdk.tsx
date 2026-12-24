// PROTOTYPE — throwaway (getsphericon/sphericon#3045). The SDK as one device frame runs it: one
// read per page view (ADR 0329), the Display rules of ADR 0328, writes applied at once.
import { createContext, use, useCallback, useEffect, useMemo, useRef, useState } from 'react'
import type { ReactNode } from 'react'
import { useLocation, useNavigate } from 'react-router'

import { isSignedIn, read, setSignedIn, writes } from './server.ts'
import type { Device, Placement, SiteMessage } from './server.ts'

const params = new URLSearchParams(location.search)
const deviceParam = params.get('proto')
export const DEVICE: Device | null =
  import.meta.env.DEV && (deviceParam === 'laptop' || deviceParam === 'phone') ? deviceParam : null
export const VARIANT = params.get('variant') ?? 'A'
// The visit the SDK names (ADR 0328): one per page load of this frame.
const VISIT = Math.random().toString(36).slice(2, 8)

const OVERLAY_GAP_MS = 30_000
const RETURN_READ_AFTER_MS = 60_000
const RANK = { high: 3, normal: 2, low: 1 }

function byPriorityThenNewest(a: SiteMessage, b: SiteMessage): number {
  return RANK[b.priority] - RANK[a.priority] || b.sentAt - a.sentAt
}

function pageRulesMatch(message: SiteMessage, path: string): boolean {
  return !message.excludePaths.some((excluded) => path.startsWith(excluded))
}

interface SiteMessages {
  device: Device
  signedIn: boolean
  signIn: () => void
  signOut: () => void
  inbox: SiteMessage[]
  unread: number
  overlay: SiteMessage | null
  bar: SiteMessage | null
  embedded: (placement: Placement) => SiteMessage | null
  closeDisplay: (message: SiteMessage) => void
  clickDisplay: (message: SiteMessage) => void
  setRead: (message: SiteMessage, value: boolean) => void
  remove: (message: SiteMessage) => void
  follow: (message: SiteMessage) => void
  optOutOpen: boolean
  openOptOut: () => void
  closeOptOut: () => void
  confirmOptOut: () => void
  purchase: () => void
}

const Context = createContext<SiteMessages | null>(null)

export function useSiteMessages(): SiteMessages | null {
  return use(Context)
}

export function SiteMessagesProvider({
  device,
  children,
}: {
  device: Device
  children: ReactNode
}) {
  const location = useLocation()
  const navigate = useNavigate()
  const [signedIn, setSigned] = useState(() => isSignedIn(device))
  const [answer, setAnswer] = useState<SiteMessage[]>([])
  const [overlay, setOverlay] = useState<SiteMessage | null>(null)
  const [bar, setBar] = useState<SiteMessage | null>(null)
  const [optOutOpen, setOptOutOpen] = useState(false)
  const lastReadAt = useRef(0)
  const lastOverlayClosedAt = useRef(0)
  const overlayRef = useRef<SiteMessage | null>(null)
  const barRef = useRef<SiteMessage | null>(null)
  const timer = useRef<number | undefined>(undefined)
  overlayRef.current = overlay
  barRef.current = bar

  // Picks what the page view may open, over the answer it just read (ADR 0328).
  const place = useCallback(
    (messages: SiteMessage[], path: string) => {
      const live = messages.filter(
        (message) => message.format && message.display === 'live' && pageRulesMatch(message, path),
      )
      // A Display waiting for the 30 seconds is chosen again on each navigation, by the new page's rules.
      window.clearTimeout(timer.current)
      // What is on screen stays: a navigation never takes it away.
      if (!barRef.current) {
        const next = live
          .filter((message) => message.format === 'bar')
          .sort(byPriorityThenNewest)[0]
        setBar(next ?? null)
      }
      if (overlayRef.current) {
        return
      }
      const candidates = live
        .filter((message) => message.format === 'popup' || message.format === 'slide-in')
        .filter((message) => message.lastShownVisit[device] !== VISIT)
        .sort(byPriorityThenNewest)
      const next = candidates[0]
      if (!next) {
        return
      }
      const wait = lastOverlayClosedAt.current + OVERLAY_GAP_MS - Date.now()
      if (wait > 0) {
        timer.current = window.setTimeout(() => place(messages, path), wait)
        return
      }
      writes.shown(device, next.id, VISIT)
      // Set now, not at the next render: StrictMode runs the effect twice before it.
      overlayRef.current = next
      setOverlay(next)
    },
    [device],
  )

  const readNow = useCallback(() => {
    const messages = read(device)
    lastReadAt.current = Date.now()
    window.parent.postMessage({ type: 'proto-read', device, at: lastReadAt.current }, '*')
    if (!messages) {
      setAnswer([])
      return
    }
    setAnswer(messages)
    place(messages, location.pathname)
  }, [device, location.pathname, place])

  // A page view: the load and every single-page navigation read once.
  useEffect(() => {
    if (signedIn) {
      readNow()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [location.key, signedIn])

  // A return to the tab reads when the last read is older than a minute. The harness's "Return to
  // tab" button stands in for `visibilitychange`.
  useEffect(() => {
    const onMessage = (event: MessageEvent<{ type?: string }>) => {
      if (event.data.type === 'proto-return' && signedIn) {
        if (Date.now() - lastReadAt.current > RETURN_READ_AFTER_MS) {
          readNow()
        } else {
          window.parent.postMessage({ type: 'proto-skip', device }, '*')
        }
      }
    }
    window.addEventListener('message', onMessage)
    return () => window.removeEventListener('message', onMessage)
  }, [device, readNow, signedIn])

  const patch = (id: string, change: Partial<SiteMessage>) => {
    setAnswer((current) => current.map((m) => (m.id === id ? { ...m, ...change } : m)))
  }
  const drop = (id: string) => {
    setAnswer((current) => current.filter((m) => m.id !== id))
  }
  const takeOffScreen = (message: SiteMessage) => {
    if (overlay?.id === message.id) {
      setOverlay(null)
      lastOverlayClosedAt.current = Date.now()
    }
    if (bar?.id === message.id) {
      setBar(null)
    }
  }

  const value = useMemo<SiteMessages>(() => {
    const inbox = answer.filter((message) => message.inbox).sort((a, b) => b.sentAt - a.sentAt)
    return {
      device,
      signedIn,
      signIn: () => {
        setSignedIn(device, true)
        setSigned(true)
      },
      // reset(): everything personal leaves the page at once (ADR 0321).
      signOut: () => {
        setSignedIn(device, false)
        setSigned(false)
        setAnswer([])
        setOverlay(null)
        setBar(null)
      },
      inbox,
      unread: inbox.filter((message) => !message.read).length,
      overlay,
      bar,
      embedded: (placement) =>
        answer
          .filter(
            (message) =>
              message.format === 'embedded' &&
              message.placement === placement &&
              message.display === 'live' &&
              pageRulesMatch(message, location.pathname),
          )
          .sort(byPriorityThenNewest)[0] ?? null,
      closeDisplay: (message) => {
        writes.close(device, message.id)
        patch(message.id, { display: 'closed' })
        takeOffScreen(message)
      },
      clickDisplay: (message) => {
        writes.click(device, message.id)
        patch(message.id, { display: 'clicked' })
        takeOffScreen(message)
        void navigate(message.link)
      },
      setRead: (message, read) => {
        writes.setRead(device, message.id, read)
        patch(message.id, { read })
      },
      remove: (message) => {
        writes.remove(device, message.id)
        drop(message.id)
        takeOffScreen(message)
      },
      follow: (message) => {
        void navigate(message.link)
      },
      optOutOpen,
      openOptOut: () => setOptOutOpen(true),
      closeOptOut: () => setOptOutOpen(false),
      confirmOptOut: () => {
        writes.optOut(device)
        setOptOutOpen(false)
        setOverlay(null)
        setBar(null)
        readNow()
      },
      purchase: () => {
        writes.event(device, 'purchase')
      },
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [answer, bar, device, location.pathname, navigate, optOutOpen, overlay, readNow, signedIn])

  return <Context value={value}>{children}</Context>
}
