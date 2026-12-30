import { EmptyState } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { DayChip } from '../../../components/DateFilters.tsx'
import { EventActionCell } from '../../../components/EventActionName.tsx'
import { TabbedPage } from '../../../components/PageTabs.tsx'
import { usePeopleReportTabs } from '../../../components/pageTabSets.ts'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { getSiteAnalyticsRecentActivitySuspenseQueryOptions } from '../../../generated/site-orval/site-analytics/site-analytics.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/analytics/recent-activity.tsx'
import { Route as history } from '../../../routes/workspaces/$workspaceId/contacts_/$contactId/events.tsx'

export function RecentActivityPage() {
  const { t } = useTranslation()
  const { day } = Route.useSearch()
  const tabs = usePeopleReportTabs()
  return (
    <TabbedPage tabs={tabs}>
      <QueryBoundary
        key={day}
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.analytics.loadError)}
      >
        <RecentActivity />
      </QueryBoundary>
    </TabbedPage>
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
  const showDay = (next: string | undefined) =>
    void navigate({ search: (prev) => ({ ...prev, day: next }) })
  return (
    <DataTable
      getRowId={(record) => record.contactId}
      data={data.items}
      rowClick={{ link: contactHistory }}
      emptyState={<EmptyState title={t(($) => $.recentActivity.empty)} />}
      toolbarFilter={
        <DayChip
          label={t(($) => $.recentActivity.day)}
          day={data.day}
          onChange={showDay}
          onClear={day === undefined ? undefined : () => showDay(undefined)}
        />
      }
      refreshQueryKey={query.queryKey}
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
    />
  )
}
