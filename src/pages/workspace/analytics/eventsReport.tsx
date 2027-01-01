import { EmptyState, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { EventActionCell, EventActionTitle } from '../../../components/EventActionName.tsx'
import { TabbedPage } from '../../../components/PageTabs.tsx'
import { useEventsTabs } from '../../../components/pageTabSets.ts'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { getSiteAnalyticsEventsSuspenseQueryOptions } from '../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsPeriod } from '../../../hooks/useAnalyticsPeriod.ts'
import { useEventActionLabel } from '../../../hooks/useEventActionLabel.ts'
import { Route as activityRoute } from '../../../routes/workspaces/$workspaceId/activity.tsx'
import { Route as eventsRoute } from '../../../routes/workspaces/$workspaceId/analytics/events.tsx'
import { DeletedVisitorsNote } from './DeletedVisitorsNote.tsx'
import { ReportBoundary } from './ReportBoundary.tsx'

// EventsReportPage is the Events report: every action of the section's period with how often it
// happened, for how many Contacts and when it last did. An action opens the Activity feed on it.
export function EventsReportPage() {
  const { t } = useTranslation()
  const tabs = useEventsTabs()
  return (
    <TabbedPage tabs={tabs}>
      <ReportBoundary errorTitle={t(($) => $.analytics.events.loadError)}>
        <EventsReport />
      </ReportBoundary>
    </TabbedPage>
  )
}

function EventsReport() {
  const { t } = useTranslation()
  const { workspaceId } = eventsRoute.useParams()
  const labelOf = useEventActionLabel()
  const period = useAnalyticsPeriod()

  const options = getSiteAnalyticsEventsSuspenseQueryOptions(workspaceId, period)
  const { actions, visitorsDeletedUpTo } = useSuspenseQuery(options).data
  const actionActivity = (record: (typeof actions)[number]) =>
    linkOptions({
      to: activityRoute.to,
      params: { workspaceId },
      search: { action: record.action },
    })

  return (
    <Stack>
      <DeletedVisitorsNote upTo={visitorsDeletedUpTo} />
      <DataTable
        searchPlaceholder={t(($) => $.rules.searchActions)}
        refreshQueryKey={options.queryKey}
        emptyState={<EmptyState title={t(($) => $.analytics.events.empty)} />}
        withTableBorder
        data={actions}
        rowClick={{ link: actionActivity }}
        getRowId={(record) => record.action}
        columns={[
          {
            id: 'action',
            accessorFn: (record) => record.action + ' ' + labelOf(record.action),
            header: t(($) => $.analytics.events.action),
            cell: ({ row: { original: record } }) => (
              <EventActionCell action={record.action}>
                <RowLink link={actionActivity(record)}>
                  <EventActionTitle action={record.action} />
                </RowLink>
              </EventActionCell>
            ),
          },
          {
            accessorKey: 'count',
            header: t(($) => $.analytics.events.count),
            meta: { align: 'end' },
          },
          {
            accessorKey: 'contacts',
            header: t(($) => $.analytics.events.contacts),
            meta: { align: 'end' },
          },
          {
            accessorKey: 'lastAt',
            header: t(($) => $.analytics.events.lastAt),
            cell: ({ row: { original: record } }) => <RelativeTime value={record.lastAt} />,
          },
        ]}
      />
    </Stack>
  )
}
