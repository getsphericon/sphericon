import { Button, Select, Stack, Text, TextInput } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import type { WidgetProps } from '@rjsf/utils'
import { infiniteQueryOptions, useInfiniteQuery } from '@tanstack/react-query'
import { pick } from 'es-toolkit'
import { useId, useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import {
  ConnectionAuthorizationInput as zConnectionAuthorizationInput,
  ConnectionOptionsInput as zConnectionOptionsInput,
  IntegrationChannel as zIntegrationChannel,
} from '../generated/site-orval/forms.ts'
import type { ConnectionOptionsPage, IntegrationChannel } from '../generated/site-orval/models.ts'
import {
  siteConnectionsPreviewAccountOptions,
  siteConnectionsPreviewSenderOptions,
  siteConnectionsSenderOptions,
} from '../generated/site-orval/site-connections/site-connections.ts'
import { optionsOf } from './schemaForm.ts'
import type { Settings, Values } from './schemaForm.ts'

// What `SchemaForm` gives a widget through RJSF's `formContext`: the Connection whose options are
// listed, and the values of the object the form holds, which the options depend on.
export interface OptionsContext {
  workspaceId: string
  channel?: IntegrationChannel | undefined
  connectionId: string
  access?: Access | undefined
  values: Values
}

// The access of an account that is not saved yet: the options are looked up with it and nothing is
// stored (Add account's second step).
interface Access {
  providerId: string
  authorization: Settings
}

// Whose access the options are listed with: a saved Connection's, or an unsaved account's.
export type OptionsSource = { workspaceId: string } & (
  | { channel: IntegrationChannel; connectionId: string }
  | { channel?: IntegrationChannel; access: Access }
)

const optionsContext = z.object({
  workspaceId: z.string(),
  channel: zIntegrationChannel.optional(),
  connectionId: z.string(),
  access: z
    .object({ providerId: z.string(), authorization: zConnectionAuthorizationInput })
    .optional(),
  values: z.record(z.string(), z.string()),
})

// Set by SchemaForm for every form that registers this widget.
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
  const field = z.string().parse(props.options['optionField'])
  // Another list starts with no search typed.
  return (
    <Options
      key={JSON.stringify([
        context.workspaceId,
        context.channel,
        context.connectionId,
        context.access,
        field,
        source,
        dependencies,
      ])}
      {...props}
      {...{ context, dependsOn, field, dependencies }}
    />
  )
}

interface OptionsProps extends WidgetProps {
  context: OptionsContext
  dependsOn: string[]
  field: string
  dependencies: Values
}

function Options({
  context: { workspaceId, channel, connectionId, access },
  dependsOn,
  field,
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
  // Each mounted list starts on page one, including when returning to a dependency value.
  const listId = useId()
  const enabled = (access !== undefined || (channel !== undefined && connectionId !== '')) && ready
  const searching = term !== search
  const selected = typeof value === 'string' ? value : ''
  // Access and dependencies change the component key. The resulting listId partitions
  // queries without putting preview credentials in the query cache key.
  // oxlint-disable-next-line @tanstack/query/exhaustive-deps
  const options = infiniteQueryOptions({
    enabled,
    queryKey: ['provider-sender-options', listId, term],
    initialPageParam: '',
    queryFn: async ({ pageParam, signal }): Promise<ConnectionOptionsPage> => {
      const lookup = { field, dependencies, search: term, pageToken: pageParam }
      if (access && !channel) {
        return siteConnectionsPreviewAccountOptions(
          workspaceId,
          { providerId: access.providerId, authorization: access.authorization, lookup },
          { signal },
        )
      }
      if (!channel) {
        throw new Error('Sender options require a Channel')
      }
      if (access) {
        return siteConnectionsPreviewSenderOptions(
          workspaceId,
          {
            providerId: access.providerId,
            authorization: access.authorization,
            lookup: { ...lookup, channel },
          },
          { signal },
        )
      }
      return siteConnectionsSenderOptions(
        workspaceId,
        connectionId,
        { ...lookup, channel },
        { signal },
      )
    },
    retry: false,
    getNextPageParam: (page) => page.nextPageToken || undefined,
  })
  const query = useInfiniteQuery(options)
  const choices = new Map(
    query.data?.pages.flatMap((page) =>
      page.options.map((option) => [option.value, option] as const),
    ),
  )
  const data = searching ? [] : [...choices.values()]
  if (selected && (searching || !choices.has(selected))) {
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
          searching || query.isFetching
            ? t(($) => $.settings.connections.optionLoading)
            : t(($) => $.settings.connections.optionEmpty)
        }
        onChange={(next) => onChange(next ?? undefined)}
      />
      {!searching && query.isError ? (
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
      {!searching && query.hasNextPage && !query.isFetchNextPageError ? (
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
