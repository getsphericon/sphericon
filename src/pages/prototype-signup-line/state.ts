// PROTOTYPE, throwaway: the state of sphericon#4065 in memory. Nothing is sent to the server.
import { useState } from 'react'

export type Kind = 'required acceptance' | 'optional consent' | 'notice'
export interface Version {
  number: number
  line: string
  at: string
  by: string
}
export interface Item {
  key: string
  name: string
  kind: Kind
  draft: string
  versions: Version[]
}
export interface ConsentRecord {
  id: number
  key: string
  version: number
  decision: 'accepted' | 'declined' | 'withdrawn' | 'shown'
  source: string
}

const BY = 'staff@example.com'

const ITEMS: Item[] = [
  {
    key: 'terms',
    name: 'Terms',
    kind: 'required acceptance',
    draft: 'I agree to the [Terms of service](https://example.com/terms/2026-12-27)',
    versions: [
      {
        number: 1,
        line: 'I agree to the [Terms of service](https://example.com/terms/2026-12-27)',
        at: '27 Dec 2026',
        by: BY,
      },
    ],
  },
  {
    key: 'personal-data',
    name: 'Personal data',
    kind: 'optional consent',
    draft:
      'I consent to the [processing of my data](https://example.com/consent/2026-12-27) and its [transfer abroad](https://example.com/transfer/2026-12-27)',
    versions: [
      {
        number: 1,
        line: 'I consent to the [processing of my data](https://example.com/consent/2026-10-01)',
        at: '1 Oct 2026',
        by: BY,
      },
      {
        number: 2,
        line: 'I consent to the [processing of my data](https://example.com/consent/2026-12-27) and its [transfer abroad](https://example.com/transfer/2026-12-27)',
        at: '27 Dec 2026',
        by: BY,
      },
    ],
  },
  {
    key: 'news',
    name: 'Newsletter',
    kind: 'optional consent',
    draft: '',
    versions: [],
  },
  {
    key: 'company',
    name: 'Company details',
    kind: 'notice',
    draft: 'About the company: [details](https://example.com/company)',
    versions: [
      {
        number: 1,
        line: 'About the company: [details](https://example.com/company)',
        at: '1 Oct 2026',
        by: BY,
      },
    ],
  },
]

// Anna signed up in October, when personal-data was at version 1.
const RECORDS: ConsentRecord[] = [
  { id: 1, key: 'personal-data', version: 1, decision: 'accepted', source: 'sign-up form' },
  { id: 2, key: 'company', version: 1, decision: 'shown', source: 'sign-up form' },
]

export const MAX_LINE = 1000
const LINK = /\[([^[\]]+)\]\(([^()\s]*)\)/g

export interface Segment {
  text: string
  href?: string
}

export function segments(line: string): Segment[] {
  const found: Segment[] = []
  let last = 0
  for (const match of line.matchAll(LINK)) {
    if (match.index > last) {
      found.push({ text: line.slice(last, match.index) })
    }
    found.push({ text: match[1] ?? '', href: match[2] ?? '' })
    last = match.index + match[0].length
  }
  if (last < line.length) {
    found.push({ text: line.slice(last) })
  }
  return found
}

// What the server would refuse. A rough check, enough to feel the rule.
export function refusal(line: string): string | null {
  if (line.trim() === '') {
    return 'Write the line first'
  }
  if (line.length > MAX_LINE) {
    return `At most ${MAX_LINE} characters, addresses included`
  }
  if (line.includes('\n')) {
    return 'One line only: remove the line break'
  }
  for (const segment of segments(line)) {
    if (segment.href !== undefined && !/^https:\/\/[^/\s]+/.test(segment.href)) {
      return `"${segment.text}" must link to an https:// address`
    }
    if (segment.href === undefined && /[*_`<>[\]#]/.test(segment.text)) {
      return 'Only text and [links](https://…) are allowed'
    }
  }
  return null
}

export function currentOf(item: Item): Version | undefined {
  return item.versions.at(-1)
}

export function useSignupLines() {
  const [items, setItems] = useState(ITEMS)
  const [records, setRecords] = useState(RECORDS)
  const change = (key: string, update: (item: Item) => Item) =>
    setItems((all) => all.map((item) => (item.key === key ? update(item) : item)))

  return {
    items,
    records,
    saveDraft: (key: string, draft: string) => change(key, (item) => ({ ...item, draft })),
    rename: (key: string, name: string) => change(key, (item) => ({ ...item, name })),
    publish: (key: string, line: string) =>
      change(key, (item) => ({
        ...item,
        draft: line.trim(),
        versions: [
          ...item.versions,
          { number: item.versions.length + 1, line: line.trim(), at: 'just now', by: BY },
        ],
      })),
    record: (added: Omit<ConsentRecord, 'id'>) =>
      setRecords((all) => [...all, { ...added, id: all.length + 1 }]),
  }
}

export type Store = ReturnType<typeof useSignupLines>
