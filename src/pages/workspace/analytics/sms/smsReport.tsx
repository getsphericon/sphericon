import { SimpleGrid, Stack, Table, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../../../components/PageHeader.tsx'
import type { SiteAnalyticsSmsPeriod } from '../../../../generated/site-orval/models.ts'
import { getSiteAnalyticsSmsReportSuspenseQueryOptions } from '../../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsRange } from '../../../../hooks/useAnalyticsRange.ts'
import { useFormat } from '../../../../hooks/useFormat.ts'
import { Route as smsRoute } from '../../../../routes/workspaces/$workspaceId/analytics/sms.tsx'
import { PeriodStatCard } from '../PeriodStatCard.tsx'
import { ReportBoundary } from '../ReportBoundary.tsx'
import { ReportEmptyState } from '../ReportEmptyState.tsx'
import { ReportSeriesChart } from '../ReportSeriesChart.tsx'
import { ClickFigures, SurfaceFigures } from '../SharedFigures.tsx'

// SmsReportPage is the SMS report (ADR 0211): what the Workspace's texts did over the window, with
// the period before it under every figure. SMS has no opens and no bounces, so it shows none.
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
  const range = useAnalyticsRange()
  const report = useSuspenseQuery(
    getSiteAnalyticsSmsReportSuspenseQueryOptions(workspaceId, { range }),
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
      <UndeliveredCodes period={current} />
    </Stack>
  )
}

// UndeliveredCodes is the undelivered texts of the range split by the code their provider
// reported, which tells a dead number from carrier filtering.
function UndeliveredCodes({ period }: { period: SiteAnalyticsSmsPeriod }) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  if (period.undeliveredCodes.length === 0) {
    return null
  }
  return (
    <Stack gap="xs">
      <Title order={2}>{t(($) => $.analytics.sms.reasons)}</Title>
      <Text size="sm" c="dimmed">
        {t(($) => $.analytics.sms.reasonsNote)}
      </Text>
      <Table>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>{t(($) => $.analytics.sms.code)}</Table.Th>
            <Table.Th ta="right">{t(($) => $.analytics.sms.texts)}</Table.Th>
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>
          {period.undeliveredCodes.map(({ code, messages }) => (
            <Table.Tr key={code ?? ''}>
              <Table.Td>{code ?? t(($) => $.analytics.sms.noCode)}</Table.Td>
              <Table.Td ta="right">{formatNumber(messages)}</Table.Td>
            </Table.Tr>
          ))}
        </Table.Tbody>
      </Table>
    </Stack>
  )
}
