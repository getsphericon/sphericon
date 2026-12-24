/* oxlint-disable max-params -- a throwaway prototype, never merged */
// PROTOTYPE — throwaway (getsphericon/sphericon#3047). One Site message as its author holds it (ADRs
// 0320, 0322, 0328, 0367, 0369), three sample Contacts and the checks an editor could show.
export type Format = 'popup' | 'slide-in' | 'bar' | 'embedded'
export type Scenario = 'blank' | 'offer' | 'announcement' | 'long'

export interface Draft {
  name: string
  display: boolean
  inbox: boolean
  format: Format
  placement: string
  title: string
  text: string
  image: string
  imageAlt: string
  button: string
  url: string
  include: string
  exclude: string
  device: 'all' | 'desktop' | 'phone'
  trigger: 'load' | 'delay' | 'scroll' | 'exit'
  priority: 'high' | 'normal' | 'low'
  expiry: 'period' | 'date'
  days: number
  date: string
  endEvent: string
}

const blank: Draft = {
  name: '',
  display: true,
  inbox: true,
  format: 'slide-in',
  placement: '',
  title: '',
  text: '',
  image: '',
  imageAlt: '',
  button: '',
  url: '',
  include: '',
  exclude: '',
  device: 'all',
  trigger: 'load',
  priority: 'normal',
  expiry: 'period',
  days: 30,
  date: '2026-12-31',
  endEvent: '',
}

const offer: Draft = {
  ...blank,
  name: 'Cart offer, December',
  title: '{{ first_name }}, 20% off {{ last_course }}',
  text: 'Your course is still in the cart. Finish enrolling and save 20%.',
  button: 'Finish enrolling',
  url: 'https://brightpath.example/cart',
  exclude: '/cart*',
  expiry: 'date',
  endEvent: 'Order Completed',
}

export const scenarios: Record<Scenario, Draft> = {
  blank,
  offer,
  announcement: {
    ...blank,
    name: 'New course: Python for everyone',
    format: 'embedded',
    placement: 'courses-top',
    title: 'New course: Python for everyone',
    text: 'From your first script to a tool your team uses. Twelve lessons, start any time.',
    button: 'See the course',
    url: 'https://brightpath.example/courses/python',
    priority: 'low',
  },
  long: {
    ...offer,
    name: 'Offer with a long text',
    format: 'bar',
    text: 'Your course is still in the cart, and so is everything you picked with it: the workbook, the three live sessions with a mentor and the certificate. Finish enrolling before the end of the year and save 20% on all of it. The discount works with the installment plan too, and you can move your start date later for free.',
  },
}

export interface Person {
  key: string
  label: string
  values: Record<string, string>
}

export const people: Person[] = [
  {
    key: 'maya',
    label: 'Maya Chen',
    values: { first_name: 'Maya', last_course: 'SQL for analysts' },
  },
  { key: 'noname', label: 'No first name, no course', values: {} },
  {
    key: 'long',
    label: 'Long values',
    values: {
      first_name: 'Maximiliana-Alexandrina',
      last_course: 'Statistics and experiment design for product managers and marketers',
    },
  },
]

export const tags = ['first_name', 'last_course', 'city']

export interface Piece {
  text: string
  missing?: boolean
}

const TAG = /\{\{\s*([a-z_]+)\s*(?:\|\s*default:\s*"([^"]*)"\s*)?\}\}/g

export function render(source: string, person: Person): Piece[] {
  const out: Piece[] = []
  let at = 0
  for (const match of source.matchAll(TAG)) {
    out.push({ text: source.slice(at, match.index) })
    const name = match[1] ?? ''
    const value = person.values[name] ?? match[2]
    out.push(value ? { text: value } : { text: name, missing: true })
    at = match.index + match[0].length
  }
  out.push({ text: source.slice(at) })
  return out.filter((piece) => piece.text !== '')
}

// What the prototype pretends the site has told us so far.
export interface Site {
  // Some site of the Workspace has subscribed to the Inbox (ADR 0369).
  inboxSeen: boolean
  // Not decided anywhere yet: the SDK names the Placements it finds on a page.
  placements: string[]
}

export interface Check {
  key: string
  level: 'error' | 'warn'
  about: 'content' | 'display' | 'inbox' | 'end'
  text: string
}

export function checksOf(draft: Draft, site: Site): Check[] {
  const checks: Check[] = []
  const add = (level: Check['level'], about: Check['about'], key: string, text: string) =>
    checks.push({ key, level, about, text })
  if (!draft.display && !draft.inbox) {
    add(
      'error',
      'display',
      'nowhere',
      'Choose where people see it: on a page, in the Inbox, or both.',
    )
  }
  if (!draft.title.trim()) {
    add('error', 'content', 'title', 'Add a title.')
  }
  if (draft.button && !/^https?:\/\/[^/\s]/.test(draft.url)) {
    add('error', 'content', 'url', 'The button needs a link that starts with http:// or https://.')
  }
  const without = people.find((person) => Object.keys(person.values).length === 0)
  const empty = without
    ? [
        ...new Set(
          [...render(draft.title, without), ...render(draft.text, without)]
            .filter((p) => p.missing)
            .map((p) => p.text),
        ),
      ]
    : []
  if (empty.length > 0) {
    add(
      'warn',
      'content',
      'empty',
      `Contacts with no ${empty.join(' or ')} get a gap in the text. Add a default value.`,
    )
  }
  if (draft.display && draft.format === 'embedded') {
    if (!draft.placement.trim()) {
      add('error', 'display', 'placement', 'Name the Placement it goes into.')
    } else if (!site.placements.includes(draft.placement.trim())) {
      add(
        'warn',
        'display',
        'placement',
        `No page has shown a Placement named "${draft.placement.trim()}" yet. Without it, nobody sees the Display.`,
      )
    }
  }
  if (draft.display && draft.format === 'bar' && draft.text.length > 90) {
    add(
      'warn',
      'display',
      'bar',
      'A bar with this much text covers a large part of a phone screen.',
    )
  }
  const shown = draft.display && !checks.some(({ key }) => key === 'placement')
  if (draft.inbox && !site.inboxSeen) {
    add(
      'warn',
      'inbox',
      'inbox',
      shown
        ? 'No site has shown the Inbox yet. People will see the Display only.'
        : 'No site has shown the Inbox yet. Nobody will see this message.',
    )
  }
  return checks
}

export function endText(draft: Draft): string {
  const when = draft.expiry === 'date' ? `on ${draft.date}` : `${draft.days} days after it is sent`
  return draft.endEvent ? `${when}, or at ${draft.endEvent}` : when
}

export const formatLabel: Record<Format, string> = {
  popup: 'Popup',
  'slide-in': 'Slide-in',
  bar: 'Bar',
  embedded: 'Embedded',
}

export function placesText(draft: Draft): string {
  const places = [
    draft.display &&
      (draft.format === 'embedded'
        ? `Embedded in ${draft.placement || '(no Placement)'}`
        : formatLabel[draft.format]),
    draft.inbox && 'Inbox',
  ].filter(Boolean)
  return places.length > 0 ? places.join(' and ') : 'Nowhere yet'
}

export interface EditorProps {
  draft: Draft
  set: (change: Partial<Draft>) => void
  site: Site
}
