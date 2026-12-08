import { CompositeChart } from '@mantine/charts'
import { Stack, Text } from '@mantine/core'
import type { DataGridColumnDef } from '@mantine/data-grid'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import type {
  SiteAnalyticsChannel,
  SiteAnalyticsChannelFigures,
  SiteAnalyticsOverview,
  SiteAnalyticsOverviewChannel,
  SiteAnalyticsRange,
} from '../../generated/site/types.gen.ts'
import { useAnalyticsChannelNames } from '../../hooks/useAnalyticsChannelNames.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { analyticsReportRoutes } from '../../utils/analyticsReports.ts'
import type { PeriodChange } from './analytics/periodChange.ts'
import { clickRateChange, usePeriodComparison } from './analytics/periodChange.ts'

// The color of each Channel's part of the stacked series: a Channel the contract gains fails the
// type until it has one.
const channelColors = {
  email: 'blue.6',
  telegram: 'cyan.6',
  sms: 'teal.6',
} as const satisfies Record<SiteAnalyticsChannel, string>

// The counts of a row, which the totals row sums too; the click rate is a row's alone.
type Count = Exclude<keyof SiteAnalyticsChannelFigures, 'clickRate'>

// PeriodFigure is one figure of the table: its value in the range, and under it its value in the
// period before with the change since, as a report's card shows it (usePeriodComparison), but
// without the period's name: the table names it once, above it, rather than in every cell.
function PeriodFigure({ range, ...figure }: PeriodChange & { range: SiteAnalyticsRange }) {
  const { formatNumber, formatPercent } = useFormat()
  const { comparisonOf } = usePeriodComparison(range)
  const comparison = comparisonOf(figure)
  const format = figure.percent ? formatPercent : formatNumber
  return (
    <Stack gap={0} align="flex-end">
      <Text size="sm" fw={500}>
        {format(figure.current)}
      </Text>
      <Text size="xs" c="dimmed">
        {format(figure.previous)}
        {comparison.change === null ? null : ` (${comparison.change})`}
      </Text>
    </Stack>
  )
}

// ChannelTable is the overview's table of Channels (ADR 0211): a row per Channel with what every
// Channel has, each figure with the previous period under it, and the totals of the counts with no
// rate, since a rate over several Channels moves with their mix. Each Channel's name leads to its
// report. Under it, each Channel's sent per Report day, stacked, with the clicked of them all.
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
  const { formatDay, formatNumber } = useFormat()
  const { totals } = overview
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

  // One point per Report day: each Channel's sent under its own key, and the clicked of them all.
  const points = (overview.channels[0]?.timeseries ?? []).map((point, day) => ({
    date: point.date,
    clicked: overview.channels.reduce((sum, row) => sum + (row.timeseries[day]?.clicked ?? 0), 0),
    ...Object.fromEntries(overview.channels.map((row) => [row.channel, row.timeseries[day]?.sent])),
  }))

  return (
    <Stack gap="md">
      <Text size="xs" c="dimmed">
        {t(($) => $.overview.channels.previous[range])}
      </Text>
      <DataTable
        striped
        // Each column as wide as its figures, and a figure's line of the period before wraps when
        // they do not all fit: neither is cut off, and the table never scrolls sideways.
        tableLayout="auto"
        textOverflow="wrap"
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
          countColumn(
            'sent',
            t(($) => $.analytics.report.sent),
          ),
          countColumn(
            'tracked',
            t(($) => $.analytics.report.tracked),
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
      <CompositeChart
        h={220}
        data={points}
        dataKey="date"
        xAxisProps={{ tickFormatter: formatDay }}
        valueFormatter={formatNumber}
        withLegend
        withDots={false}
        // The Channels' bars share one stack, so a day's height is everything it sent.
        barProps={{ stackId: 'sent' }}
        series={[
          ...overview.channels.map((row) => ({
            name: row.channel,
            label: channelNames[row.channel],
            color: channelColors[row.channel],
            type: 'bar' as const,
          })),
          {
            name: 'clicked',
            label: t(($) => $.analytics.report.clicked),
            color: 'grape.6',
            type: 'line' as const,
          },
        ]}
      />
    </Stack>
  )
}
