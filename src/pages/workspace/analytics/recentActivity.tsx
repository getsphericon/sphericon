import { Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { CenteredEmptyState } from '../../../components/CenteredEmptyState.tsx'
import { DataTable } from '../../../components/DataTable.tsx'
import { EventActionCell } from '../../../components/EventActionName.tsx'
import { FilterTextInput } from '../../../components/FilterInputs.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteAnalyticsRecentActivityOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/analytics/recent-activity.tsx'
import { Route as history } from '../../../routes/workspaces/$workspaceId/contacts/$contactId/events.tsx'

export function RecentActivityPage() {
  const { t } = useTranslation()
  const { day } = Route.useSearch()
  return (
    <QueryBoundary
      key={day}
      fallback={<BlockSkeleton />}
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
  const { data } = useSuspenseQuery(
    siteAnalyticsRecentActivityOptions({ path: { workspaceId }, query: day ? { day } : {} }),
  )
  return (
    <Stack flex={1}>
      <FilterTextInput
        type="date"
        w="fit-content"
        placeholder={t(($) => $.recentActivity.day)}
        value={data.day}
        onChange={(e) => {
          const value = e.currentTarget.value
          void navigate({ search: (prev) => ({ ...prev, day: value || undefined }) })
        }}
      />
      {data.items.length === 0 ? (
        <CenteredEmptyState title={t(($) => $.recentActivity.empty)} />
      ) : (
        <DataTable
          idAccessor="contactId"
          records={data.items}
          rowClick={{ link: contactHistory }}
          noRecordsText={t(($) => $.recentActivity.empty)}
          columns={[
            {
              accessor: 'contactLabel',
              title: t(($) => $.recentActivity.contact),
              render: (r) => (
                <RowLink link={contactHistory(r)}>{r.contactLabel || r.contactId}</RowLink>
              ),
            },
            {
              accessor: 'action',
              title: t(($) => $.activity.action),
              render: (r) => <EventActionCell action={r.action} />,
            },
            {
              accessor: 'occurredAt',
              title: t(($) => $.activity.time),
              render: (r) => <RelativeTime value={r.occurredAt} />,
            },
          ]}
        />
      )}
    </Stack>
  )
}
