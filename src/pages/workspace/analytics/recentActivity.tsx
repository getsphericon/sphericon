import { EmptyState, Group, VisuallyHidden } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { DatePickerInput } from '@mantine/dates'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { EventActionCell } from '../../../components/EventActionName.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { TableRefresh } from '../../../components/TableRefresh.tsx'
import { getSiteAnalyticsRecentActivitySuspenseQueryOptions } from '../../../generated/site-orval/site-analytics/site-analytics.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/analytics/recent-activity.tsx'
import { Route as history } from '../../../routes/workspaces/$workspaceId/contacts_/$contactId/events.tsx'

export function RecentActivityPage() {
  const { t } = useTranslation()
  const { day } = Route.useSearch()
  return (
    <>
      <PageHeader title={t(($) => $.recentActivity.title)} />
      <QueryBoundary
        key={day}
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.analytics.loadError)}
      >
        <RecentActivity />
      </QueryBoundary>
    </>
  )
}

function RecentActivity() {
  const { t } = useTranslation()
  const { workspaceId } = Route.useParams()
  const { day } = Route.useSearch()
  const navigate = Route.useNavigate()
  const contactHistory = (r: { contactId: string }) =>
    linkOptions({ to: history.to, params: { workspaceId, contactId: r.contactId } })
  const query = getSiteAnalyticsRecentActivitySuspenseQueryOptions(workspaceId, day ? { day } : {})
  const { data } = useSuspenseQuery(query)
  return (
    <DataTable
      striped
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
          <DatePickerInput
            size="xs"
            w={168}
            miw={0}
            label={<VisuallyHidden>{t(($) => $.recentActivity.day)}</VisuallyHidden>}
            labelProps={{ display: 'block' }}
            valueFormat="L"
            clearable={day !== undefined}
            clearButtonProps={{ 'aria-label': t(($) => $.table.clearFilter) }}
            value={data.day}
            onChange={(value) => {
              void navigate({ search: (prev) => ({ ...prev, day: value ?? undefined }) })
            }}
          />
          <TableRefresh queryKey={query.queryKey} size="grid-toolbar" />
        </Group>
      </DataGrid.Toolbar>
    </DataTable>
  )
}
