import { useDebouncedCallback } from '@mantine/hooks'
import { useState } from 'react'

import { draftAfterNavigation } from '../utils/tableSearch.ts'
import type { SentSearch } from '../utils/tableSearch.ts'

// useTableSearch is a grid's text search (DataGrid.GlobalFilter) over the route's search: the grid
// is typed faster than a navigation lands, so `value` is the text the field shows and `apply` gets
// it 300 ms after the last keystroke. `term` is the route's, which the field follows when it
// changes from outside (Back, a link, a Clear filter).
export function useTableSearch(
  term: string | undefined,
  apply: (term: string | undefined) => void,
) {
  const [draft, setDraft] = useState(term ?? '')
  const [seen, setSeen] = useState(term)
  const [sent, setSent] = useState<SentSearch>(null)
  if (seen !== term) {
    setSeen(term)
    setSent(null)
    setDraft(draftAfterNavigation(draft, term, sent))
  }
  // It applies what the field shows when it fires, so text the field dropped meanwhile (a Clear
  // filter, Back) is never applied.
  const applyDraft = useDebouncedCallback(() => {
    const next = draft.trim() || undefined
    if (next !== term) {
      setSent({ term: next })
      apply(next)
    }
  }, 300)
  const change = (text: string) => {
    setDraft(text)
    applyDraft()
  }
  const pending = draft.trim() !== (term?.trim() ?? '')
  return { value: draft, change, pending }
}
