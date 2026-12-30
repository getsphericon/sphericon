import { BarChart } from '@mantine/charts'
import { SimpleGrid, Stack, Text } from '@mantine/core'
import { IconChartBar } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CenteredEmptyState } from '../../../components/CenteredEmptyState.tsx'
import { ChartFigure } from '../../../components/ChartFigure.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { TabbedPage } from '../../../components/PageTabs.tsx'
import { usePeopleReportTabs } from '../../../components/pageTabSets.ts'
import { StatCard } from '../../../components/StatCard.tsx'
import { getSiteAnalyticsNewPeopleSuspenseQueryOptions } from '../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsPeriod } from '../../../hooks/useAnalyticsPeriod.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useReportSteps } from '../../../hooks/useReportSteps.ts'
import { Route as newPeopleRoute } from '../../../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { useNewPeopleSeries } from './newPeopleSeries.ts'
import { ReportBoundary } from './ReportBoundary.tsx'

// NewPeoplePage is the New people report: the Contacts created over the period, by Contact source.
export function NewPeoplePage() {
  const tabs = usePeopleReportTabs()
  return (
    <TabbedPage tabs={tabs}>
      <ReportBoundary>
        <NewPeopleReport />
      </ReportBoundary>
    </TabbedPage>
  )
}

function NewPeopleReport() {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const { axis } = useReportSteps()
  const { workspaceId } = newPeopleRoute.useParams()
  const period = useAnalyticsPeriod()
  const series = useNewPeopleSeries()

  const report = useSuspenseQuery(
    getSiteAnalyticsNewPeopleSuspenseQueryOptions(workspaceId, period),
  ).data

  return (
    <Stack gap="md">
      <Text size="sm" c="dimmed">
        {t(($) => $.analytics.newPeople.note)}
      </Text>
      <SimpleGrid cols={{ base: 2, sm: 4 }}>
        <StatCard label={t(($) => $.analytics.newPeople.total)} value={report.total} />
      </SimpleGrid>
      {report.timeseries.every((p) => series.every(({ name }) => p[name] === 0)) ? (
        <CenteredEmptyState
          height={300}
          icon={<Icon icon={IconChartBar} />}
          title={t(($) => $.analytics.newPeople.empty)}
        />
      ) : (
        <ChartFigure label={t(($) => $.analytics.newPeople.daily)}>
          <BarChart
            h={300}
            data={report.timeseries}
            {...axis}
            valueFormatter={formatNumber}
            type="stacked"
            withLegend
            series={series}
          />
        </ChartFigure>
      )}
    </Stack>
  )
}
