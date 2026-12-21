import { Group, SimpleGrid, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { hasOpens } from '../../../../components/openFigure/hasOpens.ts'
import { MachineOpensLine } from '../../../../components/openFigure/MachineOpensLine.tsx'
import { EmailEngagementChart } from '../../../../components/openFigure/OpenFigureChart.tsx'
import { PageHeader } from '../../../../components/PageHeader.tsx'
import { AnchorLink } from '../../../../components/RouterLink.tsx'
import { getSiteAnalyticsEmailReportSuspenseQueryOptions } from '../../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsRange } from '../../../../hooks/useAnalyticsRange.ts'
import { Route as deliverabilityRoute } from '../../../../routes/workspaces/$workspaceId/analytics/email/deliverability.tsx'
import { Route as emailReportRoute } from '../../../../routes/workspaces/$workspaceId/analytics/email/index.tsx'
import { Route as opensByHourRoute } from '../../../../routes/workspaces/$workspaceId/analytics/email/opens-by-hour.tsx'
import { PeriodStatCard } from '../PeriodStatCard.tsx'
import { ReportBoundary } from '../ReportBoundary.tsx'
import { ReportEmptyState } from '../ReportEmptyState.tsx'
import { ClickFigures, SurfaceFigures } from '../SharedFigures.tsx'

// EmailReportPage is the email report (ADR 0211): what the Workspace's emails did over the window,
// with the period before it under every figure. Opens by hour and Deliverability are its pages.
export function EmailReportPage() {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader
        title={t(($) => $.analytics.report.title, {
          channel: t(($) => $.analytics.channels.email),
        })}
      />
      <ReportBoundary>
        <EmailReport />
      </ReportBoundary>
    </>
  )
}

function EmailReport() {
  const { t } = useTranslation()
  const { workspaceId } = emailReportRoute.useParams()
  const range = useAnalyticsRange()
  const report = useSuspenseQuery(
    getSiteAnalyticsEmailReportSuspenseQueryOptions(workspaceId, { range }),
  ).data
  const { current, previous } = report

  return (
    <Stack gap="xl">
      <Group gap="md">
        <AnchorLink to={opensByHourRoute.to} params={{ workspaceId }} search={{ range }} size="sm">
          {t(($) => $.analytics.nav.opensByHour)}
        </AnchorLink>
        <AnchorLink
          to={deliverabilityRoute.to}
          params={{ workspaceId }}
          search={{ range }}
          size="sm"
        >
          {t(($) => $.analytics.nav.deliverability)}
        </AnchorLink>
      </Group>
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
            label={t(($) => $.analytics.email.bounced)}
            current={current.bounced}
            previous={previous.bounced}
          />
          <PeriodStatCard
            label={t(($) => $.analytics.email.complained)}
            current={current.complained}
            previous={previous.complained}
          />
        </SimpleGrid>
        <ClickFigures current={current.cohort} previous={previous.cohort} />
        <SimpleGrid cols={{ base: 2, sm: 4 }}>
          <PeriodStatCard
            label={t(($) => $.analytics.email.opened)}
            current={current.opened}
            previous={previous.opened}
          >
            <MachineOpensLine figure={current.machineOpened} />
          </PeriodStatCard>
          <PeriodStatCard
            label={t(($) => $.analytics.email.openRate)}
            current={current.openRate}
            previous={previous.openRate}
            percent
            comparable={previous.cohort.tracked > 0}
          />
          <PeriodStatCard
            label={t(($) => $.analytics.email.clickToOpenRate)}
            current={current.clickToOpenRate}
            previous={previous.clickToOpenRate}
            percent
            comparable={hasOpens(previous.opened)}
          />
        </SimpleGrid>
      </Stack>

      {current.sent === 0 ? (
        <ReportEmptyState title={t(($) => $.analytics.email.empty)} />
      ) : (
        <EmailEngagementChart points={report.timeseries} />
      )}

      <SurfaceFigures current={current.surfaces} previous={previous.surfaces} />
    </Stack>
  )
}
