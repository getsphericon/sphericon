import { Button, Stack, Text, TextInput } from '@mantine/core'
import type { SelectProps } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { infiniteQueryOptions, useInfiniteQuery } from '@tanstack/react-query'
import type { InfiniteData, QueryKey } from '@tanstack/react-query'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { siteConnectionsSenderOptions } from '../../generated/site/sdk.gen.ts'
import type { ConnectionOptionsPage } from '../../generated/site/types.gen.ts'
import { zConnectionOptionsInput } from '../../generated/site/zod.gen.ts'

export function SenderResourceChoices({
  workspaceId,
  connectionId,
  dependencies,
  ready,
  value,
  label,
  description,
  render,
}: {
  workspaceId: string
  connectionId: string
  dependencies: Record<string, string>
  ready: boolean
  value: string
  label: string
  description: string | undefined
  render: (props: SelectProps) => ReactNode
}) {
  const { t } = useTranslation()
  const [search, setSearch] = useState('')
  const [term] = useDebouncedValue(search, 250)
  const enabled = Boolean(connectionId) && ready
  const queryOptions = infiniteQueryOptions<
    ConnectionOptionsPage,
    Error,
    InfiniteData<ConnectionOptionsPage>,
    QueryKey,
    string
  >({
    enabled,
    queryKey: ['provider-sender-options', workspaceId, connectionId, dependencies, term],
    initialPageParam: '',
    queryFn: async ({ pageParam, signal }): Promise<ConnectionOptionsPage> => {
      const { data } = await siteConnectionsSenderOptions({
        path: { workspaceId, id: connectionId },
        body: { dependencies, search: term, pageToken: pageParam },
        signal,
        throwOnError: true,
      })
      return data
    },
    retry: false,
    getNextPageParam: (page) => page.nextPageToken || undefined,
  })
  const query = useInfiniteQuery(queryOptions)
  const choices = new Map(
    query.data?.pages.flatMap((page) =>
      page.options.map((option) => [option.value, option] as const),
    ),
  )
  const failed = query.isError
  return (
    <Stack gap="xs">
      <TextInput
        label={t(($) => $.settings.connections.optionSearch)}
        value={search}
        maxLength={zConnectionOptionsInput.shape.search.unwrap().maxLength ?? undefined}
        disabled={!enabled}
        onChange={(event) => setSearch(event.currentTarget.value)}
      />
      {render({
        label,
        description,
        data: [...choices.values()],
        disabled: !enabled,
        required: true,
        allowDeselect: false,
        nothingFoundMessage: query.isFetching
          ? t(($) => $.settings.connections.optionLoading)
          : t(($) => $.settings.connections.optionEmpty),
        placeholder: value || undefined,
      })}
      {failed ? (
        <>
          <Text c="red" size="sm" role="alert">
            {t(($) => $.settings.connections.optionFailure)}
          </Text>
          <Button
            type="button"
            variant="default"
            size="compact-sm"
            onClick={() =>
              void (query.isFetchNextPageError ? query.fetchNextPage() : query.refetch())
            }
          >
            {t(($) => $.actions.retry)}
          </Button>
        </>
      ) : null}
      {query.hasNextPage && !query.isFetchNextPageError ? (
        <Button
          type="button"
          variant="default"
          size="compact-sm"
          loading={query.isFetchingNextPage}
          onClick={() => void query.fetchNextPage()}
        >
          {t(($) => $.settings.connections.optionMore)}
        </Button>
      ) : null}
    </Stack>
  )
}
