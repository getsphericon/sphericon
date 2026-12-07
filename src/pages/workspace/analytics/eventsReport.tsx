import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { CenteredEmptyState } from '../../../components/CenteredEmptyState.tsx'
import { DataTable } from '../../../components/DataTable.tsx'
import { EventActionCell, EventActionTitle } from '../../../components/EventActionName.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import {
  siteAnalyticsEventsOptions,
  siteAnalyticsEventsQueryKey,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { useAnalyticsRange } from '../../../hooks/useAnalyticsRange.ts'
import { Route as activityRoute } from '../../../routes/workspaces/$workspaceId/activity.tsx'
import { Route as eventsRoute } from '../../../routes/workspaces/$workspaceId/analytics/events.tsx'
import { ReportBoundary } from './ReportBoundary.tsx'

// EventsReportPage is the Events report: every action of the section's window with how often it
// happened, for how many Contacts and when it last did. An action opens the Activity feed on it.
export function EventsReportPage() {
  const { t } = useTranslation()
  return (
    <ReportBoundary
      tableQueryKeyFor={siteAnalyticsEventsQueryKey}
      errorTitle={t(($) => $.analytics.events.loadError)}
    >
      <EventsReport />
    </ReportBoundary>
  )
}

function EventsReport() {
  const { t } = useTranslation()
  const { workspaceId } = eventsRoute.useParams()
  const range = useAnalyticsRange()

  const actions = useSuspenseQuery(
    siteAnalyticsEventsOptions({ path: { workspaceId }, query: { range } }),
  ).data.actions
  const actionActivity = (record: (typeof actions)[number]) =>
    linkOptions({
      to: activityRoute.to,
      params: { workspaceId },
      search: { action: record.action },
    })

  return actions.length === 0 ? (
    <CenteredEmptyState title={t(($) => $.analytics.events.empty)} />
  ) : (
    <DataTable
      withTableBorder
      data={actions}
      rowClick={{ link: actionActivity }}
      getRowId={(record) => record.action}
      columns={[
        {
          accessorKey: 'action',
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
  )
}
