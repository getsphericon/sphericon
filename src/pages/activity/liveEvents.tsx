import { Button, EmptyState, Group, Stack, Switch, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { useQuery } from '@tanstack/react-query'
import { functionalUpdate } from '@tanstack/react-table'
import type { PaginationState } from '@tanstack/react-table'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { CodeBlock } from '../../components/CodeBlock.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { EventActionCell } from '../../components/EventActionName.tsx'
import { FilterTextInput } from '../../components/FilterInputs.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { siteLiveEventsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteTrackingAttempt } from '../../generated/site/types.gen.ts'
import { zSiteTrackingSource, zSiteTrackingOutcome } from '../../generated/site/zod.gen.ts'
import { Route } from '../../routes/workspaces/$workspaceId/live-events.tsx'
import { columnFilters, filterValues } from '../../utils/columnFilters.ts'

export function LiveEventsPage() {
  const { t } = useTranslation()
  const { workspaceId } = Route.useParams()
  const filters = Route.useSearch()
  const navigate = Route.useNavigate()
  const [live, setLive] = useState(true)
  const update = (values: Partial<typeof filters>) =>
    void navigate({ search: (prev) => ({ ...prev, page: 1, ...values }), replace: true })
  const result = useQuery({
    ...listOptions(workspaceId, filters),
    refetchInterval: live ? 5000 : false,
    refetchOnWindowFocus: live,
  })
  const { items = [], totalItems = 0, pageSize = 1 } = result.data ?? {}
  const filtered = Boolean(
    filters.source || filters.outcome || filters.action || filters.identifier,
  )
  const pagination: PaginationState = { pageIndex: filters.page - 1, pageSize }
  const selected = columnFilters({ source: filters.source, outcome: filters.outcome })
  return (
    <Stack flex={1}>
      <PageHeader title={t(($) => $.liveEvents.title)} />
      {result.isError && (
        <ApiErrorAlert title={t(($) => $.liveEvents.error)} error={result.error} />
      )}
      <DataTable<SiteTrackingAttempt>
        striped
        data={items}
        getRowId={(record) => record.id}
        loading={result.isFetching}
        loadingVariant="bar"
        options={{
          manualPagination: true,
          pagination,
          rowCount: totalItems,
          onPaginationChange: (next) =>
            update({ page: functionalUpdate(next, pagination).pageIndex + 1 }),
          manualFiltering: true,
          columnFilters: selected,
          onColumnFiltersChange: (next) => {
            const { source, outcome } = filterValues(functionalUpdate(next, selected))
            update({
              source: zSiteTrackingSource.optional().catch(undefined).parse(source),
              outcome: zSiteTrackingOutcome.optional().catch(undefined).parse(outcome),
            })
          },
        }}
        columns={[
          {
            accessorKey: 'receivedAt',
            header: t(($) => $.activity.time),
            cell: ({ row: { original: record } }) => <RelativeTime value={record.receivedAt} />,
          },
          {
            accessorKey: 'source',
            header: t(($) => $.liveEvents.source),
            filterFn: selectFilterFn,
          },
          {
            accessorKey: 'action',
            header: t(($) => $.activity.action),
            cell: ({ row: { original: record } }) => <EventActionCell action={record.action} />,
          },
          {
            accessorKey: 'outcome',
            header: t(($) => $.liveEvents.outcome),
            filterFn: selectFilterFn,
          },
          { accessorKey: 'reason', header: t(($) => $.liveEvents.reason) },
        ]}
        rowClick={{ expand: { content: (record) => <TrackingDetails record={record} /> } }}
        emptyState={
          <EmptyState
            title={filtered ? t(($) => $.activity.noMatches) : t(($) => $.liveEvents.empty)}
          >
            {filtered && (
              <EmptyState.Actions>
                <Button
                  variant="default"
                  onClick={() => void navigate({ search: {}, replace: true })}
                >
                  {t(($) => $.table.clearFilter)}
                </Button>
              </EmptyState.Actions>
            )}
          </EmptyState>
        }
      >
        {/* The grid places its toolbar by the element's type, so it is a child of its own. */}
        <DataGrid.Toolbar>
          <Group gap="xs" w="100%">
            <DataGrid.SelectFilter
              column="source"
              multiple={false}
              data={zSiteTrackingSource.options}
            />
            <DataGrid.SelectFilter
              column="outcome"
              multiple={false}
              data={zSiteTrackingOutcome.options}
            />
            <FilterTextInput
              size="grid-toolbar"
              placeholder={t(($) => $.activity.action)}
              value={filters.action ?? ''}
              onChange={(e) => update({ action: e.currentTarget.value || undefined })}
            />
            <FilterTextInput
              size="grid-toolbar"
              w={200}
              placeholder={t(($) => $.liveEvents.identifier)}
              value={filters.identifier ?? ''}
              onChange={(e) => update({ identifier: e.currentTarget.value || undefined })}
            />
            <Switch
              label={t(($) => $.activity.live)}
              checked={live}
              onChange={(e) => setLive(e.currentTarget.checked)}
            />
          </Group>
        </DataGrid.Toolbar>
        <DataGrid.Footer withPageSize={false} />
      </DataTable>
    </Stack>
  )
}

function TrackingDetails({ record }: { record: SiteTrackingAttempt }) {
  const { t } = useTranslation()
  return (
    <Stack p="sm">
      <Text>
        {t(($) => $.liveEvents.request)} {record.requestId}
      </Text>
      {record.action === 'Identify' && (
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
          <CodeBlock>{JSON.stringify(record.payload, null, 2)}</CodeBlock>
        </>
      )}
    </Stack>
  )
}

function listOptions(workspaceId: string, filters: ReturnType<typeof Route.useSearch>) {
  return siteLiveEventsListOptions({
    path: { workspaceId },
    query: {
      page: filters.page,
      ...(filters.action && { action: filters.action }),
      ...(filters.identifier && { identifier: filters.identifier }),
      ...(filters.source && { source: filters.source }),
      ...(filters.outcome && { outcome: filters.outcome }),
    },
  })
}
