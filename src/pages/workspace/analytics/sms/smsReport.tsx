import { SimpleGrid, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../../../components/PageHeader.tsx'
import { getSiteAnalyticsSmsReportSuspenseQueryOptions } from '../../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsPeriod } from '../../../../hooks/useAnalyticsPeriod.ts'
import { Route as smsRoute } from '../../../../routes/workspaces/$workspaceId/analytics/sms.tsx'
import { PeriodStatCard } from '../PeriodStatCard.tsx'
import { ReportBoundary } from '../ReportBoundary.tsx'
import { ReportEmptyState } from '../ReportEmptyState.tsx'
import { ReportSeriesChart } from '../ReportSeriesChart.tsx'
import { ClickFigures, SurfaceFigures } from '../SharedFigures.tsx'
import { UndeliveredCodes } from '../UndeliveredCodes.tsx'

// SmsReportPage is the SMS report (ADR 0211): what the Workspace's texts did over the period, with
// the one before it under every figure. SMS has no opens and no bounces, so it shows none.
export function SmsReportPage() {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader
        title={t(($) => $.analytics.report.title, { channel: t(($) => $.analytics.channels.sms) })}
      />
      <ReportBoundary>
        <SmsReport />
      </ReportBoundary>
    </>
  )
}

function SmsReport() {
  const { t } = useTranslation()
  const { workspaceId } = smsRoute.useParams()
  const period = useAnalyticsPeriod()
  const report = useSuspenseQuery(
    getSiteAnalyticsSmsReportSuspenseQueryOptions(workspaceId, period),
  ).data
  const { current, previous } = report

  return (
    <Stack gap="xl">
      <Stack gap="xs">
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
            label={t(($) => $.analytics.sms.delivered)}
            current={current.delivered}
            previous={previous.delivered}
          />
          <PeriodStatCard
            label={t(($) => $.analytics.sms.undelivered)}
            current={current.undelivered}
            previous={previous.undelivered}
          />
          <PeriodStatCard
            label={t(($) => $.analytics.sms.undeliveredRate)}
            current={current.undeliveredRate}
            previous={previous.undeliveredRate}
            percent
            comparable={previous.sent > 0}
          />
        </SimpleGrid>
        <ClickFigures current={current.cohort} previous={previous.cohort} />
        <SimpleGrid cols={{ base: 2, sm: 4 }}>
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
      </Stack>

      {current.sent === 0 ? (
        <ReportEmptyState title={t(($) => $.analytics.sms.empty)} />
      ) : (
        <ReportSeriesChart
          label={t(($) => $.analytics.report.daily, {
            channel: t(($) => $.analytics.channels.sms),
          })}
          points={report.timeseries}
          series={[
            { name: 'sent', label: t(($) => $.analytics.report.sent), color: 'blue.6' },
            { name: 'clicked', label: t(($) => $.analytics.report.clicked), color: 'grape.6' },
            { name: 'undelivered', label: t(($) => $.analytics.sms.undelivered), color: 'red.6' },
          ]}
        />
      )}

      <SurfaceFigures current={current.surfaces} previous={previous.surfaces} />
      <UndeliveredCodes
        codes={current.undeliveredCodes}
        title={t(($) => $.analytics.sms.reasons)}
        note={t(($) => $.analytics.sms.reasonsNote)}
        counted={t(($) => $.analytics.sms.texts)}
      />
    </Stack>
  )
}
