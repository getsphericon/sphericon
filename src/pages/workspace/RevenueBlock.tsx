import { BarChart } from '@mantine/charts'
import { Alert, Card, SimpleGrid, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { StatCard } from '../../components/StatCard.tsx'
import { siteAnalyticsRevenueOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteAnalyticsChannel,
  SiteAnalyticsRange,
  SiteAnalyticsRevenuePeriod,
} from '../../generated/site/types.gen.ts'
import { useAnalyticsChannelNames } from '../../hooks/useAnalyticsChannelNames.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as settingsRoute } from '../../routes/workspaces/$workspaceId/settings/index.tsx'
import { usePeriodComparison } from './analytics/periodChange.ts'

// creditedShare is the part of a period's revenue credited to messages, or null when the period had
// no revenue to share out.
const creditedShare = (period: SiteAnalyticsRevenuePeriod) =>
  period.total > 0 ? period.credited / period.total : null

// creditedOf is what a period credited through the Channel, zero when its split names none.
const creditedOf = (period: SiteAnalyticsRevenuePeriod, channel: SiteAnalyticsChannel) =>
  period.creditedByChannel.find((part) => part.channel === channel)?.credited ?? 0

// RevenueCard is the period's revenue once the Workspace has sent its first Order, and nothing
// before: a Workspace that sends no Orders never sees the block. A Reporting currency chosen before
// any Order does not make it appear. Orders in another currency are named, as they count in no sum.
// Each figure has the previous period under it, with the change since. The credited part is split
// by the Channel of the click each Order is credited to, one card per Channel the period names.
function RevenueCard({ workspaceId, range }: { workspaceId: string; range: SiteAnalyticsRange }) {
  const { t } = useTranslation()
  const channelNames = useAnalyticsChannelNames()
  const { formatMoney, formatPercent } = useFormat()
  const { comparisonOf } = usePeriodComparison(range)
  // formatShare is a credited share as a percentage, or a dash for a period with no revenue.
  const formatShare = (share: number | null) => (share === null ? '–' : formatPercent(share))
  const revenue = useSuspenseQuery(
    siteAnalyticsRevenueOptions({ path: { workspaceId }, query: { range } }),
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
    <Card withBorder padding="lg">
      <Stack gap="sm">
        <Title order={4}>{t(($) => $.overview.revenue.title)}</Title>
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
        <SimpleGrid cols={{ base: 1, sm: current.creditedByChannel.length }}>
          {current.creditedByChannel.map((part) => {
            const before = creditedOf(previous, part.channel)
            return (
              <StatCard
                key={part.channel}
                label={t(($) => $.overview.revenue.creditedThrough, {
                  channel: channelNames[part.channel],
                })}
                value={formatMoney(part.credited, currency)}
                comparison={moneyComparison(part.credited, before)}
              >
                <Text size="sm">
                  {t(($) => $.overview.revenue.creditedOrders, { count: part.creditedOrders })}
                </Text>
              </StatCard>
            )
          })}
        </SimpleGrid>
        {current.orders > 0 && (
          <BarChart
            h={160}
            data={revenue.series}
            dataKey="date"
            valueFormatter={(amount) => formatMoney(amount, currency)}
            series={[
              { name: 'amount', label: t(($) => $.overview.revenue.total), color: 'teal.6' },
            ]}
          />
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
    </Card>
  )
}

// RevenueBlock is the overview's revenue of the orders sent to Sphericon for the page's period. It
// shows no skeleton while it loads: most Workspaces send no Orders, and for them the block is not
// there at all.
export function RevenueBlock({
  workspaceId,
  range,
}: {
  workspaceId: string
  range: SiteAnalyticsRange
}) {
  const { t } = useTranslation()
  return (
    <QueryBoundary key={range} fallback={null} errorTitle={t(($) => $.overview.revenue.loadError)}>
      <RevenueCard workspaceId={workspaceId} range={range} />
    </QueryBoundary>
  )
}
