import { JsonViewer } from '@mantine/code-highlight'
import { Stack, Switch, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { EventActionCell } from '../../components/EventActionName.tsx'
import { FilterTextInput } from '../../components/FilterInputs.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import {
  SiteTrackingCall as zSiteTrackingCall,
  SiteTrackingOutcome as zSiteTrackingOutcome,
} from '../../generated/site-orval/forms.ts'
import { getSiteLiveEventsListQueryOptions } from '../../generated/site-orval/live-events/live-events.ts'
import type { SiteTrackingAttempt } from '../../generated/site-orval/models.ts'
import { getSiteConnectionsCatalogQueryOptions } from '../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteEventSourcesListQueryOptions } from '../../generated/site-orval/site-event-sources/site-event-sources.ts'
import { Route } from '../../routes/workspaces/$workspaceId/live-events.tsx'
import { withPage } from '../../searchSchemas.ts'
import { liveEventsListParams } from '../../utils/listParams.ts'

export function LiveEventsPage() {
  const { t } = useTranslation()
  const { workspaceId } = Route.useParams()
  const search = Route.useSearch()
  const navigate = Route.useNavigate()
  const [live, setLive] = useState(true)
  const catalog = useQuery(getSiteConnectionsCatalogQueryOptions(workspaceId)).data
  const eventSources =
    catalog?.filter((entry) => entry.dataSource?.receiveEvents?.mode === 'forwarded') ?? []
  const { data: inputs = [] } = useQuery({
    ...getSiteEventSourcesListQueryOptions(workspaceId),
    enabled:
      Boolean(search.inputId) ||
      eventSources.some(({ providerId }) => providerId === search.source),
  })
  const sourceFilters = new Map(['browser', 'server', 'backfill'].map((value) => [value, value]))
  for (const entry of eventSources) {
    sourceFilters.set(entry.providerId, entry.displayName)
  }
  if (search.source && !sourceFilters.has(search.source)) {
    sourceFilters.set(search.source, search.source)
  }
  const inputFilters = inputs.map(({ inputId, inputName, platform }) => ({
    value: inputId,
    label: `${sourceFilters.get(platform) ?? platform} / ${inputName}`,
  }))
  const outcomeLabels: Partial<Record<SiteTrackingAttempt['outcome'], string>> = {
    testParsed: t(($) => $.liveEvents.testParsed),
    testIgnored: t(($) => $.liveEvents.testIgnored),
    testRejected: t(($) => $.liveEvents.testRejected),
  }
  const outcomeLabel = (outcome: SiteTrackingAttempt['outcome']) =>
    outcomeLabels[outcome] ?? outcome
  const update = (values: Partial<typeof search>) =>
    void navigate({ search: (prev) => ({ ...prev, page: 1, ...values }), replace: true })
  return (
    <PagedTable
      // Live mode is the query's refetch interval.
      options={{
        ...getSiteLiveEventsListQueryOptions(workspaceId, liveEventsListParams(search)),
        refetchInterval: live ? 5000 : false,
        refetchOnWindowFocus: live,
      }}
      onPageChange={(next) => void navigate({ search: withPage(next) })}
      search={search}
      loadErrorTitle={t(($) => $.liveEvents.error)}
      collection={t(($) => $.liveEvents.title)}
      pageHeader={{
        description: 'liveEvents',
        toolbar: (
          <>
            <DataGrid.SelectFilter
              column="source"
              multiple={false}
              data={Array.from(sourceFilters, ([value, label]) => ({ value, label }))}
            />
            {inputFilters.length > 0 && (
              <DataGrid.SelectFilter column="inputId" multiple={false} data={inputFilters} />
            )}
            <DataGrid.SelectFilter
              column="call"
              multiple={false}
              data={zSiteTrackingCall.options}
            />
            <DataGrid.SelectFilter
              column="outcome"
              multiple={false}
              data={zSiteTrackingOutcome.options.map((value) => ({
                value,
                label: outcomeLabel(value),
              }))}
            />
            <FilterTextInput
              size="grid-toolbar"
              placeholder={t(($) => $.activity.action)}
              value={search.action ?? ''}
              onChange={(e) => update({ action: e.currentTarget.value || undefined })}
            />
            <FilterTextInput
              size="grid-toolbar"
              w={200}
              placeholder={t(($) => $.liveEvents.identifier)}
              value={search.identifier ?? ''}
              onChange={(e) => update({ identifier: e.currentTarget.value || undefined })}
            />
          </>
        ),
      }}
      switches={
        <Switch
          label={t(($) => $.activity.live)}
          checked={live}
          onChange={(e) => setLive(e.currentTarget.checked)}
        />
      }
      empty={{ title: t(($) => $.liveEvents.empty) }}
      // The identifier is filtered by the toolbar's field, not shown as a column.
      columnVisibility={{ identifier: false, inputId: false }}
      rowClick={{ expand: { content: (record) => <TrackingDetails record={record} /> } }}
      columns={[
        {
          accessorKey: 'receivedAt',
          header: t(($) => $.activity.time),
          cell: ({ row: { original: record } }) => <RelativeTime value={record.receivedAt} />,
        },
        {
          accessorKey: 'source',
          header: t(($) => $.liveEvents.source),
          cell: ({ row: { original: record } }) =>
            sourceFilters.get(record.source) ?? record.source,
          filterFn: selectFilterFn,
        },
        {
          accessorKey: 'call',
          header: t(($) => $.liveEvents.call),
          filterFn: selectFilterFn,
        },
        {
          accessorKey: 'action',
          header: t(($) => $.activity.action),
          filterFn: selectFilterFn,
          // Only an Event has an action: any other call has none to show.
          cell: ({ row: { original: record } }) =>
            record.call === 'event' ? <EventActionCell action={record.action} /> : null,
        },
        {
          accessorKey: 'outcome',
          header: t(($) => $.liveEvents.outcome),
          cell: ({ row: { original: record } }) => outcomeLabel(record.outcome),
          filterFn: selectFilterFn,
        },
        { accessorKey: 'reason', header: t(($) => $.liveEvents.reason) },
        { accessorKey: 'inputId', header: t(($) => $.liveEvents.input), filterFn: selectFilterFn },
        { id: 'identifier', accessorFn: () => undefined, filterFn: selectFilterFn },
      ]}
    />
  )
}

function TrackingDetails({ record }: { record: SiteTrackingAttempt }) {
  const { t } = useTranslation()
  return (
    <Stack p="sm">
      <Text>
        {t(($) => $.liveEvents.request)} {record.requestId}
      </Text>
      {record.call === 'identify' && (
        <Text>
          {t(($) => $.liveEvents.token)}{' '}
          {record.identityTokenPresent
            ? record.identityVerification
            : t(($) => $.liveEvents.absent)}
        </Text>
      )}
      {record.payload && (
        <>
          <Text>{t(($) => $.liveEvents.payload)}</Text>
          <JsonViewer value={record.payload} withChevrons />
        </>
      )}
    </Stack>
  )
}
