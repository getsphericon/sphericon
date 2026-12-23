import { Card, Stat, Text } from '@mantine/core'
import { isValidElement, useId } from 'react'
import type { ReactElement, ReactNode } from 'react'

import type { OpenCount, OpenRate } from '../generated/site-orval/models.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { OpenFigure } from './openFigure/OpenFigure.tsx'

type Figure = number | string | OpenCount | OpenRate | ReactElement

// StatCard shows a single labelled metric. With `percent`, the value is
// rendered as a percentage (the value is a 0–1 ratio); otherwise as a count. A string value is
// already formatted by the caller (an amount in a currency) and shown as it is, as is the element of
// a figure drawn by its own component (Revenue per recipient). A `comparison` is a
// line under the value: the figure of an earlier period, shown the way the value is, with its
// label and the change since.
// Shared by the broadcast report and the workspace analytics dashboard. The card is an article named
// by its label, so its figures are told apart from another card's that read alike.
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
  const labelId = useId()
  function figure(metric: Figure, changeTo?: OpenCount | OpenRate) {
    if (isValidElement(metric)) {
      return metric
    }
    if (typeof metric === 'object') {
      return <OpenFigure figure={metric} percent={percent} changeTo={changeTo} />
    }
    if (typeof metric === 'number') {
      return percent ? formatPercent(metric) : formatNumber(metric)
    }
    return metric
  }
  return (
    <Card component="article" withBorder padding="md" aria-labelledby={labelId}>
      <Stat size="xs">
        <Stat.Label id={labelId}>{label}</Stat.Label>
        <Stat.Value>
          <div>{figure(value)}</div>
        </Stat.Value>
        {children}
        {comparison === undefined ? null : (
          <Text size="xs" c="dimmed">
            {comparison.label}: {figure(comparison.value, comparison.changeTo)}
            {comparison.change === null ? null : ` (${comparison.change})`}
          </Text>
        )}
      </Stat>
    </Card>
  )
}
