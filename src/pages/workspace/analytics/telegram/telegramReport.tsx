import { SimpleGrid, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../../../components/PageHeader.tsx'
import { getSiteAnalyticsTelegramReportSuspenseQueryOptions } from '../../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsRange } from '../../../../hooks/useAnalyticsRange.ts'
import { Route as telegramRoute } from '../../../../routes/workspaces/$workspaceId/analytics/telegram.tsx'
import { PeriodStatCard } from '../PeriodStatCard.tsx'
import { ReportBoundary } from '../ReportBoundary.tsx'
import { ReportEmptyState } from '../ReportEmptyState.tsx'
import { ReportSeriesChart } from '../ReportSeriesChart.tsx'
import { ClickFigures, SurfaceFigures } from '../SharedFigures.tsx'

// TelegramReportPage is the Telegram report (ADR 0211): what the Workspace's Telegram messages did
// over the window, with the period before it under every figure. Telegram reports no delivery and
// no open, so the page shows neither and says so in one line.
export function TelegramReportPage() {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader
        title={t(($) => $.analytics.report.title, {
          channel: t(($) => $.analytics.channels.telegram),
        })}
      />
      <ReportBoundary>
        <TelegramReport />
      </ReportBoundary>
    </>
  )
}

function TelegramReport() {
  const { t } = useTranslation()
  const { workspaceId } = telegramRoute.useParams()
  const range = useAnalyticsRange()
  const report = useSuspenseQuery(
    getSiteAnalyticsTelegramReportSuspenseQueryOptions(workspaceId, { range }),
  ).data
  const { current, previous } = report

  return (
    <Stack gap="xl">
      <Stack gap="xs">
        <Text size="sm" c="dimmed">
          {t(($) => $.analytics.telegram.noDelivery)}
        </Text>
        <SimpleGrid cols={{ base: 2, sm: 4 }}>
          <PeriodStatCard
            label={t(($) => $.analytics.report.sent)}
            current={current.sent}
            previous={previous.sent}
          />
          <PeriodStatCard
            label={t(($) => $.analytics.report.unconfirmed)}
            current={current.unconfirmed}
            previous={previous.unconfirmed}
          />
          <PeriodStatCard
            label={t(($) => $.analytics.report.unsubscribed)}
            current={current.unsubscribed}
            previous={previous.unsubscribed}
          />
          <PeriodStatCard
            label={t(($) => $.analytics.report.received)}
            current={current.received}
            previous={previous.received}
          />
        </SimpleGrid>
        <ClickFigures current={current.cohort} previous={previous.cohort} />
      </Stack>

      {current.sent === 0 ? (
        <ReportEmptyState title={t(($) => $.analytics.telegram.empty)} />
      ) : (
        <ReportSeriesChart
          label={t(($) => $.analytics.report.daily, {
            channel: t(($) => $.analytics.channels.telegram),
          })}
          points={report.timeseries}
          series={[
            { name: 'sent', label: t(($) => $.analytics.report.sent), color: 'blue.6' },
            { name: 'clicked', label: t(($) => $.analytics.report.clicked), color: 'grape.6' },
          ]}
        />
      )}

      <SurfaceFigures current={current.surfaces} previous={previous.surfaces} />
    </Stack>
  )
}
