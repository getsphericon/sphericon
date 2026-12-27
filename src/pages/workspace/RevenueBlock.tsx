import { BarChart } from '@mantine/charts'
import { Alert, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ChartFigure } from '../../components/ChartFigure.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import type { SiteAnalyticsRevenuePeriod } from '../../generated/site-orval/models.ts'
import { getSiteAnalyticsRevenueSuspenseQueryOptions } from '../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsChannelNames } from '../../hooks/useAnalyticsChannelNames.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useReportSteps } from '../../hooks/useReportSteps.ts'
import { Route as settingsRoute } from '../../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import type { ReportPeriod } from '../../utils/reportPeriod.ts'
import { usePeriodComparison } from './analytics/periodChange.ts'
import { Figure, FigureCard, ShareBars } from './FigureCard.tsx'

// creditedShare is the part of a period's revenue credited to messages, or null when the period had
// no revenue to share out.
const creditedShare = ({ total, credited }: SiteAnalyticsRevenuePeriod) =>
  Number(total) > 0 ? Number(credited) / Number(total) : null

// RevenueCard is the period's revenue once the Workspace has sent its first Order, and nothing
// before: a Workspace that sends no Orders never sees the block. A Reporting currency chosen before
// any Order does not make it appear. Orders in another currency are named, as they count in no sum.
// Each figure has the previous period under it, with the change since. Under them the total is split
// into what each Channel was credited and what no message was.
function RevenueCard({ workspaceId, period }: { workspaceId: string; period: ReportPeriod }) {
  const { t } = useTranslation()
  const { formatMoney, formatNumber, formatPercent } = useFormat()
  const channelNames = useAnalyticsChannelNames()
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
  // The total as a number, for the shares and the bars: a figure is shown from the exact string.
  const total = Number(current.total)
  // moneyComparison is an amount's comparison, the amount before shown in the currency.
  const moneyComparison = (now: string, before: string) => ({
    ...comparisonOf({ current: Number(now), previous: Number(before) }),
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

  // What the total is made of: each Channel's credited revenue, the largest first, then what no
  // message was credited with. A refund of an earlier period's Order can leave a Channel below zero:
  // its amount says so, and its bar is empty. A period with no revenue has nothing to split.
  const parts = [
    ...current.creditedByChannel
      .map(({ channel, credited }) => ({
        key: channel,
        label: channelNames[channel],
        amount: Number(credited),
        color: 'teal.6',
      }))
      .toSorted((a, b) => b.amount - a.amount),
    {
      key: 'uncredited',
      label: t(($) => $.overview.revenue.uncredited),
      amount: total - Number(current.credited),
      color: 'gray.5',
    },
  ].filter(({ amount }) => total > 0 && amount !== 0)

  return (
    <FigureCard
      title={t(($) => $.overview.revenue.title)}
      figure={
        <>
          <Figure
            size="md"
            label={t(($) => $.overview.revenue.total)}
            value={formatMoney(current.total, currency)}
            comparison={moneyComparison(current.total, previous.total)}
          />
          {current.orders > 0 && (
            <ChartFigure label={t(($) => $.overview.revenue.daily)}>
              <BarChart
                h={120}
                data={revenue.series.map((step) => ({ ...step, amount: Number(step.amount) }))}
                {...axis}
                withYAxis={false}
                gridAxis="none"
                valueFormatter={(amount) => formatMoney(amount, currency)}
                series={[
                  { name: 'amount', label: t(($) => $.overview.revenue.total), color: 'teal.6' },
                ]}
              />
            </ChartFigure>
          )}
        </>
      }
      breakdown={
        <Stack gap="md">
          <Group grow align="flex-start" wrap="nowrap">
            <Figure
              label={t(($) => $.overview.revenue.credited)}
              value={formatShare(share)}
              comparison={shareComparison}
            />
            <Figure
              label={t(($) => $.overview.revenue.orders)}
              value={formatNumber(current.orders)}
              comparison={{
                ...comparisonOf({ current: current.orders, previous: previous.orders }),
                value: formatNumber(previous.orders),
              }}
            />
          </Group>
          <ShareBars
            shares={parts.map(({ amount, ...part }) => ({
              ...part,
              value: formatMoney(amount, currency),
              share: Math.max(0, amount / total),
              percent: formatPercent(amount / total),
            }))}
          />
        </Stack>
      }
    >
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
    </FigureCard>
  )
}

// RevenueBlock is the revenue of the orders sent to Sphericon over the page's period, on the overview
// and in the Summary report. It shows no skeleton while it loads: most Workspaces send no Orders, and for them the block is not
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
    <QueryBoundary fallback={null} errorTitle={t(($) => $.overview.revenue.loadError)}>
      <RevenueCard workspaceId={workspaceId} period={period} />
    </QueryBoundary>
  )
}
