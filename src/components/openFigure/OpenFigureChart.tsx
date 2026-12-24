import { LineChart, MatrixChart } from '@mantine/charts'
import type { MatrixChartCell } from '@mantine/charts'
import { ScrollArea, Stack, Text } from '@mantine/core'
import { IconChartBar } from '@tabler/icons-react'
import { range, uniq } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import { Weekday as zWeekday } from '../../generated/site-orval/forms.ts'
import type {
  FigureConfidence,
  SiteAnalyticsEmailPoint,
  SiteAnalyticsOpensByHour,
} from '../../generated/site-orval/models.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useReportSteps } from '../../hooks/useReportSteps.ts'
import { weekdayName } from '../../utils/datetime.ts'
import { CenteredEmptyState } from '../CenteredEmptyState.tsx'
import { ChartFigure } from '../ChartFigure.tsx'
import { Icon } from '../Icon.tsx'
import { OpenFigure } from './OpenFigure.tsx'
import { useOpenFigureConfidence } from './useOpenFigureConfidence.ts'

const HOURS = range(24).map(String)

// OpensByHourChart draws the opens-by-hour report: the hour is the column, the weekday the row,
// and every cell's label names the confidence of its count.
export function OpensByHourChart({ report }: { report: SiteAnalyticsOpensByHour }) {
  const { t, i18n } = useTranslation()
  const label = useOpenFigureConfidence()
  if (report.opens.value === 0) {
    return (
      <CenteredEmptyState
        icon={<Icon icon={IconChartBar} />}
        title={t(($) => $.analytics.opensByHour.empty)}
      />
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
      <ChartFigure label={t(($) => $.analytics.nav.opensByHour)}>
        <ScrollArea viewportProps={{ tabIndex: 0 }} scrollFade="x">
          <MatrixChart
            // Its own default names the grid in English.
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
            getCellProps={(cell) => ({ role: 'img', 'aria-label': labels.get(cell) })}
          />
        </ScrollArea>
      </ChartFigure>
    </Stack>
  )
}

// The key of the opened series of a confidence: one series for each confidence the counts carry.
function openedKey(confidence: FigureConfidence) {
  return `opened_${confidence}`
}

// EmailEngagementChart draws the email report's series by step, each opened series named with
// the confidence of its counts.
export function EmailEngagementChart({ points }: { points: SiteAnalyticsEmailPoint[] }) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const { axis } = useReportSteps()
  const label = useOpenFigureConfidence()
  const confidences = uniq(points.map(({ opened }) => opened.confidence))
  const data = points.map(({ opened, ...point }) => ({
    ...point,
    [openedKey(opened.confidence)]: opened.value,
  }))
  return (
    <ChartFigure
      label={t(($) => $.analytics.report.daily, { channel: t(($) => $.analytics.channels.email) })}
    >
      <LineChart
        h={260}
        data={data}
        {...axis}
        valueFormatter={formatNumber}
        withLegend
        curveType="monotone"
        series={[
          { name: 'sent', label: t(($) => $.analytics.report.sent), color: 'blue.6' },
          ...confidences.map((confidence) => ({
            name: openedKey(confidence),
            label: t(($) => $.analytics.series.opened, { confidence: label(confidence) }),
            color: 'teal.6',
          })),
          {
            name: 'clicked',
            label: t(($) => $.analytics.report.clicked),
            color: 'grape.6',
          },
        ]}
      />
    </ChartFigure>
  )
}
