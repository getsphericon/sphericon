import { Button, EmptyState, Badge, Group, Stack, Switch, Tooltip } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { IconUser } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { functionalUpdate } from '@tanstack/react-table'
import type { PaginationState } from '@tanstack/react-table'
import { pickBy } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { EventRowDetails } from '../../components/EventRowDetails.tsx'
import { EventSummary } from '../../components/EventSummary.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { ActiveTableFilters, RouteFilterReset } from '../../components/TableFilters.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import {
  siteAutomationsGetOptions,
  siteBroadcastsGetOptions,
  siteEventsActionsOptions,
  siteEventsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteEventResource } from '../../generated/site/types.gen.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { Route as contactRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/events.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { withPage } from '../../searchSchemas.ts'
import { columnFilters, filterValues } from '../../utils/columnFilters.ts'

const PAGE_SIZE = 25
const LIVE_REFETCH_MS = 5000

// The feed's filters, the URL's: an action, a Broadcast and an Automation, any of them together.
// The action is the grid's filter chip; a send's is an active filter its pill removes, named by
// the send, read by its id; the id stands in while it loads or when the Workspace no longer has it.
function useFeedFilters() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { action = '', broadcastId = '', automationId = '' } = activityRoute.useSearch()
  const navigate = activityRoute.useNavigate()
  const broadcastName = useQuery({
    ...siteBroadcastsGetOptions({ path: { workspaceId, id: broadcastId } }),
    enabled: broadcastId !== '',
  }).data?.name
  const automationName = useQuery({
    ...siteAutomationsGetOptions({ path: { workspaceId, id: automationId } }),
    enabled: automationId !== '',
  }).data?.name
  const values = { action, broadcastId, automationId }
  const named = [
    {
      key: 'broadcastId',
      label: t(($) => $.activity.broadcast),
      value: broadcastName ?? broadcastId,
    },
    {
      key: 'automationId',
      label: t(($) => $.activity.automation),
      value: automationName ?? automationId,
    },
  ] as const
  const filters = named
    .filter(({ key }) => values[key] !== '')
    .map(({ key, label, value }) => ({
      key,
      label: t(($) => $.table.activeFilter, { label, value }),
      onRemove: () =>
        void navigate({
          search: (prev) => ({ ...prev, [key]: undefined, page: 1 }),
          replace: true,
        }),
    }))
  return { action, query: pickBy(values, (value) => value !== ''), filters }
}

// ActivityPage is a read-only feed of the workspace's tracking events, most
// recent first. Live mode polls so newly tracked events surface without a
// manual reload — the primary way to verify that tracking works.
export function ActivityPage() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const [live, setLive] = useState(true)
  const labelOf = useEventActionLabel()
  // The page is the URL's, as the filters are; another filter starts on its first page.
  const { page } = activityRoute.useSearch()
  const { action, query, filters } = useFeedFilters()
  const filtered = filters.length > 0
  const navigate = activityRoute.useNavigate()
  const applyAction = (next: string | null) =>
    void navigate({
      search: (prev) => ({ ...prev, action: next ?? undefined, page: 1 }),
      replace: true,
    })
  // The actions the Workspace has recorded, a System event by its name; the URL's own stays
  // shown while the list loads or when it names an action not recorded.
  const actionsQuery = useQuery(siteEventsActionsOptions({ path: { workspaceId } }))
  const actionNames = actionsQuery.data?.actions ?? []
  const actionOptions = (
    action && !actionNames.includes(action) ? [action, ...actionNames] : actionNames
  ).map((name) => ({ value: name, label: labelOf(name) }))
  const setPage = (next: number) =>
    void navigate({
      search: withPage(next),
    })

  const listOptions = siteEventsListOptions({
    path: { workspaceId },
    query: {
      page,
      pageSize: PAGE_SIZE,
      ...query,
    },
  })
  const eventsQuery = useQuery({
    ...listOptions,
    refetchInterval: live ? LIVE_REFETCH_MS : false,
  })

  const { items: records, totalItems } = eventsQuery.data ?? { items: [], totalItems: 0 }

  const pagination: PaginationState = { pageIndex: page - 1, pageSize: PAGE_SIZE }
  const actionFilters = columnFilters({ action: action || undefined })

  return (
    <Stack flex={1}>
      <PageHeader title={t(($) => $.activity.title)} />

      {eventsQuery.isError ? (
        <ApiErrorAlert error={eventsQuery.error} title={t(($) => $.activity.loadErrorTitle)} />
      ) : null}

      {eventsQuery.isLoading ? (
        <TableSkeleton />
      ) : (
        <DataTable<SiteEventResource>
          striped
          // An Event's summary is a sentence with its links: it wraps rather than being cut off.
          textOverflow="wrap"
          data={records}
          getRowId={(record) => record.id}
          loading={eventsQuery.isFetching}
          loadingVariant="bar"
          options={{
            manualPagination: true,
            pagination,
            rowCount: totalItems,
            onPaginationChange: (update) =>
              setPage(functionalUpdate(update, pagination).pageIndex + 1),
            manualFiltering: true,
            columnFilters: actionFilters,
            onColumnFiltersChange: (update) => {
              const next = filterValues(functionalUpdate(update, actionFilters)).action
              applyAction(typeof next === 'string' && next !== '' ? next : null)
            },
          }}
          columns={[
            {
              accessorKey: 'createdAt',
              header: t(($) => $.activity.time),
              cell: ({ row: { original: record } }) => <RelativeTime value={record.createdAt} />,
            },
            {
              accessorKey: 'action',
              header: t(($) => $.activity.action),
              filterFn: selectFilterFn,
              cell: ({ row: { original: record } }) => (
                <Group gap="xs">
                  <EventSummary workspaceId={workspaceId} event={record} />
                  {record.properties?.captured === true ? (
                    <Badge color="gray" variant="outline">
                      {t(($) => $.activity.captured)}
                    </Badge>
                  ) : null}
                </Group>
              ),
            },
            {
              id: 'subject',
              header: t(($) => $.activity.subject),
              cell: ({ row: { original: record } }) => record.email ?? record.subjectId,
            },
            {
              id: 'contact',
              header: '',
              size: 48,
              meta: { align: 'end' },
              cell: ({ row: { original: record } }) =>
                record.contactId ? (
                  <Tooltip label={t(($) => $.activity.openContact)}>
                    <AnchorLink
                      to={contactRoute.to}
                      params={{ workspaceId, contactId: record.contactId }}
                      display="inline-flex"
                      p={4}
                      aria-label={t(($) => $.activity.openContact)}
                    >
                      <IconUser size={18} />
                    </AnchorLink>
                  </Tooltip>
                ) : null,
            },
          ]}
          rowClick={{
            expand: { content: (record) => <EventRowDetails record={record} detailed /> },
          }}
          emptyState={
            filtered ? (
              <EmptyState title={t(($) => $.activity.noMatches)}>
                <EmptyState.Actions>
                  <Button
                    variant="default"
                    onClick={() => void navigate({ search: {}, replace: true })}
                  >
                    {t(($) => $.table.clearFilter)}
                  </Button>
                </EmptyState.Actions>
              </EmptyState>
            ) : (
              <EmptyState title={t(($) => $.activity.noRecords)} />
            )
          }
        >
          {/* The grid places its toolbar by the element's type, so it is a child of its own. */}
          <DataGrid.Toolbar>
            <Group gap="xs" wrap="nowrap" w="100%">
              <Switch
                label={t(($) => $.activity.live)}
                checked={live}
                onChange={(event) => setLive(event.currentTarget.checked)}
              />
              <DataGrid.SelectFilter
                column="action"
                multiple={false}
                searchable
                data={actionOptions}
              />
              <ActiveTableFilters filters={filters} />
              <Group ml="auto" gap="xs" wrap="nowrap">
                <RouteFilterReset size="grid-toolbar" />
                <TableRefresh queryKey={listOptions.queryKey} size="grid-toolbar" />
              </Group>
            </Group>
          </DataGrid.Toolbar>
          <DataGrid.Footer withPageSize={false} />
        </DataTable>
      )}
    </Stack>
  )
}
