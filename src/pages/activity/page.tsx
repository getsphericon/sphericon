import { Button, EmptyState, Badge, Group, Stack, Switch, Tooltip } from '@mantine/core'
import { IconUser } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { pickBy } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { CenteredEmptyState } from '../../components/CenteredEmptyState.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { EventActionOption } from '../../components/EventActionName.tsx'
import { EventRowDetails } from '../../components/EventRowDetails.tsx'
import { EventSummary } from '../../components/EventSummary.tsx'
import { FilterSelect } from '../../components/FilterInputs.tsx'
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
import { useEventActionFilter, useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { usePaginationText } from '../../hooks/usePaginationText.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { Route as contactRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/events.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { withPage } from '../../searchSchemas.ts'

const PAGE_SIZE = 25
const LIVE_REFETCH_MS = 5000

// The feed's filters, the URL's: an action, a Broadcast and an Automation, any of them together.
// Each set one is an active filter its pill removes, a send's named by the send, read by its id;
// the id stands in while it loads or when the Workspace no longer has it.
function useFeedFilters() {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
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
    { key: 'action', label: t(($) => $.activity.action), value: labelOf(action) },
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
  const paginationText = usePaginationText()
  const actionFilter = useEventActionFilter()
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

  return (
    <Stack flex={1}>
      <PageHeader title={t(($) => $.activity.title)} />
      <Group gap="xs" wrap="nowrap">
        <Switch
          label={t(($) => $.activity.live)}
          checked={live}
          onChange={(event) => setLive(event.currentTarget.checked)}
        />
        <ActiveTableFilters filters={filters} />
        <Group ml="auto">
          <RouteFilterReset />
          <TableRefresh queryKey={listOptions.queryKey} />
        </Group>
      </Group>

      {eventsQuery.isError ? (
        <ApiErrorAlert error={eventsQuery.error} title={t(($) => $.activity.loadErrorTitle)} />
      ) : null}

      {eventsQuery.isLoading ? <TableSkeleton /> : null}

      {/* No event at all shows its empty state in place of the table, centered in the page. */}
      {eventsQuery.data?.totalItems === 0 && !filtered ? (
        <CenteredEmptyState title={t(($) => $.activity.noRecords)} />
      ) : (
        <DataTable
          minHeight={records.length === 0 ? 200 : 0}
          withTableBorder
          highlightOnHover
          records={records}
          idAccessor="id"
          columns={[
            {
              accessor: 'createdAt',
              title: t(($) => $.activity.time),
              render: (record) => <RelativeTime value={record.createdAt} />,
            },
            {
              accessor: 'action',
              title: t(($) => $.activity.action),
              filter: (
                <FilterSelect
                  comboboxProps={{ withinPortal: false }}
                  placeholder={t(($) => $.activity.filterActionPlaceholder)}
                  searchable
                  clearable
                  data={actionOptions}
                  renderOption={({ option }) => <EventActionOption action={option.value} />}
                  filter={actionFilter}
                  value={action || null}
                  onChange={applyAction}
                />
              ),
              filtering: Boolean(action),
              filterButtonLabel: t(($) => $.activity.filterActionPlaceholder),
              render: (record) => (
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
              accessor: 'subject',
              title: t(($) => $.activity.subject),
              render: (record) => record.email ?? record.subjectId,
            },
            {
              accessor: 'contactId',
              title: '',
              width: 48,
              textAlign: 'right',
              render: (record) =>
                record.contactId ? (
                  <Tooltip label={t(($) => $.activity.openContact)}>
                    <AnchorLink
                      to={contactRoute.to}
                      params={{ workspaceId, contactId: record.contactId }}
                      display="inline-flex"
                      p={4}
                      onClick={(event) => event.stopPropagation()}
                      aria-label={t(($) => $.activity.openContact)}
                    >
                      <IconUser size={18} />
                    </AnchorLink>
                  </Tooltip>
                ) : null,
            },
          ]}
          rowExpansion={{ content: renderEventDetails }}
          totalRecords={totalItems}
          paginationText={paginationText}
          recordsPerPage={PAGE_SIZE}
          page={page}
          onPageChange={setPage}
          fetching={eventsQuery.isFetching}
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
        />
      )}
    </Stack>
  )
}

// The expanded row of an Event: DataTable calls it as a function, so it mounts the component.
function renderEventDetails({ record }: { record: SiteEventResource }) {
  return <EventRowDetails record={record} detailed />
}
