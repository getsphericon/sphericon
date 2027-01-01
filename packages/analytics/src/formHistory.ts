import type { FormDisplayContext, PublicForm } from './formDisplay.ts'
import { read, write } from './storage.ts'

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
  return `sph_f_${key}`
}

function visitKey(key: string): string {
  return `sph_v_${key}`
}

export function clearGrantedFormHistory(key: string): void {
  try {
    localStorage.removeItem(historyKey(key))
    localStorage.removeItem(visitKey(key))
  } catch {
    // The browser can disable storage.
  }
}

export function recordVisitPage(
  key: string,
  maskAddress: (address: string) => string,
  previous?: Visit,
): Visit {
  const now = Date.now()
  const name = visitKey(key)
  // Without storage, the page views in this document are still counted.
  const last = read(() => localStorage, name, previous)
  const visit: Visit =
    last && now - last[1] < VISIT_IDLE_MS
      ? [last[0], now, last[2] + 1, last[3], last[4], last[5]]
      : [
          now,
          now,
          1,
          Boolean(last),
          location.search.match(/(?:^\?|&)utm_[^&]*/g)?.join('') ?? '',
          maskAddress(document.referrer),
        ]
  write(() => localStorage, name, visit)
  return visit
}

export function createFormHistory(
  key: string,
  { granted, whenConfirmed }: Pick<FormDisplayContext, 'granted' | 'whenConfirmed'>,
) {
  const storageKey = historyKey(key)
  const inMemory = new Set<string>()

  const closedInTab = () => read<string[]>(() => sessionStorage, storageKey, [])

  function suppressed(form: PublicForm, visitStartedAt: number): boolean {
    if (inMemory.has(form.id) || closedInTab().includes(form.id)) {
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

  function keep(id: string, interaction: FormInteraction): boolean {
    const interactions = read<Record<string, FormInteraction>>(() => localStorage, storageKey, {})
    const { submitted, closedAt = 0 } = interactions[id] ?? {}
    // Another tab may have kept a later close while this one waited.
    return (
      submitted === true ||
      closedAt > (interaction.closedAt ?? Infinity) ||
      write(() => localStorage, storageKey, { ...interactions, [id]: interaction })
    )
  }

  function record(id: string, submitted: boolean, visitOfClose: () => Visit | undefined): void {
    const closedAt = Date.now()
    const keepNow = () =>
      keep(id, submitted ? { submitted } : { closedAt, visitStartedAt: visitOfClose()?.[0] ?? 0 })
    if (granted() && keepNow()) {
      return
    }
    const ids = closedInTab()
    if (!ids.includes(id) && !write(() => sessionStorage, storageKey, [...ids, id])) {
      inMemory.add(id)
    }
    // Once it is kept with the grant, the close frequency decides in this tab too.
    whenConfirmed(() => {
      if (keepNow()) {
        inMemory.delete(id)
        write(
          () => sessionStorage,
          storageKey,
          closedInTab().filter((other) => other !== id),
        )
      }
    })
  }

  return { suppressed, record }
}
