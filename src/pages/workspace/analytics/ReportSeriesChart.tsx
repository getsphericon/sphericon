import { LineChart } from '@mantine/charts'

import { ChartFigure } from '../../../components/ChartFigure.tsx'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useReportSteps } from '../../../hooks/useReportSteps.ts'

// A series the chart draws: a numeric figure of each point, with its label and color.
export interface ReportSeries<P> {
  name: Extract<keyof P, string>
  label: string
  color: string
}

// ReportSeriesChart draws a Channel's report by step, one line per series it is handed. It
// knows no Channel: the report picks its figures.
export function ReportSeriesChart<P extends { from: string; to: string }>({
  label,
  points,
  series,
}: {
  label: string
  points: P[]
  series: ReportSeries<P>[]
}) {
  const { formatNumber } = useFormat()
  const { axis } = useReportSteps()
  return (
    <ChartFigure label={label}>
      <LineChart
        h={260}
        data={points}
        {...axis}
        valueFormatter={formatNumber}
        withLegend
        curveType="monotone"
        series={series}
      />
    </ChartFigure>
  )
}
