import { Card, Text } from '@mantine/core'
import type { ReactNode } from 'react'

import type { OpenCount, OpenRate } from '../generated/site/types.gen.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { OpenFigure } from './openFigure/OpenFigure.tsx'

type Figure = number | string | OpenCount | OpenRate

// StatCard shows a single labelled metric. With `percent`, the value is
// rendered as a percentage (the value is a 0–1 ratio); otherwise as a count. A string value is
// already formatted by the caller (an amount in a currency) and shown as it is. A `comparison` is a
// line under the value: the figure of an earlier period, shown the way the value is, with its
// label and the change since.
// Shared by the broadcast report and the workspace analytics dashboard.
export function StatCard({
  label,
  value,
  percent = false,
  comparison,
  children,
}: {
  label: string
  value: Figure
  percent?: boolean
  children?: ReactNode
  comparison?: {
    label: string
    value: Figure
    change: string | null
    changeTo?: OpenCount | OpenRate | undefined
  }
}) {
  const { formatNumber, formatPercent } = useFormat()
  function figure(metric: Figure, changeTo?: OpenCount | OpenRate) {
    if (typeof metric === 'object') {
      return <OpenFigure figure={metric} percent={percent} changeTo={changeTo} />
    }
    if (typeof metric === 'number') {
      return percent ? formatPercent(metric) : formatNumber(metric)
    }
    return metric
  }
  return (
    <Card withBorder padding="md">
      <Text size="xs" c="dimmed" tt="uppercase">
        {label}
      </Text>
      <Text fw={700} size="xl">
        {figure(value)}
      </Text>
      {children}
      {comparison === undefined ? null : (
        <Text size="xs" c="dimmed">
          {comparison.label}: {figure(comparison.value, comparison.changeTo)}
          {comparison.change === null ? null : ` (${comparison.change})`}
        </Text>
      )}
    </Card>
  )
}
