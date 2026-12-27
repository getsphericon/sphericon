import { Stack, Title } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../../components/PageHeader.tsx'
import { AddResultInvitation } from '../../../components/results/AddResultInvitation.tsx'
import {
  getSiteAnalyticsOverviewSuspenseQueryOptions,
  getSiteAnalyticsRevenueSuspenseQueryOptions,
} from '../../../generated/site-orval/site-analytics/site-analytics.ts'
import { getSiteWorkspaceResultsListSuspenseQueryOptions } from '../../../generated/site-orval/site-workspace-results/site-workspace-results.ts'
import { useAnalyticsPeriod } from '../../../hooks/useAnalyticsPeriod.ts'
import { Route as summaryRoute } from '../../../routes/workspaces/$workspaceId/analytics/summary.tsx'
import { ChannelTable } from '../ChannelTable.tsx'
import { RevenueBlock } from '../RevenueBlock.tsx'
import { SECTION_GAP } from '../sectionGap.ts'
import { ReportBoundary } from './ReportBoundary.tsx'
import { ReportEmptyState } from './ReportEmptyState.tsx'
import { ResultSummary } from './resultSummary.tsx'

// SummaryPage is the Summary report: one Result of the Workspace's list (ADR 0404), the Channels
// side by side and the revenue, over any dates (ADR 0394). The overview shows the same figures for its last 30 days and links here for the others.
export function SummaryPage() {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader title={t(($) => $.analytics.nav.summary)} />
      <ReportBoundary>
        <SummaryReport />
      </ReportBoundary>
    </>
  )
}

function SummaryReport() {
  const { t } = useTranslation()
  const { workspaceId } = summaryRoute.useParams()
  const period = useAnalyticsPeriod()
  // The table and the revenue read these too: read together here, neither waits for the other.
  const [{ data: overview }, { data: revenue }, { data: results }] = useSuspenseQueries({
    queries: [
      getSiteAnalyticsOverviewSuspenseQueryOptions(workspaceId, period),
      getSiteAnalyticsRevenueSuspenseQueryOptions(workspaceId, period),
      getSiteWorkspaceResultsListSuspenseQueryOptions(workspaceId),
    ],
  })
  const listed = results.items.length > 0
  // A Result counts its Events whether or not anything was sent, so it has something to say alone.
  if (!listed && overview.channels.length === 0 && revenue.firstOrderAt === null) {
    return (
      <Stack gap={SECTION_GAP}>
        <ReportEmptyState title={t(($) => $.analytics.summary.empty)} />
        <AddResultInvitation workspaceId={workspaceId} />
      </Stack>
    )
  }

  return (
    <Stack gap={SECTION_GAP}>
      {listed && <ResultSummary results={results.items} period={period} />}
      {overview.channels.length > 0 && (
        <Stack component="section" gap="sm">
          <Title order={2}>{t(($) => $.overview.channels.title)}</Title>
          <ChannelTable overview={overview} workspaceId={workspaceId} period={period} />
        </Stack>
      )}
      <RevenueBlock workspaceId={workspaceId} period={period} />
      {!listed && <AddResultInvitation workspaceId={workspaceId} />}
    </Stack>
  )
}
