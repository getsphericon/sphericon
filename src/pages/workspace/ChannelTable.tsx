import { CompositeChart } from '@mantine/charts'
import { Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import type {
  SiteAnalyticsChannel,
  SiteAnalyticsChannelFigures,
  SiteAnalyticsOverview,
  SiteAnalyticsOverviewChannel,
  SiteAnalyticsRange,
} from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { analyticsReportRoutes } from '../../utils/analyticsReports.ts'
import { useAnalyticsChannelNames } from './analytics/channelNames.ts'
import { usePeriodChange } from './analytics/periodChange.ts'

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
// period before with the change since.
function PeriodFigure({
  current,
  previous,
  previousLabel,
  percent = false,
  comparable = true,
}: {
  current: number
  previous: number
  previousLabel: string
  percent?: boolean
  comparable?: boolean
}) {
  const { formatNumber, formatPercent } = useFormat()
  const change = usePeriodChange()({ current, previous, percent, comparable })
  const format = percent ? formatPercent : formatNumber
  return (
    <Stack gap={0} align="flex-end">
      <Text size="sm" fw={500}>
        {format(current)}
      </Text>
      <Text size="xs" c="dimmed">
        {previousLabel}: {format(previous)}
        {change === null ? null : ` (${change})`}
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
  const previousLabel = t(($) => $.overview.previous[range])
  const { totals } = overview

  const countColumn = (count: Count, title: string) => ({
    accessor: count,
    title,
    textAlign: 'right' as const,
    render: (row: SiteAnalyticsOverviewChannel) => (
      <PeriodFigure
        current={row.current[count]}
        previous={row.previous[count]}
        previousLabel={previousLabel}
      />
    ),
    footer: (
      <PeriodFigure
        current={totals.current[count]}
        previous={totals.previous[count]}
        previousLabel={previousLabel}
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
      <DataTable
        withTableBorder
        striped
        records={overview.channels}
        idAccessor="channel"
        columns={[
          {
            accessor: 'channel',
            title: t(($) => $.overview.channels.channel),
            render: (row) => (
              <AnchorLink
                to={analyticsReportRoutes[row.channel].to}
                params={{ workspaceId }}
                search={{ range }}
                fw={500}
              >
                {channelNames[row.channel]}
              </AnchorLink>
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
            accessor: 'clickRate',
            title: t(($) => $.analytics.report.clickRate),
            textAlign: 'right',
            render: (row) => (
              <PeriodFigure
                current={row.current.clickRate}
                previous={row.previous.clickRate}
                previousLabel={previousLabel}
                percent
                comparable={row.previous.tracked > 0}
              />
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
