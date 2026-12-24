import { LineChart } from '@mantine/charts'

import { ChartFigure } from '../../../components/ChartFigure.tsx'
import { useFormat } from '../../../hooks/useFormat.ts'

// A series the chart draws: a numeric figure of each point, with its label and color.
export interface ReportSeries<P> {
  name: Extract<keyof P, string>
  label: string
  color: string
}

// ReportSeriesChart draws a Channel's report by Report day, one line per series it is handed. It
// knows no Channel: the report picks its figures.
export function ReportSeriesChart<P extends { date: string }>({
  label,
  points,
  series,
}: {
  label: string
  points: P[]
  series: ReportSeries<P>[]
}) {
  const { formatDay, formatNumber } = useFormat()
  return (
    <ChartFigure label={label}>
      <LineChart
        h={260}
        data={points}
        dataKey="date"
        xAxisProps={{ tickFormatter: formatDay }}
        valueFormatter={formatNumber}
        withLegend
        curveType="monotone"
        series={series}
      />
    </ChartFigure>
  )
}
