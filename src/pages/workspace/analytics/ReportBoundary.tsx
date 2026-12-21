import { SegmentedControl } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { SiteAnalyticsRange as zSiteAnalyticsRange } from '../../../generated/site-orval/forms.ts'
import type { SiteAnalyticsRange } from '../../../generated/site-orval/models.ts'
import { useAnalyticsRange } from '../../../hooks/useAnalyticsRange.ts'

interface ReportBoundaryProps {
  // The failure title; every report shares one unless it names its own.
  errorTitle?: string
  children: ReactNode
}

// ReportBoundary owns the load states of an analytics report: a block skeleton while its query
// loads and the failure alert after. It starts over when the section's window changes, so a window
// that failed does not stay on screen. Its window is its one filter and shows its own value, so it
// has no filter reset; each report table owns its Refresh.
export function ReportBoundary({ errorTitle, children }: ReportBoundaryProps) {
  const { t } = useTranslation()
  const range = useAnalyticsRange()
  const navigate = useNavigate()
  return (
    <>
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
