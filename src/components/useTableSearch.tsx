import { Button } from '@mantine/core'
import { useDebouncedCallback } from '@mantine/hooks'
import { IconSearch } from '@tabler/icons-react'
import { useState } from 'react'
import type { ChangeEvent } from 'react'
import { useTranslation } from 'react-i18next'

import { draftAfterNavigation } from '../utils/tableSearch.ts'
import type { SentSearch } from '../utils/tableSearch.ts'
import { FilterTextInput } from './FilterInputs.tsx'

// useTableSearch is a list's text search: the input's text goes to the route's search 300 ms after
// the last keystroke (`apply`, which also starts again from the first page). `value` is the
// route's term, which the input follows when it changes from outside (Back, a link, a Clear
// filter). The text typed but not yet applied (`header.draft`) goes to the filter reset with
// `header.onClearDraft`, so the reset clears it too (docs/standards/ui.md, "Lists and tables").
// `search` is the input; a list that lays its field out itself spreads `field` over its own.
export function useTableSearch(
  value: string | undefined,
  label: string,
  apply: (value: string | undefined) => void,
) {
  const { t } = useTranslation()
  const [draft, setDraft] = useState(value ?? '')
  const [seen, setSeen] = useState(value)
  const [sent, setSent] = useState<SentSearch>(null)
  if (seen !== value) {
    setSeen(value)
    setSent(null)
    setDraft(draftAfterNavigation(draft, value, sent))
  }
  // It applies what the input shows when it fires, so text the input dropped meanwhile (a reset,
  // Back) is never applied.
  const applyDraft = useDebouncedCallback(() => {
    const term = draft.trim() || undefined
    if (term !== value) {
      setSent({ term })
      apply(term)
    }
  }, 300)
  const onClearDraft = () => setDraft('')
  // Empties the input and takes its term out of the route.
  const clear = () => {
    setDraft('')
    if (value !== undefined) {
      apply(undefined)
    }
  }
  const field = {
    value: draft,
    onChange: (event: ChangeEvent<HTMLInputElement>) => {
      setDraft(event.currentTarget.value)
      applyDraft()
    },
  }
  const search = (
    <FilterTextInput leftSection={<IconSearch size={16} />} placeholder={label} {...field} />
  )
  const empty = {
    title: t(($) => $.table.noSearchResults),
    action: (
      <Button variant="default" onClick={clear}>
        {t(($) => $.table.clearFilter)}
      </Button>
    ),
  }
  return { header: { draft, onClearDraft, search }, field, clear, empty }
}
