import { EmptyState, Group } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { EventActionCell } from '../../../components/EventActionName.tsx'
import { FilterTextInput } from '../../../components/FilterInputs.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { TableRefresh } from '../../../components/TableRefresh.tsx'
import { siteAnalyticsRecentActivityOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/analytics/recent-activity.tsx'
import { Route as history } from '../../../routes/workspaces/$workspaceId/contacts/$contactId/events.tsx'

export function RecentActivityPage() {
  const { t } = useTranslation()
  const { day } = Route.useSearch()
  return (
    <QueryBoundary
      key={day}
      fallback={<TableSkeleton />}
      errorTitle={t(($) => $.analytics.loadError)}
    >
      <RecentActivity />
    </QueryBoundary>
  )
}

function RecentActivity() {
  const { t } = useTranslation()
  const { workspaceId } = Route.useParams()
  const { day } = Route.useSearch()
  const navigate = Route.useNavigate()
  const contactHistory = (r: { contactId: string }) =>
    linkOptions({ to: history.to, params: { workspaceId, contactId: r.contactId } })
  const query = siteAnalyticsRecentActivityOptions({
    path: { workspaceId },
    query: day ? { day } : {},
  })
  const { data } = useSuspenseQuery(query)
  return (
    <DataTable
      striped
      tableLayout="auto"
      textOverflow="wrap"
      getRowId={(record) => record.contactId}
      data={data.items}
      rowClick={{ link: contactHistory }}
      emptyState={<EmptyState title={t(($) => $.recentActivity.empty)} />}
      columns={[
        {
          accessorKey: 'contactLabel',
          header: t(($) => $.recentActivity.contact),
          cell: ({ row: { original: record } }) => (
            <RowLink link={contactHistory(record)}>
              {record.contactLabel || record.contactId}
            </RowLink>
          ),
        },
        {
          accessorKey: 'action',
          header: t(($) => $.activity.action),
          cell: ({ row: { original: record } }) => <EventActionCell action={record.action} />,
        },
        {
          accessorKey: 'occurredAt',
          header: t(($) => $.activity.time),
          cell: ({ row: { original: record } }) => <RelativeTime value={record.occurredAt} />,
        },
      ]}
    >
      <DataGrid.Toolbar>
        <Group gap="xs" w="100%">
          <FilterTextInput
            type="date"
            size="grid-toolbar"
            placeholder={t(($) => $.recentActivity.day)}
            value={data.day}
            onChange={(e) => {
              const value = e.currentTarget.value
              void navigate({ search: (prev) => ({ ...prev, day: value || undefined }) })
            }}
          />
          <TableRefresh queryKey={query.queryKey} size="grid-toolbar" />
        </Group>
      </DataGrid.Toolbar>
    </DataTable>
  )
}
