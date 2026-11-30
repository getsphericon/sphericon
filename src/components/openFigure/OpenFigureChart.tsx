import { AreaChart, MatrixChart } from '@mantine/charts'
import type { MatrixChartCell } from '@mantine/charts'
import { ScrollArea, Stack, Text } from '@mantine/core'
import { IconChartBar } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import type {
  OpenCount,
  SiteAnalyticsOpensByHour,
  SiteAnalyticsPoint,
} from '../../generated/site/types.gen.ts'
import { zWeekday } from '../../generated/site/zod.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { weekdayName } from '../../utils/datetime.ts'
import { CenteredEmptyState } from '../CenteredEmptyState.tsx'
import { OpenFigure } from './OpenFigure.tsx'
import { useOpenFigureConfidence } from './useOpenFigureConfidence.ts'

const HOURS = Array.from({ length: 24 }, (_, hour) => String(hour))

// The marks of a chart's open figures, each once: a series names the confidence of its points.
function useMarks() {
  const label = useOpenFigureConfidence()
  return (figures: OpenCount[]) => [...new Set(figures.map(({ confidence }) => label(confidence)))]
}

// OpensByHourChart draws the opens-by-hour report: the hour is the column, the weekday the row,
// and every cell's label names the confidence of its count.
export function OpensByHourChart({ report }: { report: SiteAnalyticsOpensByHour }) {
  const { t, i18n } = useTranslation()
  const label = useOpenFigureConfidence()
  if (report.opens.value === 0) {
    return (
      <CenteredEmptyState icon={<IconChartBar />} title={t(($) => $.analytics.opensByHour.empty)} />
    )
  }

  const days = zWeekday.options.map((key) => weekdayName(key, i18n.language))
  // An hour without opens is an empty cell, drawn in the theme's empty gray rather than the
  // palest blue.
  const labels = new Map<MatrixChartCell, string>()
  const data = report.cells.map(({ hour, weekday, opens }) => {
    const point = {
      x: String(hour),
      y: days[weekday - 1] ?? '',
      value: opens.value || null,
    }
    labels.set(
      point,
      t(($) => $.analytics.opensByHour.cell, {
        day: point.y,
        hour: point.x.padStart(2, '0'),
        count: opens.value,
        confidence: label(opens.confidence),
      }),
    )
    return point
  })

  return (
    <Stack gap="xs">
      <Text size="sm">
        {t(($) => $.analytics.opensByHour.total)} <OpenFigure figure={report.opens} />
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

// EmailEngagementChart draws the analytics series by Report day, its opened series named with
// the confidence of its counts.
export function EmailEngagementChart({ points }: { points: SiteAnalyticsPoint[] }) {
  const { t } = useTranslation()
  const { formatDay, formatNumber } = useFormat()
  const marks = useMarks()(points.map(({ opened }) => opened))
  const data = points.map(({ opened, ...point }) => ({ ...point, opened: opened.value }))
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
        {
          name: 'opened',
          label: t(($) => $.analytics.series.opened, { confidence: marks.join(', ') }),
          color: 'teal.6',
        },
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
