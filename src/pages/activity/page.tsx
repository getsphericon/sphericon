import { Button, EmptyState, Badge, Group, Stack, Switch, Tooltip } from '@mantine/core'
import { IconUser } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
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
  // The filter and the page are the URL's; another filter starts on its first page.
  const { action = '', page = 1 } = activityRoute.useSearch()
  const navigate = activityRoute.useNavigate()
  const applyAction = (next: string | null) =>
    void navigate({
      search: (prev) => ({ ...prev, action: next ?? undefined, page: undefined }),
      replace: true,
      viewTransition: false,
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
      viewTransition: false,
    })

  const listOptions = siteEventsListOptions({
    path: { workspaceId },
    query: {
      page,
      pageSize: PAGE_SIZE,
      ...(action ? { action } : {}),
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
        {action && (
          <ActiveTableFilters
            filters={[
              {
                key: 'action',
                label: t(($) => $.table.activeFilter, {
                  label: t(($) => $.activity.action),
                  value: labelOf(action),
                }),
                onRemove: () => applyAction(null),
              },
            ]}
          />
        )}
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
      {eventsQuery.data?.totalItems === 0 && !action ? (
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
            action ? (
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
