import { Stack, Text } from '@mantine/core'
import type { DataGridColumnDef } from '@mantine/data-grid'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { RevenuePerRecipientFigure } from '../../components/RevenuePerRecipientFigure.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import type {
  SiteAnalyticsChannel,
  SiteAnalyticsChannelFigures,
  SiteAnalyticsOverview,
  SiteAnalyticsOverviewChannel,
  SiteAnalyticsRange,
  SiteAnalyticsRevenuePeriod,
  RevenuePerRecipient,
} from '../../generated/site-orval/models.ts'
import { getSiteAnalyticsRevenueSuspenseQueryOptions } from '../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsChannelNames } from '../../hooks/useAnalyticsChannelNames.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { analyticsReportRoutes } from '../../utils/analyticsReports.ts'
import type { PeriodChange } from './analytics/periodChange.ts'
import { clickRateChange, usePeriodComparison } from './analytics/periodChange.ts'

// creditedOf is what a period credited through the Channel, zero when its split names none.
const creditedOf = (period: SiteAnalyticsRevenuePeriod, channel: SiteAnalyticsChannel) =>
  period.creditedByChannel.find((part) => part.channel === channel)?.credited ?? 0

// The counts of a row, which the totals row sums too; the click rate and the Revenue per recipient
// are a row's alone.
type Count = Exclude<keyof SiteAnalyticsChannelFigures, 'clickRate' | 'revenuePerRecipient'>

// PeriodFigure is one figure of the table: its value in the range, and under it its value in the
// period before with the change since, as a report's card shows it (usePeriodComparison), but
// without the period's name: the table names it once, above it, rather than in every cell.
// An amount of money comes with its own format.
function PeriodFigure({
  range,
  formatValue,
  ...figure
}: PeriodChange & { range: SiteAnalyticsRange; formatValue?: (value: number) => string }) {
  const { formatNumber, formatPercent } = useFormat()
  const { comparisonOf } = usePeriodComparison(range)
  const comparison = comparisonOf(figure)
  const format = formatValue ?? (figure.percent ? formatPercent : formatNumber)
  return (
    <Stack gap={0} align="flex-end">
      <Text size="sm" variant="strong">
        {format(figure.current)}
      </Text>
      <Text size="xs" c="dimmed">
        {format(figure.previous)}
        {comparison.change === null ? null : ` (${comparison.change})`}
      </Text>
    </Stack>
  )
}

// PerRecipientFigure is a Channel's Revenue per recipient in the table: the period's, and the
// previous period's under it, each as every screen shows the figure (RevenuePerRecipientFigure).
// It has no change since: a hyphen on either side would have none to show.
function PerRecipientFigure({
  current,
  previous,
}: {
  current: RevenuePerRecipient
  previous: RevenuePerRecipient
}) {
  return (
    <Stack gap={0} align="flex-end">
      <Text component="div" size="sm" variant="strong" ta="end">
        <RevenuePerRecipientFigure figure={current} />
      </Text>
      <Text component="div" size="xs" c="dimmed" ta="end">
        <RevenuePerRecipientFigure figure={previous} />
      </Text>
    </Stack>
  )
}

// ChannelTable is the overview's table of Channels (ADR 0211): a row per Channel with what every
// Channel has, each figure with the previous period under it, and the totals of the counts with no
// rate, since a rate over several Channels moves with their mix. Each Channel's name leads to its
// report. Once the Workspace has sent its first Order, the row leads with its revenue (ADR 0262):
// the revenue credited through the Channel (the split RevenueBlock reads too), with the credited
// total under it, and the Revenue per recipient of its send cohort, which has no total. The send
// cohort's size, tracked, is the Channel report's: the table shows no column of it.
export function ChannelTable({
  overview,
  workspaceId,
  range,
}: {
  overview: SiteAnalyticsOverview
  workspaceId: string
  range: SiteAnalyticsRange
}) {
  const { t } = useTranslation()
  const channelNames = useAnalyticsChannelNames()
  const { formatMoney } = useFormat()
  const { totals } = overview
  const revenue = useSuspenseQuery(
    getSiteAnalyticsRevenueSuspenseQueryOptions(workspaceId, { range }),
  ).data
  const currency = revenue.reportingCurrency
  // A Workspace that sends no Orders has no revenue column, as it has no revenue block.
  const revenueColumns: DataGridColumnDef<SiteAnalyticsOverviewChannel>[] =
    revenue.firstOrderAt === null || currency === null
      ? []
      : [
          {
            id: 'revenue',
            header: t(($) => $.overview.channels.revenue),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => (
              <PeriodFigure
                current={creditedOf(revenue.current, row.channel)}
                previous={creditedOf(revenue.previous, row.channel)}
                range={range}
                formatValue={(amount) => formatMoney(amount, currency)}
              />
            ),
            footer: () => (
              <PeriodFigure
                current={revenue.current.credited}
                previous={revenue.previous.credited}
                range={range}
                formatValue={(amount) => formatMoney(amount, currency)}
              />
            ),
          },
          {
            id: 'revenuePerRecipient',
            header: t(($) => $.messageRevenue.perRecipient),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => (
              <PerRecipientFigure
                current={row.current.revenuePerRecipient}
                previous={row.previous.revenuePerRecipient}
              />
            ),
          },
        ]
  const channelReport = (row: (typeof overview.channels)[number]) =>
    linkOptions({
      to: analyticsReportRoutes[row.channel].to,
      params: { workspaceId },
      search: { range },
    })

  const countColumn = (
    count: Count,
    header: string,
  ): DataGridColumnDef<SiteAnalyticsOverviewChannel> => ({
    id: count,
    header,
    meta: { align: 'end' },
    cell: ({ row: { original: row } }) => (
      <PeriodFigure current={row.current[count]} previous={row.previous[count]} range={range} />
    ),
    footer: () => (
      <PeriodFigure
        current={totals.current[count]}
        previous={totals.previous[count]}
        range={range}
      />
    ),
  })

  return (
    <Stack gap="md">
      <Text size="xs" c="dimmed">
        {t(($) => $.overview.channels.previous[range])}
      </Text>
      <DataTable
        striped
        data={overview.channels}
        rowClick={{ link: channelReport }}
        columns={[
          {
            accessorKey: 'channel',
            header: t(($) => $.overview.channels.channel),
            cell: ({ row: { original: row } }) => (
              <RowLink link={channelReport(row)}>{channelNames[row.channel]}</RowLink>
            ),
            footer: t(($) => $.overview.channels.total),
          },
          ...revenueColumns,
          countColumn(
            'sent',
            t(($) => $.analytics.report.sent),
          ),
          countColumn(
            'clicked',
            t(($) => $.analytics.report.clicked),
          ),
          {
            id: 'clickRate',
            header: t(($) => $.analytics.report.clickRate),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => (
              <PeriodFigure {...clickRateChange(row.current, row.previous)} range={range} />
            ),
          },
          countColumn(
            'unsubscribed',
            t(($) => $.analytics.report.unsubscribed),
          ),
        ]}
      />
      <Text size="xs" c="dimmed">
        {t(($) => $.overview.channels.note)}
      </Text>
      {revenueColumns.length > 0 && (
        <Text size="xs" c="dimmed">
          {t(($) => $.overview.channels.revenueNote)}
        </Text>
      )}
    </Stack>
  )
}
