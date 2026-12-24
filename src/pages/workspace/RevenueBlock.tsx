import { BarChart } from '@mantine/charts'
import { Alert, SimpleGrid, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ChartFigure } from '../../components/ChartFigure.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { StatCard } from '../../components/StatCard.tsx'
import type { SiteAnalyticsRevenuePeriod } from '../../generated/site-orval/models.ts'
import { getSiteAnalyticsRevenueSuspenseQueryOptions } from '../../generated/site-orval/site-analytics/site-analytics.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useReportSteps } from '../../hooks/useReportSteps.ts'
import { Route as settingsRoute } from '../../routes/workspaces/$workspaceId/settings/index.tsx'
import type { ReportPeriod } from '../../utils/reportPeriod.ts'
import { usePeriodComparison } from './analytics/periodChange.ts'

// creditedShare is the part of a period's revenue credited to messages, or null when the period had
// no revenue to share out.
const creditedShare = (period: SiteAnalyticsRevenuePeriod) =>
  period.total > 0 ? period.credited / period.total : null

// RevenueCard is the period's revenue once the Workspace has sent its first Order, and nothing
// before: a Workspace that sends no Orders never sees the block. A Reporting currency chosen before
// any Order does not make it appear. Orders in another currency are named, as they count in no sum.
// Each figure has the previous period under it, with the change since. The credited part split by
// Channel is a column of the Channels' table (ChannelTable).
function RevenueCard({ workspaceId, period }: { workspaceId: string; period: ReportPeriod }) {
  const { t } = useTranslation()
  const { formatMoney, formatPercent } = useFormat()
  const { axis } = useReportSteps()
  const { comparisonOf } = usePeriodComparison(period)
  // formatShare is a credited share as a percentage, or a dash for a period with no revenue.
  const formatShare = (share: number | null) => (share === null ? '-' : formatPercent(share))
  const revenue = useSuspenseQuery(
    getSiteAnalyticsRevenueSuspenseQueryOptions(workspaceId, period),
  ).data
  const currency = revenue.reportingCurrency
  if (revenue.firstOrderAt === null || currency === null) {
    return null
  }

  const { current, previous } = revenue
  // moneyComparison is an amount's comparison, the amount before shown in the currency.
  const moneyComparison = (now: number, before: number) => ({
    ...comparisonOf({ current: now, previous: before }),
    value: formatMoney(before, currency),
  })
  const share = creditedShare(current)
  const shareBefore = creditedShare(previous)
  // The credited share is a rate: it changes by percentage points, and not at all when either
  // period had no revenue to share out (its share stands at 0 only to be left uncompared).
  const shareComparison = {
    ...comparisonOf({
      current: share ?? 0,
      previous: shareBefore ?? 0,
      percent: true,
      comparable: share !== null && shareBefore !== null,
    }),
    value: formatShare(shareBefore),
  }

  return (
    <Stack component="section" gap="sm">
      <Title order={2}>{t(($) => $.overview.revenue.title)}</Title>
      <SimpleGrid cols={{ base: 1, sm: 3 }}>
        <StatCard
          label={t(($) => $.overview.revenue.total)}
          value={formatMoney(current.total, currency)}
          comparison={moneyComparison(current.total, previous.total)}
        />
        <StatCard
          label={t(($) => $.overview.revenue.credited)}
          value={formatShare(share)}
          comparison={shareComparison}
        />
        <StatCard
          label={t(($) => $.overview.revenue.orders)}
          value={current.orders}
          comparison={comparisonOf({ current: current.orders, previous: previous.orders })}
        />
      </SimpleGrid>
      {current.orders > 0 && (
        <ChartFigure label={t(($) => $.overview.revenue.daily)}>
          <BarChart
            h={160}
            data={revenue.series}
            {...axis}
            valueFormatter={(amount) => formatMoney(amount, currency)}
            series={[
              { name: 'amount', label: t(($) => $.overview.revenue.total), color: 'teal.6' },
            ]}
          />
        </ChartFigure>
      )}
      {current.otherCurrencyOrders.map((other) => (
        <Alert key={other.currency} color="yellow">
          <Text size="sm">
            {t(($) => $.overview.revenue.otherCurrency, {
              count: other.orders,
              currency: other.currency,
              reportingCurrency: currency,
            })}{' '}
            <AnchorLink to={settingsRoute.to} params={{ workspaceId }}>
              {t(($) => $.overview.revenue.changeCurrency)}
            </AnchorLink>
          </Text>
        </Alert>
      ))}
      <Text size="xs" c="dimmed">
        {t(($) => $.overview.revenue.note)}
      </Text>
    </Stack>
  )
}

// RevenueBlock is the overview's revenue of the orders sent to Sphericon for the page's period. It
// shows no skeleton while it loads: most Workspaces send no Orders, and for them the block is not
// there at all.
export function RevenueBlock({
  workspaceId,
  period,
}: {
  workspaceId: string
  period: ReportPeriod
}) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      resetKeys={[period]}
      fallback={null}
      errorTitle={t(($) => $.overview.revenue.loadError)}
    >
      <RevenueCard workspaceId={workspaceId} period={period} />
    </QueryBoundary>
  )
}
