import { Group, SegmentedControl } from '@mantine/core'
import type { QueryKey } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { TableActions } from '../../../components/TableActions.tsx'
import { RouteFilterReset } from '../../../components/TableFilters.tsx'
import type { SiteAnalyticsRange } from '../../../generated/site/types.gen.ts'
import { zSiteAnalyticsRange } from '../../../generated/site/zod.gen.ts'
import { useAnalyticsRange } from '../../../hooks/useAnalyticsRange.ts'
import { Route as analyticsRoute } from '../../../routes/workspaces/$workspaceId/analytics/route.tsx'

interface ReportBoundaryProps {
  // The failure title; every report shares one unless it names its own.
  errorTitle?: string
  queryKeyFor: (options: {
    path: { workspaceId: string }
    query: { range: SiteAnalyticsRange }
  }) => QueryKey
  children: ReactNode
}

// ReportBoundary owns the load states of an analytics report: a block skeleton while its query
// loads and the failure alert after. It starts over when the section's window changes, so a window
// that failed does not stay on screen.
export function ReportBoundary({ errorTitle, children, queryKeyFor }: ReportBoundaryProps) {
  const { t } = useTranslation()
  const range = useAnalyticsRange()
  const { workspaceId } = analyticsRoute.useParams()
  const navigate = useNavigate()
  const queryKey = queryKeyFor({ path: { workspaceId }, query: { range } })
  return (
    <>
      <Group gap="xs" justify="space-between">
        <SegmentedControl<SiteAnalyticsRange>
          w={{ base: '100%', sm: 'fit-content' }}
          value={range}
          onChange={(next) =>
            // The report being viewed stays. Resolved against the section itself, the target would
            // be its index, which redirects to the first report.
            void navigate({
              to: '.',
              search: (prev) => ({ ...prev, range: next }),
            })
          }
          data={zSiteAnalyticsRange.options.map((r) => ({
            value: r,
            label: t(($) => $.analytics.range[r]),
          }))}
        />
        <Group ml="auto" gap="xs" wrap="nowrap">
          <RouteFilterReset />
          <TableActions queryKey={queryKey} />
        </Group>
      </Group>

      <QueryBoundary
        key={range}
        fallback={<BlockSkeleton />}
        errorTitle={errorTitle ?? t(($) => $.analytics.loadError)}
      >
        {children}
      </QueryBoundary>
    </>
  )
}
