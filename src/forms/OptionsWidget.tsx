import { Button, Select, Stack, Text, TextInput } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import type { WidgetProps } from '@rjsf/utils'
import { infiniteQueryOptions, useInfiniteQuery } from '@tanstack/react-query'
import type { InfiniteData, QueryKey } from '@tanstack/react-query'
import { pick } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import {
  siteConnectionsPreviewSenderOptions,
  siteConnectionsSenderOptions,
} from '../generated/site/sdk.gen.ts'
import type { ConnectionOptionsPage } from '../generated/site/types.gen.ts'
import { zConnectionOptionsInput } from '../generated/site/zod.gen.ts'
import { optionsOf } from './schemaForm.ts'
import type { Values } from './schemaForm.ts'

// What `SchemaField` gives a widget through RJSF's `formContext`: the Connection whose options are
// listed, and the values of the object the form holds, which the options depend on.
export interface OptionsContext {
  workspaceId: string
  connectionId: string
  access?: Access | undefined
  values: Values
}

// The access of an account that is not saved yet: the options are looked up with it and nothing is
// stored (Add account's second step).
interface Access {
  providerId: string
  authorization: Values
}

// Whose access the options are listed with: a saved Connection's, or an unsaved account's.
export type OptionsSource =
  | { workspaceId: string; connectionId: string }
  | { workspaceId: string; access: Access }

const optionsContext = z.object({
  workspaceId: z.string(),
  connectionId: z.string(),
  access: z
    .object({ providerId: z.string(), authorization: z.record(z.string(), z.string()) })
    .optional(),
  values: z.record(z.string(), z.string()),
})

// Set by SchemaField for every form that registers this widget.
function contextOf(formContext: unknown): OptionsContext {
  return optionsContext.parse(formContext)
}

// OptionsWidget is the field of an `x-options` property: a searchable, paged list of the values the
// Provider offers for the saved Connection, keyed by the values of the fields in `dependsOn`.
// Own widget because RJSF has no pattern for options loaded from a server; it draws its own label
// and description (RJSF's plan for a widget under a key of ours), and RJSF draws its errors.
export function OptionsWidget(props: WidgetProps) {
  const context = contextOf(props.registry.formContext)
  const { dependsOn, source } = optionsOf(props.schema) ?? { dependsOn: [], source: '' }
  const dependencies = pick(context.values, dependsOn)
  // Another list starts with no search typed.
  return (
    <Options
      key={JSON.stringify([context.connectionId, context.access, dependencies])}
      {...props}
      {...{ context, dependsOn, source, dependencies }}
    />
  )
}

interface OptionsProps extends WidgetProps {
  context: OptionsContext
  dependsOn: string[]
  source: string
  dependencies: Values
}

function Options({
  context: { workspaceId, connectionId, access },
  dependsOn,
  source,
  dependencies,
  schema,
  label,
  required,
  value,
  id,
  onChange,
}: OptionsProps) {
  const { t } = useTranslation()
  const ready = dependsOn.every((name) => Boolean(dependencies[name]?.trim()))
  const [search, setSearch] = useState('')
  const [term] = useDebouncedValue(search, 250)
  const enabled = (connectionId !== '' || access !== undefined) && ready
  const selected = typeof value === 'string' ? value : ''
  const query = useInfiniteQuery(
    infiniteQueryOptions<
      ConnectionOptionsPage,
      Error,
      InfiniteData<ConnectionOptionsPage>,
      QueryKey,
      string
    >({
      enabled,
      queryKey: [
        'provider-sender-options',
        workspaceId,
        connectionId,
        access,
        source,
        dependencies,
        term,
      ],
      initialPageParam: '',
      queryFn: async ({ pageParam, signal }): Promise<ConnectionOptionsPage> => {
        const lookup = { dependencies, search: term, pageToken: pageParam }
        if (access) {
          const { data } = await siteConnectionsPreviewSenderOptions({
            path: { workspaceId },
            body: { providerId: access.providerId, authorization: access.authorization, lookup },
            signal,
            throwOnError: true,
          })
          return data
        }
        const { data } = await siteConnectionsSenderOptions({
          path: { workspaceId, id: connectionId },
          body: lookup,
          signal,
          throwOnError: true,
        })
        return data
      },
      retry: false,
      getNextPageParam: (page) => page.nextPageToken || undefined,
    }),
  )
  const choices = new Map(
    query.data?.pages.flatMap((page) =>
      page.options.map((option) => [option.value, option] as const),
    ),
  )
  const data = [...choices.values()]
  if (selected && !choices.has(selected)) {
    // The saved choice stays shown while the list does not hold it (a search, another page).
    data.unshift({ value: selected, label: selected })
  }
  return (
    <Stack gap="xs">
      <TextInput
        label={t(($) => $.settings.connections.optionSearch)}
        value={search}
        maxLength={zConnectionOptionsInput.shape.search.unwrap().maxLength ?? undefined}
        disabled={!enabled}
        onChange={(event) => setSearch(event.currentTarget.value)}
      />
      <Select
        id={id}
        label={label}
        description={schema.description}
        required={required ?? false}
        data={data}
        value={selected || null}
        disabled={!enabled}
        allowDeselect={false}
        searchable={false}
        nothingFoundMessage={
          query.isFetching
            ? t(($) => $.settings.connections.optionLoading)
            : t(($) => $.settings.connections.optionEmpty)
        }
        onChange={(next) => onChange(next ?? undefined)}
      />
      {query.isError ? (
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
