import { BarChart } from '@mantine/charts'
import { SimpleGrid, Stack, Text } from '@mantine/core'
import { IconChartBar } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CenteredEmptyState } from '../../../components/CenteredEmptyState.tsx'
import { StatCard } from '../../../components/StatCard.tsx'
import {
  siteAnalyticsNewPeopleOptions,
  siteAnalyticsNewPeopleQueryKey,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { useAnalyticsRange } from '../../../hooks/useAnalyticsRange.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as newPeopleRoute } from '../../../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { ReportBoundary } from './ReportBoundary.tsx'

// NewPeoplePage is the New people report: the Contacts created per Report day, by Contact source.
export function NewPeoplePage() {
  return (
    <ReportBoundary queryKeyFor={siteAnalyticsNewPeopleQueryKey}>
      <NewPeopleReport />
    </ReportBoundary>
  )
}

function NewPeopleReport() {
  const { t } = useTranslation()
  const { formatDay, formatNumber } = useFormat()
  const { workspaceId } = newPeopleRoute.useParams()
  const range = useAnalyticsRange()

  const report = useSuspenseQuery(
    siteAnalyticsNewPeopleOptions({ path: { workspaceId }, query: { range } }),
  ).data

  return (
    <Stack gap="md">
      <Text size="sm" c="dimmed">
        {t(($) => $.analytics.newPeople.note)}
      </Text>
      <SimpleGrid cols={{ base: 2, sm: 4 }}>
        <StatCard label={t(($) => $.analytics.newPeople.total)} value={report.total} />
      </SimpleGrid>
      {report.timeseries.every((p) => p.manual + p.api + p.tracker + p.import === 0) ? (
        <CenteredEmptyState
          height={300}
          icon={<IconChartBar />}
          title={t(($) => $.analytics.newPeople.empty)}
        />
      ) : (
        <BarChart
          h={300}
          data={report.timeseries}
          dataKey="date"
          xAxisProps={{ tickFormatter: formatDay }}
          valueFormatter={formatNumber}
          type="stacked"
          withLegend
          series={[
            { name: 'manual', label: t(($) => $.analytics.sources.manual), color: 'blue.6' },
            { name: 'api', label: t(($) => $.analytics.sources.api), color: 'teal.6' },
            { name: 'tracker', label: t(($) => $.analytics.sources.tracker), color: 'grape.6' },
            { name: 'import', label: t(($) => $.analytics.sources.import), color: 'orange.6' },
          ]}
        />
      )}
    </Stack>
  )
}
