import { SimpleGrid, Stack, Text } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../../../components/PageHeader.tsx'
import { StatCard } from '../../../../components/StatCard.tsx'
import type { SiteAnalyticsRevenue } from '../../../../generated/site-orval/models.ts'
import {
  getSiteAnalyticsRevenueSuspenseQueryOptions,
  getSiteAnalyticsWhatsAppReportSuspenseQueryOptions,
} from '../../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsPeriod } from '../../../../hooks/useAnalyticsPeriod.ts'
import { useFormat } from '../../../../hooks/useFormat.ts'
import { Route as whatsAppRoute } from '../../../../routes/workspaces/$workspaceId/analytics/whatsapp.tsx'
import { creditedOf } from '../../../../utils/creditedOf.ts'
import { usePeriodComparison } from '../periodChange.ts'
import { PeriodStatCard } from '../PeriodStatCard.tsx'
import { ReportBoundary } from '../ReportBoundary.tsx'
import { ReportEmptyState } from '../ReportEmptyState.tsx'
import { ReportSeriesChart } from '../ReportSeriesChart.tsx'
import { ClickFigures, SurfaceFigures } from '../SharedFigures.tsx'
import { UndeliveredCodes } from '../UndeliveredCodes.tsx'

// WhatsAppReportPage is the WhatsApp report (ADR 0211): what the Workspace's WhatsApp messages did
// over the period, with the one before it under every figure. A read is WhatsApp's own figure, no
// open, and has no rate: a person can switch read receipts off, which the page says in one line.
export function WhatsAppReportPage() {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader
        title={t(($) => $.analytics.report.title, {
          channel: t(($) => $.analytics.channels.whatsapp),
        })}
      />
      <ReportBoundary>
        <WhatsAppReport />
      </ReportBoundary>
    </>
  )
}

function WhatsAppReport() {
  const { t } = useTranslation()
  const { workspaceId } = whatsAppRoute.useParams()
  const period = useAnalyticsPeriod()
  const [{ data: report }, { data: revenue }] = useSuspenseQueries({
    queries: [
      getSiteAnalyticsWhatsAppReportSuspenseQueryOptions(workspaceId, period),
      getSiteAnalyticsRevenueSuspenseQueryOptions(workspaceId, period),
    ],
  })
  const { current, previous } = report

  return (
    <Stack gap="xl">
      <Stack gap="xs">
        <Text size="sm" c="dimmed">
          {t(($) => $.analytics.whatsapp.readReceipts)}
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
            label={t(($) => $.analytics.whatsapp.delivered)}
            current={current.delivered}
            previous={previous.delivered}
          />
          <PeriodStatCard
            label={t(($) => $.analytics.whatsapp.read)}
            current={current.read}
            previous={previous.read}
          />
          <PeriodStatCard
            label={t(($) => $.analytics.whatsapp.undelivered)}
            current={current.undelivered}
            previous={previous.undelivered}
          />
          <PeriodStatCard
            label={t(($) => $.analytics.whatsapp.undeliveredRate)}
            current={current.undeliveredRate}
            previous={previous.undeliveredRate}
            percent
            comparable={previous.sent > 0}
          />
          <PeriodStatCard
            label={t(($) => $.analytics.whatsapp.failed)}
            current={current.failed}
            previous={previous.failed}
          />
          <PeriodStatCard
            label={t(($) => $.analytics.whatsapp.skipped)}
            current={current.skipped}
            previous={previous.skipped}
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
          <CreditedRevenue revenue={revenue} />
        </SimpleGrid>
      </Stack>

      {current.sent === 0 ? (
        <ReportEmptyState title={t(($) => $.analytics.whatsapp.empty)} />
      ) : (
        <ReportSeriesChart
          label={t(($) => $.analytics.report.daily, {
            channel: t(($) => $.analytics.channels.whatsapp),
          })}
          points={report.timeseries}
          series={[
            { name: 'sent', label: t(($) => $.analytics.report.sent), color: 'blue.6' },
            { name: 'clicked', label: t(($) => $.analytics.report.clicked), color: 'grape.6' },
            {
              name: 'undelivered',
              label: t(($) => $.analytics.whatsapp.undelivered),
              color: 'red.6',
            },
          ]}
        />
      )}

      <SurfaceFigures current={current.surfaces} previous={previous.surfaces} />
      <UndeliveredCodes
        codes={current.undeliveredCodes}
        title={t(($) => $.analytics.whatsapp.reasons)}
        note={t(($) => $.analytics.whatsapp.reasonsNote)}
        counted={t(($) => $.analytics.whatsapp.messages)}
      />
    </Stack>
  )
}

// CreditedRevenue is the revenue credited to clicks of WhatsApp messages, the same split the
// overview's table reads. A Workspace that sends no Orders has none, as it has no revenue block.
function CreditedRevenue({ revenue }: { revenue: SiteAnalyticsRevenue }) {
  const { t } = useTranslation()
  const { formatMoney } = useFormat()
  const { comparisonOf } = usePeriodComparison(useAnalyticsPeriod())
  const currency = revenue.reportingCurrency
  if (revenue.firstOrderAt === null || currency === null) {
    return null
  }
  const current = creditedOf(revenue.current, 'whatsapp')
  const previous = creditedOf(revenue.previous, 'whatsapp')
  return (
    <StatCard
      label={t(($) => $.analytics.whatsapp.revenue)}
      value={formatMoney(current, currency)}
      comparison={{
        ...comparisonOf({ current, previous }),
        value: formatMoney(previous, currency),
      }}
    />
  )
}
