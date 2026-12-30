import { Badge, Group, Switch, Tooltip } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { IconUser } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { GridPeriodFilter } from '../../components/DateFilters.tsx'
import { EventRowDetails } from '../../components/EventRowDetails.tsx'
import { EventSummary } from '../../components/EventSummary.tsx'
import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { useEventsTabs } from '../../components/pageTabSets.ts'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { ActiveTableFilters } from '../../components/TableFilters.tsx'
import { getSiteAutomationsGetQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteBroadcastsGetQueryOptions } from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteEventsListQueryOptions } from '../../generated/site-orval/site-events/site-events.ts'
import { useHistoryActions } from '../../hooks/useHistoryActions.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { Route as contactRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/events.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { withPage } from '../../searchSchemas.ts'
import { eventsListParams } from '../../utils/listParams.ts'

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
    ...getSiteBroadcastsGetQueryOptions(workspaceId, broadcastId),
    enabled: broadcastId !== '',
  }).data?.name
  const automationName = useQuery({
    ...getSiteAutomationsGetQueryOptions(workspaceId, automationId),
    enabled: automationId !== '',
  }).data?.name
  const named = [
    {
      key: 'broadcastId',
      id: broadcastId,
      label: t(($) => $.activity.broadcast),
      value: broadcastName ?? broadcastId,
    },
    {
      key: 'automationId',
      id: automationId,
      label: t(($) => $.activity.automation),
      value: automationName ?? automationId,
    },
  ] as const
  const filters = named
    .filter(({ id }) => id !== '')
    .map(({ key, label, value }) => ({
      key,
      label: t(($) => $.table.activeFilter, { label, value }),
      onRemove: () =>
        void navigate({
          search: (prev) => ({ ...prev, [key]: undefined, page: 1 }),
          replace: true,
        }),
    }))
  return { action, filters }
}

// ActivityPage is a read-only feed of the workspace's tracking events, the latest
// to happen first. Live mode polls so newly tracked events surface without a
// manual reload — the primary way to verify that tracking works.
export function ActivityPage() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const [live, setLive] = useState(true)
  // The page, the action and the send are the URL's; a changed filter starts on its first page.
  const search = activityRoute.useSearch()
  const { action, filters } = useFeedFilters()
  const navigate = activityRoute.useNavigate()
  const actionOptions = useHistoryActions(workspaceId, action)

  const tabs = useEventsTabs()
  return (
    <PagedTable
      // Live mode is the query's refetch interval.
      options={{
        ...getSiteEventsListQueryOptions(workspaceId, eventsListParams(search)),
        refetchInterval: live ? LIVE_REFETCH_MS : false,
      }}
      onPageChange={(next) => void navigate({ search: withPage(next) })}
      search={search}
      loadErrorTitle={t(($) => $.activity.loadErrorTitle)}
      collection={t(($) => $.analytics.nav.events)}
      pageHeader={{
        tabs,
        toolbar: (
          <>
            <DataGrid.SelectFilter
              column="action"
              multiple={false}
              searchable
              data={actionOptions}
            />
            <GridPeriodFilter
              label={t(($) => $.activity.period)}
              afterColumn="occurredAfter"
              beforeColumn="occurredBefore"
            />
            <ActiveTableFilters filters={filters} />
          </>
        ),
      }}
      switches={
        <Switch
          label={t(($) => $.activity.live)}
          checked={live}
          onChange={(event) => setLive(event.currentTarget.checked)}
        />
      }
      empty={{ title: t(($) => $.activity.noRecords) }}
      // A send's filter is the URL's, named by its pill in the toolbar: its column is hidden.
      columnVisibility={{
        broadcastId: false,
        automationId: false,
        occurredAfter: false,
        occurredBefore: false,
      }}
      rowClick={{
        expand: { content: (record) => <EventRowDetails record={record} detailed /> },
      }}
      columns={[
        {
          accessorKey: 'occurredAt',
          header: t(($) => $.activity.time),
          cell: ({ row: { original: record } }) => <RelativeTime value={record.occurredAt} />,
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
        { id: 'broadcastId', accessorFn: () => undefined, filterFn: selectFilterFn },
        { id: 'automationId', accessorFn: () => undefined, filterFn: selectFilterFn },
        { id: 'occurredAfter', accessorFn: () => undefined, filterFn: selectFilterFn },
        { id: 'occurredBefore', accessorFn: () => undefined, filterFn: selectFilterFn },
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
                  <Icon icon={IconUser} />
                </AnchorLink>
              </Tooltip>
            ) : null,
        },
      ]}
    />
  )
}
