import { Badge, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { PathComparison } from '../generated/site/types.gen.ts'
import { useFormat } from '../hooks/useFormat.ts'

// The widest the bar draws and how tall: its scale is symmetric around zero, the middle.
const BAR_WIDTH = 160
const BAR_HEIGHT = 12

// A path of a Split against the first on one figure (ADR 0192), as every screen shows it and the one
// reader of its `status` and `difference` (ast-grep path-comparison-reading): the estimate in
// percentage points, the interval as a bar around zero, the status and, once the difference is
// significant, which way it goes. While collecting, the estimate and the interval are still shown,
// said not to be judged yet. The Revenue per recipient's difference is money, not points: in the
// Reporting currency the screen names, a hyphen without one.
export function PathComparisonFigure({
  comparison,
  currency,
}: {
  comparison: PathComparison
  currency?: string | null
}) {
  const { t } = useTranslation()
  const { formatPointChange, formatMoney } = useFormat()
  const { difference, lower, upper, status, direction } = comparison
  const money = comparison.figure === 'revenue_per_recipient'
  const show = (value: number) => {
    if (!money) {
      return formatPointChange(value, 0)
    }
    return currency === undefined || currency === null ? '-' : formatMoney(value, currency)
  }
  return (
    <Stack gap={4}>
      <Group gap="xs" wrap="nowrap">
        <Text size="sm" fw={500}>
          {t(($) => $.automations.comparison.figures[comparison.figure])}
        </Text>
        <Text size="sm" fw={700}>
          {money
            ? t(($) => $.automations.comparison.perRecipient, { value: show(difference) })
            : t(($) => $.automations.comparison.points, { value: show(difference) })}
        </Text>
        <Badge variant="light" color={statusColor(status, direction)}>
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
          lower === undefined || upper === undefined
            ? t(($) => $.automations.comparison.noInterval)
            : t(
                ($) =>
                  money
                    ? $.automations.comparison.intervalAmount
                    : $.automations.comparison.interval,
                { lower: show(lower), upper: show(upper) },
              )
        }
      />
    </Stack>
  )
}

// The mark a path's node on the canvas carries once its difference is significant: better or
// worse than the first path, nothing before.
export function PathComparisonMark({ comparison }: { comparison: PathComparison }) {
  const { t } = useTranslation()
  if (comparison.status !== 'significant' || comparison.direction === undefined) {
    return null
  }
  return (
    <Badge size="xs" variant="light" color={comparison.direction === 'better' ? 'teal' : 'red'}>
      {t(($) => $.automations.comparison.significant[comparison.direction ?? 'better'])}
    </Badge>
  )
}

function statusColor(status: PathComparison['status'], direction: PathComparison['direction']) {
  if (status !== 'significant') {
    return 'gray'
  }
  return direction === 'worse' ? 'red' : 'teal'
}

// The interval as a bar and the estimate as a tick on it, zero in the middle: the scale reaches the
// farthest of the interval, the estimate and zero. An interval with no bounds draws the tick alone.
function IntervalBar({
  difference,
  lower,
  upper,
  label,
}: {
  difference: number
  lower: number | undefined
  upper: number | undefined
  label: string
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
        stroke="var(--mantine-color-blue-6)"
        strokeWidth={3}
      />
    </svg>
  )
}
