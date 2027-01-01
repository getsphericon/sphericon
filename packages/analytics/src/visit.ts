import { forcedLiveFormID } from './formPreviewLink.ts'
import type { TrackerConsent } from './index.ts'
import { bareAddress, isOtherSite } from './pageAddress.ts'
import { read, write } from './storage.ts'
import type { PageEntry } from './visitEntry.ts'
import { documentEntry, routeEntry } from './visitEntry.ts'

declare global {
  interface Document {
    /** Absent in a browser that loads no page ahead. */
    readonly prerendering?: boolean
  }
}

const VISIT_IDLE_MS = 30 * 60_000

// The visit the browser is in, with the campaign and the referrer of its entry. The forms count
// theirs apart, by the idle time alone (formHistory.ts).
type Visit = [lastActiveAt: number, campaign: string, referrer: string]

// What a reset leaves of a visit: a browser that counted one, and has had no activity since.
const ENDED: Visit = [0, '', '']

function storageKey(key: string): string {
  return `sph_visit_${key}`
}

export function forgetVisit(key: string): void {
  try {
    localStorage.removeItem(storageKey(key))
  } catch {
    // The browser can disable storage.
  }
}

export interface VisitContext {
  granted: () => boolean
  /** Writes the path of an address of the site as the site masks it. */
  maskAddress: (address: string) => string
  /** Takes a visit that started on the page of `entry`. */
  visitStarted: (entry: PageEntry) => void
}

/**
 * Tells of each visit that starts: after the idle time, on an entry from another site and on an
 * address with another campaign than the visit's (ADR 0425). The server decides again by the same
 * rule (visitstart.Starts).
 */
export function observeVisits(key: string, context: VisitContext) {
  let entry = documentEntry()
  // The first page not counted yet: one opened while consent is pending waits here, in memory only, with
  // the address and the referrer it had, and stays the entry of the pages after it.
  let uncounted: PageEntry | undefined = entry
  // Held only while the browser stores nothing, so a visit one tab ends is over in the others.
  let unstored: Visit | undefined

  function lastVisit(): Visit | undefined {
    return read(() => localStorage, storageKey(key), unstored)
  }

  // The visit, unless the browser had no activity for the idle time before the moment `at`.
  function visitAt(at: number): Visit | undefined {
    const last = lastVisit()
    return last && at - last[0] < VISIT_IDLE_MS ? last : undefined
  }

  function store(visit: Visit): void {
    unstored = write(() => localStorage, storageKey(key), visit) ? undefined : visit
  }

  function count(): void {
    if (!uncounted || document.prerendering || forcedLiveFormID() || !context.granted()) {
      return
    }
    // An entry repeated before any visit was counted, as by a consent tool that reloads the page, is
    // still the one that brought the visitor. Later its campaign and its referrer are of a past visit.
    const seen =
      uncounted.repeated && lastVisit() ? { ...uncounted, campaign: '', referrer: '' } : uncounted
    // What is stored, compared with what is stored, and sent.
    const written = (address: string) => bareAddress(context.maskAddress(address))
    const page = { ...seen, url: written(seen.url), referrer: written(seen.referrer) }
    uncounted = undefined
    const { startedAt = Date.now(), campaign, referrer } = page
    const last = visitAt(startedAt)
    if (
      last &&
      (!campaign || campaign === last[1]) &&
      (!referrer || referrer === last[2] || !isOtherSite(referrer))
    ) {
      store([Date.now(), last[1], last[2]])
      return
    }
    store([Date.now(), campaign, referrer])
    context.visitStarted(page)
  }

  // The browser may load a page ahead of the click that shows it, or for nothing.
  document.addEventListener(
    'prerenderingchange',
    () => {
      if (uncounted) {
        uncounted.startedAt = Date.now()
      }
      count()
    },
    { once: true },
  )

  return {
    count,
    navigate(): void {
      entry = routeEntry(entry.url)
      uncounted ??= entry
      count()
    },
    // What the visitor does keeps a visit on, and brings none back.
    active(): void {
      const last = visitAt(Date.now())
      if (last) {
        store([Date.now(), last[1], last[2]])
      }
    },
    // The page is of the person who signs out, and the next one starts a visit of the new Visitor.
    end: (): void => {
      count()
      // Nothing is stored before a grant, and a stored visit was granted.
      if (context.granted() || lastVisit()) {
        store(ENDED)
      }
      uncounted = undefined
      entry = { ...entry, campaign: '', referrer: '' }
    },
    consentChanged(state: TrackerConsent): void {
      if (state === 'denied') {
        unstored = undefined
        // The page seen under the refusal is not told of. Consent given later counts it from then on.
        uncounted = { ...entry, startedAt: undefined }
      }
      count()
    },
  }
}
