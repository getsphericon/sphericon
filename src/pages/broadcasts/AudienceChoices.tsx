import { Button, Stack, Text, TextInput } from '@mantine/core'
import type { ComboboxItem, SelectProps } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { useInfiniteQuery } from '@tanstack/react-query'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { SiteSegmentsList200 as SiteSegmentsListResponse } from '../../generated/site-orval/models.ts'
import { getSiteSegmentsListInfiniteQueryOptions } from '../../generated/site-orval/site-segments/site-segments.ts'
import { nextPageParam } from '../../utils/serverPage.ts'

interface SelectedSegment {
  id: string
  label: string
  available: boolean
}

function audienceOptions(selected: SelectedSegment | null, pages: SiteSegmentsListResponse[]) {
  const options = new Map<string, ComboboxItem>()
  if (selected) {
    options.set(selected.id, {
      value: selected.id,
      label: selected.label,
      disabled: !selected.available,
    })
  }
  for (const page of pages) {
    for (const segment of page.items) {
      // A page may still be cached after the exact read refuses access to the selected Segment.
      if (segment.id !== selected?.id && segment.archivedAt === null) {
        options.set(segment.id, { value: segment.id, label: segment.name })
      }
    }
  }
  return [...options.values()]
}

export function AudienceChoices({
  workspaceId,
  opened,
  selected,
  render,
}: {
  workspaceId: string
  opened: boolean
  selected: SelectedSegment | null
  render: (props: SelectProps) => ReactNode
}) {
  const { t } = useTranslation()
  const [search, setSearch] = useState('')
  const [term] = useDebouncedValue(search.trim(), 250)
  const searching = search.trim() !== term
  const suggestions = useInfiniteQuery({
    ...getSiteSegmentsListInfiniteQueryOptions(workspaceId, { ...(term && { search: term }) }),
    enabled: opened && !searching,
    initialPageParam: 1,
    getNextPageParam: nextPageParam,
    retry: false,
  })

  const canShowChoices = !searching && (!suggestions.isError || suggestions.isFetchNextPageError)
  const pages = canShowChoices ? (suggestions.data?.pages ?? []) : []
  const loading = searching || suggestions.isPending
  return (
    <Stack gap="xs">
      <TextInput
        type="search"
        label={t(($) => $.broadcasts.audience.search)}
        value={search}
        onChange={(event) => setSearch(event.currentTarget.value)}
        onKeyDown={(event) => {
          if (event.key === 'Enter') {
            event.preventDefault()
          }
        }}
      />
      {render({
        data: audienceOptions(selected, pages),
        searchValue: selected?.label ?? '',
        allowDeselect: false,
        nothingFoundMessage: loading
          ? t(($) => $.broadcasts.audience.loadingChoices)
          : t(($) => $.broadcasts.audience.noChoices),
      })}
      {!searching && suggestions.isError && (
        <>
          <Text c="red" size="sm" role="alert">
            {t(($) => $.broadcasts.audience.choicesFailed)}
          </Text>
          <Button
            variant="default"
            size="compact-sm"
            onClick={() =>
              void (suggestions.isFetchNextPageError
                ? suggestions.fetchNextPage()
                : suggestions.refetch())
            }
          >
            {t(($) => $.actions.retry)}
          </Button>
        </>
      )}
      {!searching && suggestions.hasNextPage && !suggestions.isError && (
        <Button
          variant="default"
          size="compact-sm"
          loading={suggestions.isFetchingNextPage}
          onClick={() => void suggestions.fetchNextPage()}
        >
          {t(($) => $.broadcasts.audience.more)}
        </Button>
      )}
    </Stack>
  )
}
