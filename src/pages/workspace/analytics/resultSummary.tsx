import { Group, SimpleGrid, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ResultCreditNote } from '../../../components/results/ResultCreditNote.tsx'
import { ResultPicker } from '../../../components/results/ResultPicker.tsx'
import { StillCounting } from '../../../components/results/StillCounting.tsx'
import { whileCounting } from '../../../components/results/whileCounting.ts'
import { RowLink } from '../../../components/RowLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type {
  SiteAnalyticsResultChannel,
  SiteWorkspaceResultResource,
} from '../../../generated/site-orval/models.ts'
import { getSiteAnalyticsResultSuspenseQueryOptions } from '../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsChannelNames } from '../../../hooks/useAnalyticsChannelNames.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as summaryRoute } from '../../../routes/workspaces/$workspaceId/analytics/summary.tsx'
import { analyticsReportRoutes } from '../../../utils/analyticsReports.ts'
import { pickedResult } from '../../../utils/pickedResult.ts'
import type { ReportPeriod } from '../../../utils/reportPeriod.ts'
import { PeriodFigure } from '../ChannelTable.tsx'
import { DeletedVisitorsNote } from './DeletedVisitorsNote.tsx'
import { PeriodStatCard } from './PeriodStatCard.tsx'
import { ReportSeriesChart } from './ReportSeriesChart.tsx'

// ResultSummary is the Summary's answer for one Result of the Workspace's list (ADR 0404): the one
// the URL names, else the first. The list must not be empty.
export function ResultSummary({
  results,
  period,
}: {
  results: SiteWorkspaceResultResource[]
  period: ReportPeriod
}) {
  const { t } = useTranslation()
  const { workspaceId } = summaryRoute.useParams()
  const { result: chosen } = summaryRoute.useSearch()
  const navigate = summaryRoute.useNavigate()
  const picked = pickedResult(results, chosen)
  if (!picked) {
    return null
  }
  return (
    <Stack component="section" gap="sm">
      <Group justify="space-between" align="flex-end">
        <Title order={2}>{t(($) => $.workspaceResults.summary.title)}</Title>
        <ResultPicker
          results={results}
          value={picked.id}
          onChange={(id) => void navigate({ search: (prev) => ({ ...prev, result: id }) })}
        />
      </Group>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.workspaceResults.summary.loadError)}
      >
        <ResultFigures workspaceId={workspaceId} resultId={picked.id} period={period} />
      </QueryBoundary>
    </Stack>
  )
}

function ResultFigures({
  workspaceId,
  resultId,
  period,
}: {
  workspaceId: string
  resultId: string
  period: ReportPeriod
}) {
  const { t } = useTranslation()
  const { formatPercent } = useFormat()
  const channelNames = useAnalyticsChannelNames()
  const { current, previous, series, channels, name, counting, visitorsDeletedUpTo } =
    useSuspenseQuery({
      ...getSiteAnalyticsResultSuspenseQueryOptions(workspaceId, resultId, period),
      refetchInterval: (query) => whileCounting(query.state.data && [query.state.data]),
    }).data
  const channelReport = (row: SiteAnalyticsResultChannel) =>
    linkOptions({
      to: analyticsReportRoutes[row.channel].to,
      params: { workspaceId },
      search: period,
    })

  return (
    <Stack gap="md">
      <StillCounting counting={counting} />
      <DeletedVisitorsNote upTo={visitorsDeletedUpTo} />
      <SimpleGrid cols={{ base: 1, sm: 2 }}>
        <PeriodStatCard
          label={t(($) => $.workspaceResults.summary.total)}
          current={current.total}
          previous={previous.total}
        />
        <PeriodStatCard
          label={t(($) => $.workspaceResults.summary.credited)}
          current={current.credited}
          previous={previous.credited}
        >
          {current.total > 0 && (
            <Text size="xs" c="dimmed">
              {t(($) => $.workspaceResults.summary.share, {
                share: formatPercent(current.credited / current.total),
              })}
            </Text>
          )}
        </PeriodStatCard>
      </SimpleGrid>
      <ReportSeriesChart
        label={name}
        points={series}
        series={[
          { name: 'total', label: t(($) => $.workspaceResults.summary.total), color: 'gray.5' },
          {
            name: 'credited',
            label: t(($) => $.workspaceResults.summary.credited),
            color: 'blue.6',
          },
        ]}
      />
      <DataTable<SiteAnalyticsResultChannel>
        data={channels.toSorted((a, b) => b.current.count - a.current.count)}
        rowClick={{ link: channelReport }}
        columns={[
          {
            accessorKey: 'channel',
            header: t(($) => $.overview.channels.channel),
            cell: ({ row: { original: row } }) => (
              <RowLink link={channelReport(row)}>{channelNames[row.channel]}</RowLink>
            ),
          },
          {
            id: 'count',
            header: t(($) => $.workspaceResults.summary.credited),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => (
              <PeriodFigure current={row.current.count} previous={row.previous.count} />
            ),
          },
          {
            id: 'rate',
            header: t(($) => $.workspaceResults.summary.rate),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => (
              <PeriodFigure
                current={row.current.rate}
                previous={row.previous.rate}
                percent
                comparable={row.previousTracked > 0}
              />
            ),
          },
        ]}
      />
      <Text size="xs" c="dimmed">
        {t(($) => $.workspaceResults.summary.days)}
      </Text>
      <ResultCreditNote />
    </Stack>
  )
}
