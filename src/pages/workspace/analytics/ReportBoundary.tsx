import { Group, SegmentedControl } from '@mantine/core'
import type { QueryKey } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { TableRefresh } from '../../../components/TableRefresh.tsx'
import type { SiteAnalyticsRange } from '../../../generated/site/types.gen.ts'
import { zSiteAnalyticsRange } from '../../../generated/site/zod.gen.ts'
import { useAnalyticsRange } from '../../../hooks/useAnalyticsRange.ts'
import { Route as analyticsRoute } from '../../../routes/workspaces/$workspaceId/analytics/route.tsx'

interface ReportBoundaryProps {
  // The failure title; every report shares one unless it names its own.
  errorTitle?: string
  // A report that is a table passes its query key, for the Actions menu and its Refresh.
  tableQueryKeyFor?: (options: {
    path: { workspaceId: string }
    query: { range: SiteAnalyticsRange }
  }) => QueryKey
  children: ReactNode
}

// ReportBoundary owns the load states of an analytics report: a block skeleton while its query
// loads and the failure alert after. It starts over when the section's window changes, so a window
// that failed does not stay on screen. Its window is its one filter and shows its own value, so it
// has no filter reset; only a report that is a table has the Actions menu (docs/standards/ui.md).
export function ReportBoundary({ errorTitle, tableQueryKeyFor, children }: ReportBoundaryProps) {
  const { t } = useTranslation()
  const range = useAnalyticsRange()
  const { workspaceId } = analyticsRoute.useParams()
  const navigate = useNavigate()
  return (
    <>
      <Group gap="xs" justify="space-between">
        <SegmentedControl<SiteAnalyticsRange>
          size="xs"
          w="fit-content"
          value={range}
          onChange={(next) =>
            // The report being viewed stays. Resolved against the section itself, the target would
            // be its index, which redirects to the first report.
            // The window keeps the scroll too: it is the same report, not a new page.
            void navigate({
              to: '.',
              search: (prev) => ({ ...prev, range: next }),
              resetScroll: false,
            })
          }
          data={zSiteAnalyticsRange.options.map((r) => ({
            value: r,
            label: t(($) => $.analytics.range[r]),
          }))}
        />
        {tableQueryKeyFor ? (
          <TableRefresh queryKey={tableQueryKeyFor({ path: { workspaceId }, query: { range } })} />
        ) : null}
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
