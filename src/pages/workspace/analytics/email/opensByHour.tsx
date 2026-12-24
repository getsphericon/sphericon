import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { OpensByHourChart } from '../../../../components/openFigure/OpenFigureChart.tsx'
import { PageHeader } from '../../../../components/PageHeader.tsx'
import { getSiteAnalyticsOpensByHourSuspenseQueryOptions } from '../../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsPeriod } from '../../../../hooks/useAnalyticsPeriod.ts'
import { Route as opensByHourRoute } from '../../../../routes/workspaces/$workspaceId/analytics/email/opens-by-hour.tsx'
import { ReportBoundary } from '../ReportBoundary.tsx'

// OpensByHourPage is the Opens by hour page of the email report: a weekday by hour grid of human
// opens, in the Workspace time zone, for the section's period.
export function OpensByHourPage() {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader title={t(($) => $.analytics.nav.opensByHour)} />
      <ReportBoundary>
        <OpensByHourReport />
      </ReportBoundary>
    </>
  )
}

function OpensByHourReport() {
  const { workspaceId } = opensByHourRoute.useParams()
  const period = useAnalyticsPeriod()

  const report = useSuspenseQuery(
    getSiteAnalyticsOpensByHourSuspenseQueryOptions(workspaceId, period),
  ).data

  return <OpensByHourChart report={report} />
}
