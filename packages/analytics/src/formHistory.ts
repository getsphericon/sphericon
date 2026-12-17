import type { PublicForm } from './formDisplay.ts'

const DAY_MS = 86_400_000
const VISIT_IDLE_MS = 30 * 60_000

export type Visit = [
  startedAt: number,
  lastPageAt: number,
  pages: number,
  returning: boolean,
  campaign: string,
  referrer: string,
]

interface FormInteraction {
  submitted?: boolean
  closedAt?: number
  visitStartedAt?: number
}

function historyKey(key: string): string {
  return `om_f_${key}`
}

function visitKey(key: string): string {
  return `om_v_${key}`
}

function read<T>(storage: () => Storage, key: string, fallback: T): T {
  try {
    return JSON.parse(storage().getItem(key) ?? 'null') ?? fallback
  } catch {
    return fallback
  }
}

function write(storage: () => Storage, key: string, value: unknown): boolean {
  try {
    storage().setItem(key, JSON.stringify(value))
    return true
  } catch {
    return false
  }
}

export function clearGrantedFormHistory(key: string): void {
  try {
    localStorage.removeItem(historyKey(key))
    localStorage.removeItem(visitKey(key))
  } catch {
    // The browser can disable storage.
  }
}

export function recordVisitPage(key: string, previous?: Visit): Visit {
  const now = Date.now()
  const name = visitKey(key)
  let last = previous
  try {
    last = JSON.parse(localStorage.getItem(name) ?? 'null') ?? previous
  } catch {
    // Keep counting page views in this document when storage is unavailable.
  }
  const visit: Visit =
    last && now - last[1] < VISIT_IDLE_MS
      ? [last[0], now, last[2] + 1, last[3], last[4], last[5]]
      : [
          now,
          now,
          1,
          Boolean(last),
          location.search.match(/(?:^\?|&)utm_[^&]*/g)?.join('') ?? '',
          document.referrer,
        ]
  try {
    localStorage.setItem(name, JSON.stringify(visit))
  } catch {
    // This visit still has the in-memory page count.
  }
  return visit
}

export function createFormHistory(key: string, granted: () => boolean) {
  const storageKey = historyKey(key)
  const inMemory = new Set<string>()

  function suppressed(form: PublicForm, visitStartedAt: number): boolean {
    if (
      inMemory.has(form.id) ||
      read<string[]>(() => sessionStorage, storageKey, []).includes(form.id)
    ) {
      return true
    }
    if (!granted()) {
      return false
    }
    const interaction = read<Record<string, FormInteraction>>(() => localStorage, storageKey, {})[
      form.id
    ]
    if (interaction?.submitted) {
      return true
    }
    if (interaction?.closedAt === undefined) {
      return false
    }
    if (form.rules.closeFrequency === 'never') {
      return true
    }
    if (form.rules.closeFrequency === 'nextVisit') {
      return interaction.visitStartedAt === visitStartedAt
    }
    return Date.now() < interaction.closedAt + (form.rules.closeFrequencyDays ?? 7) * DAY_MS
  }

  function record(id: string, submitted: boolean, visitStartedAt: number): void {
    if (granted()) {
      const interactions = read<Record<string, FormInteraction>>(() => localStorage, storageKey, {})
      const interaction = interactions[id]
      if (interaction?.submitted) {
        return
      }
      const next = submitted ? { submitted: true } : { closedAt: Date.now(), visitStartedAt }
      if (write(() => localStorage, storageKey, { ...interactions, [id]: next })) {
        return
      }
    }
    const ids = read<string[]>(() => sessionStorage, storageKey, [])
    if (!ids.includes(id) && !write(() => sessionStorage, storageKey, [...ids, id])) {
      inMemory.add(id)
    }
  }

  return { suppressed, record }
}
