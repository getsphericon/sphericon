import { Button, TextInput } from '@mantine/core'
import { useDebouncedCallback } from '@mantine/hooks'
import { IconSearch } from '@tabler/icons-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

export function useTableSearch(
  value: string | undefined,
  label: string,
  apply: (value: string | undefined) => void,
) {
  const { t } = useTranslation()
  const [draft, setDraft] = useState(value ?? '')
  const [previous, setPrevious] = useState(value)
  if (previous !== value) {
    setPrevious(value)
    if (draft.trim() !== (value ?? '')) {
      setDraft(value ?? '')
    }
  }
  const debounce = useDebouncedCallback((input: string) => apply(input.trim() || undefined), 300)
  const onClearDraft = () => {
    debounce.cancel()
    setDraft('')
  }
  const search = (
    <TextInput
      size="xs"
      w={168}
      leftSection={<IconSearch size={16} />}
      placeholder={label}
      aria-label={label}
      value={draft}
      onChange={(event) => {
        setDraft(event.currentTarget.value)
        debounce(event.currentTarget.value)
      }}
    />
  )
  const empty = {
    title: t(($) => $.table.noSearchResults),
    action: (
      <Button
        variant="default"
        onClick={() => {
          onClearDraft()
          apply(undefined)
        }}
      >
        {t(($) => $.table.clearFilter)}
      </Button>
    ),
  }
  return { header: { draft, onClearDraft, search }, empty }
}
