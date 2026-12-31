import { useNavigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ReportPeriodInput } from '../../../components/ReportPeriodInput.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { useAnalyticsPeriod } from '../../../hooks/useAnalyticsPeriod.ts'
import { Route as analyticsRoute } from '../../../routes/workspaces/$workspaceId/analytics/route.tsx'
import { periodSearch } from '../../../utils/reportPeriod.ts'

interface ReportBoundaryProps {
  // The failure title; every report shares one unless it names its own.
  errorTitle?: string
  children: ReactNode
}

// ReportBoundary owns the load states of an analytics report: a block skeleton while its query
// loads and the failure alert after. It starts over when the section's period changes, so a period
// that failed does not stay on screen. Its period is its one filter and shows its own value, so it
// has no filter reset; each report table owns its Refresh.
export function ReportBoundary({ errorTitle, children }: ReportBoundaryProps) {
  const { t } = useTranslation()
  const { workspaceId } = analyticsRoute.useParams()
  const period = useAnalyticsPeriod()
  const navigate = useNavigate()
  return (
    <>
      <ReportPeriodInput
        workspaceId={workspaceId}
        value={period}
        onChange={(next) =>
          // The report being viewed stays. Resolved against the section itself, the target would
          // be its index, which redirects to the first report.
          // The period keeps the scroll too: it is the same report, not a new page. A report read by
          // pages starts again from the first.
          void navigate({
            to: '.',
            search: (prev) => ({ ...prev, ...periodSearch(next), page: undefined }),
            resetScroll: false,
          })
        }
      />

      <QueryBoundary
        key={Object.values(period).join()}
        fallback={<BlockSkeleton />}
        errorTitle={errorTitle ?? t(($) => $.analytics.loadError)}
      >
        {children}
      </QueryBoundary>
    </>
  )
}
