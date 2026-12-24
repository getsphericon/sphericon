import type { SiteReportStep } from '../generated/site-orval/models.ts'
import { useFormat } from './useFormat.ts'

// useReportSteps names the steps of a report's series, each a Report day or a week of a long period
// (ADR 0377), and gives a chart of them its axis: a tick is the step's first day, and the tooltip
// names all of the step.
export function useReportSteps() {
  const { formatDay } = useFormat()
  const nameOf = ({ from, to }: SiteReportStep) =>
    from === to ? formatDay(from) : `${formatDay(from)} – ${formatDay(to)}`
  return {
    nameOf,
    axis: {
      dataKey: 'from',
      xAxisProps: { tickFormatter: formatDay },
      tooltipProps: {
        labelFormatter: (_: unknown, points: readonly { payload?: SiteReportStep }[]) => {
          const step = points[0]?.payload
          return step && nameOf(step)
        },
      },
    },
  }
}
