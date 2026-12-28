import { Badge, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { PathComparison, WorkspaceResultComparison } from '../generated/site-orval/models.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { comparisonView, directionColor, significantDirection } from './pathComparison.ts'

// The widest the bar draws and how tall: its scale is symmetric around zero, the middle.
const BAR_WIDTH = 160
const BAR_HEIGHT = 12

// A path of a Split against the first on one figure (ADR 0192), as every screen shows it and the one
// reader of its `status` and `difference` (ast-grep path-comparison-reading): the estimate, the
// interval as a bar around zero, the status and, once the difference is significant, which way it
// goes. What it says is decided in comparisonView; this words and formats it. The Revenue per
// recipient's difference is money in the Reporting currency the screen names, a dash without one.
export function PathComparisonFigure({
  comparison,
  currency,
}: {
  comparison: PathComparison
  currency?: string | null
}) {
  const { t } = useTranslation()
  const { formatPointChange, formatMoney } = useFormat()
  const view = comparisonView(comparison)
  const { direction, status } = view
  const show = (value: number) => {
    if (view.measure === 'points') {
      return formatPointChange(value, 0)
    }
    return currency === undefined || currency === null ? '-' : formatMoney(value, currency)
  }
  const { difference, lower, upper } = comparison
  return (
    <Stack gap={4}>
      <Group gap="xs" wrap="nowrap">
        <Text size="sm" variant="strong">
          {t(($) => $.automations.comparison.figures[comparison.figure])}
        </Text>
        <Text size="sm" variant="strong">
          {view.measure === 'amount'
            ? t(($) => $.automations.comparison.perRecipient, { value: show(difference) })
            : t(($) => $.automations.comparison.points, { value: show(difference) })}
        </Text>
        <Badge variant="light" color={view.color}>
          {status === 'significant' && direction !== undefined
            ? t(($) => $.automations.comparison.significant[direction])
            : t(($) => $.automations.comparison.status[status])}
        </Badge>
      </Group>
      <IntervalBar
        difference={difference}
        lower={lower}
        upper={upper}
        label={
          view.interval === null
            ? t(($) => $.automations.comparison.noInterval)
            : t(
                ($) =>
                  view.measure === 'amount'
                    ? $.automations.comparison.intervalAmount
                    : $.automations.comparison.interval,
                { lower: show(view.interval.lower), upper: show(view.interval.upper) },
              )
        }
      />
    </Stack>
  )
}

// A path of a Split against the first on a Result (ADR 0404): the difference of the two shares and
// its interval, drawn as the others are but in grey, and never a status, so no badge.
export function ResultComparisonFigure({ comparison }: { comparison: WorkspaceResultComparison }) {
  const { t } = useTranslation()
  const { formatPointChange } = useFormat()
  const { difference, lower, upper } = comparison
  return (
    <Stack gap={4}>
      <Text size="sm">
        {t(($) => $.automations.comparison.points, { value: formatPointChange(difference, 0) })}
      </Text>
      <IntervalBar
        difference={difference}
        lower={lower}
        upper={upper}
        tickColor="var(--mantine-color-gray-6)"
        label={
          lower === undefined || upper === undefined
            ? t(($) => $.automations.comparison.noInterval)
            : t(($) => $.automations.comparison.interval, {
                lower: formatPointChange(lower, 0),
                upper: formatPointChange(upper, 0),
              })
        }
      />
    </Stack>
  )
}

// The mark a path's node on the canvas carries once its difference is significant: better or
// worse than the first path, nothing before.
export function PathComparisonMark({ comparison }: { comparison: PathComparison }) {
  const { t } = useTranslation()
  const direction = significantDirection(comparison)
  if (direction === undefined) {
    return null
  }
  return (
    <Badge size="xs" variant="light" color={directionColor(direction)}>
      {t(($) => $.automations.comparison.significant[direction])}
    </Badge>
  )
}

// The interval as a bar and the estimate as a tick on it, zero in the middle. It is drawn by hand
// because @mantine/charts has no mark of an interval around zero (its bars and lines plot series on
// axes), and a 160px inline mark is not a chart of the data: the scale reaches the
// farthest of the interval, the estimate and zero. An interval with no bounds draws the tick alone.
function IntervalBar({
  difference,
  lower,
  upper,
  label,
  tickColor = 'var(--mantine-color-blue-6)',
}: {
  difference: number
  lower: number | undefined
  upper: number | undefined
  label: string
  tickColor?: string
}) {
  const reach = Math.max(Math.abs(difference), Math.abs(lower ?? 0), Math.abs(upper ?? 0)) * 1.1
  const at = (value: number) =>
    reach === 0 ? BAR_WIDTH / 2 : BAR_WIDTH / 2 + (value / reach) * (BAR_WIDTH / 2)
  const from = lower === undefined ? undefined : at(lower)
  const to = upper === undefined ? undefined : at(upper)
  return (
    <svg role="img" aria-label={label} width={BAR_WIDTH} height={BAR_HEIGHT}>
      {from !== undefined && to !== undefined && (
        <rect
          x={from}
          y={BAR_HEIGHT / 4}
          width={to - from}
          height={BAR_HEIGHT / 2}
          fill="var(--mantine-color-gray-4)"
        />
      )}
      <line
        x1={BAR_WIDTH / 2}
        x2={BAR_WIDTH / 2}
        y1={0}
        y2={BAR_HEIGHT}
        stroke="var(--mantine-color-dimmed)"
      />
      <line
        x1={at(difference)}
        x2={at(difference)}
        y1={1}
        y2={BAR_HEIGHT - 1}
        stroke={tickColor}
        strokeWidth={3}
      />
    </svg>
  )
}
