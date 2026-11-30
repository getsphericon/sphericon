import { AreaChart, MatrixChart } from '@mantine/charts'
import type { MatrixChartCell } from '@mantine/charts'
import { ScrollArea, Stack, Text } from '@mantine/core'
import { IconChartBar } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { FigureConfidence, SiteAnalyticsPoint } from '../generated/site/types.gen.ts'
import { zWeekday } from '../generated/site/zod.gen.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { weekdayName } from '../utils/datetime.ts'
import { CenteredEmptyState } from './CenteredEmptyState.tsx'

const HOURS = Array.from({ length: 24 }, (_, hour) => String(hour))

export interface ChartOpen {
  confidence: FigureConfidence
  quantity: number
  confidenceLabel: string
}

export function HourChart({
  total,
  empty,
  cells,
}: {
  total: ReactNode
  empty: boolean
  cells: { hour: number; weekday: number; count: ChartOpen }[]
}) {
  const { t, i18n } = useTranslation()
  if (empty) {
    return (
      <CenteredEmptyState icon={<IconChartBar />} title={t(($) => $.analytics.opensByHour.empty)} />
    )
  }

  const days = zWeekday.options.map((key) => weekdayName(key, i18n.language))
  // A cell of the report as the chart takes it: the hour is the column, the weekday the row. An
  // hour without opens is an empty cell, drawn in the theme's empty gray rather than the palest blue.
  const labels = new Map<MatrixChartCell, string>()
  const data = cells.map((cell) => {
    const point = {
      x: String(cell.hour),
      y: days[cell.weekday - 1] ?? '',
      value: cell.count.quantity || null,
    }
    labels.set(
      point,
      t(($) => $.analytics.opensByHour.cell, {
        day: point.y,
        hour: point.x.padStart(2, '0'),
        count: cell.count.quantity,
        confidence: cell.count.confidenceLabel,
      }),
    )
    return point
  })

  return (
    <Stack gap="xs">
      <Text size="sm">
        {t(($) => $.analytics.opensByHour.total)} {total}
      </Text>
      <Text size="sm" c="dimmed">
        {t(($) => $.analytics.opensByHour.note)}
      </Text>
      <ScrollArea>
        <MatrixChart
          aria-label={t(($) => $.analytics.nav.opensByHour)}
          data={data}
          xLabels={HOURS}
          yLabels={days}
          withXLabels
          withYLabels
          xLabelsPosition="top"
          xLabelsRotation={0}
          xLabelsHeight={24}
          yLabelsWidth={96}
          cellSize={26}
          colors={['blue.1', 'blue.3', 'blue.5', 'blue.7', 'blue.9']}
          withTooltip
          getTooltipLabel={(cell) => labels.get(cell)}
          getCellProps={(cell) => ({ 'aria-label': labels.get(cell) })}
        />
      </ScrollArea>
    </Stack>
  )
}

export function EngagementChart({
  points,
}: {
  points: (Omit<SiteAnalyticsPoint, 'opened'> & { count: ChartOpen })[]
}) {
  const { t } = useTranslation()
  const { formatDay, formatNumber } = useFormat()
  const marks = new Map(points.map(({ count }) => [count.confidence, count.confidenceLabel]))
  const data = points.map(({ count, ...point }) => ({
    ...point,
    [count.confidence]: count.quantity,
  }))
  return (
    <AreaChart
      h={260}
      data={data}
      dataKey="date"
      xAxisProps={{ tickFormatter: formatDay }}
      valueFormatter={formatNumber}
      withLegend
      curveType="monotone"
      series={[
        { name: 'sent', label: t(($) => $.analytics.series.sent), color: 'blue.6' },
        ...[...marks].map(([name, mark]) => ({
          name,
          label: t(($) => $.analytics.series.opened, { confidence: mark }),
          color: 'teal.6',
        })),
        {
          name: 'clicked',
          label: t(($) => $.analytics.series.clicked),
          color: 'grape.6',
        },
        {
          name: 'untracked',
          label: t(($) => $.analytics.series.untracked),
          color: 'gray.5',
        },
      ]}
    />
  )
}
