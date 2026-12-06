import { useSuspenseQuery } from '@tanstack/react-query'

import { OpensByHourChart } from '../../../../components/openFigure/OpenFigureChart.tsx'
import { siteAnalyticsOpensByHourOptions } from '../../../../generated/site/@tanstack/react-query.gen.ts'
import { useAnalyticsRange } from '../../../../hooks/useAnalyticsRange.ts'
import { Route as opensByHourRoute } from '../../../../routes/workspaces/$workspaceId/analytics/email/opens-by-hour.tsx'
import { ReportBoundary } from '../ReportBoundary.tsx'

// OpensByHourPage is the Opens by hour page of the email report: a weekday by hour grid of human
// opens, in the Workspace time zone, for the section's window.
export function OpensByHourPage() {
  return (
    <ReportBoundary>
      <OpensByHourReport />
    </ReportBoundary>
  )
}

function OpensByHourReport() {
  const { workspaceId } = opensByHourRoute.useParams()
  const range = useAnalyticsRange()

  const report = useSuspenseQuery(
    siteAnalyticsOpensByHourOptions({ path: { workspaceId }, query: { range } }),
  ).data

  return <OpensByHourChart report={report} />
}
