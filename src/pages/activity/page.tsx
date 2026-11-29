import { EmptyState, Box, Badge, Group, Stack, Select, Switch, Title, Tooltip } from '@mantine/core'
import { IconUser } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { DataTable } from 'mantine-datatable'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { CenteredEmptyState } from '../../components/CenteredEmptyState.tsx'
import { EventActionOption } from '../../components/EventActionName.tsx'
import { DetailedEventRowDetails } from '../../components/EventRowDetails.tsx'
import { EventSummary } from '../../components/EventSummary.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import {
  siteEventsActionsOptions,
  siteEventsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { useEventActionFilter, useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { usePaginationText } from '../../hooks/usePaginationText.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { Route as contactRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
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

  const eventsQuery = useQuery({
    ...siteEventsListOptions({
      path: { workspaceId },
      query: {
        page,
        pageSize: PAGE_SIZE,
        ...(action ? { action } : {}),
      },
    }),
    refetchInterval: live ? LIVE_REFETCH_MS : false,
  })

  const records = eventsQuery.data?.items ?? []
  const totalItems = eventsQuery.data?.totalItems ?? 0

  return (
    <Stack flex={1}>
      <Group justify="space-between" align="center">
        <Title order={1}>{t(($) => $.activity.title)}</Title>
        <Group gap="md">
          <Select
            placeholder={t(($) => $.activity.filterActionPlaceholder)}
            searchable
            clearable
            data={actionOptions}
            renderOption={({ option }) => <EventActionOption action={option.value} />}
            filter={actionFilter}
            value={action || null}
            onChange={applyAction}
          />
          <Switch
            label={t(($) => $.activity.live)}
            checked={live}
            onChange={(event) => setLive(event.currentTarget.checked)}
          />
        </Group>
      </Group>

      {eventsQuery.isError ? (
        <ApiErrorAlert error={eventsQuery.error} title={t(($) => $.activity.loadErrorTitle)} />
      ) : null}

      {eventsQuery.isLoading ? <TableSkeleton /> : null}

      {/* No event at all shows its empty state in place of the table, centered in the page. */}
      {eventsQuery.data !== undefined && totalItems === 0 ? (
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
                    <Link
                      to={contactRoute.to}
                      params={{ workspaceId, contactId: record.contactId }}
                      search={{ tab: 'events' }}
                      preload="intent"
                      onClick={(event) => event.stopPropagation()}
                      aria-label={t(($) => $.activity.openContact)}
                    >
                      <Box component="span" display="inline-flex" c="anchor" p={4}>
                        <IconUser size={18} />
                      </Box>
                    </Link>
                  </Tooltip>
                ) : null,
            },
          ]}
          rowExpansion={{ content: DetailedEventRowDetails }}
          totalRecords={totalItems}
          paginationText={paginationText}
          recordsPerPage={PAGE_SIZE}
          page={page}
          onPageChange={setPage}
          fetching={eventsQuery.isFetching}
          emptyState={<EmptyState title={t(($) => $.activity.noRecords)} />}
        />
      )}
    </Stack>
  )
}
