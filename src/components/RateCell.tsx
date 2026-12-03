import { Stack, Text } from '@mantine/core'
import type { ReactNode } from 'react'

// A rate over the counts it is made of (ADR 0011): the rate on top and "<numerator> / <denominator>"
// under it, so a small figure reads as small. The caller words the rate (a percentage, or what
// stands in for an undefined one, dimmed), formats the counts in its own locale (a signed-in page
// through useFormat, the Staff console through its own format) and adds any line under the counts.
export function RateCell({
  counts,
  formatNumber,
  rate,
  dimmed = false,
  align,
  children,
}: {
  counts: { numerator: number; denominator: number }
  formatNumber: (value: number) => string
  rate: string
  dimmed?: boolean
  align?: 'flex-end'
  children?: ReactNode
}) {
  return (
    <Stack gap={0} align={align}>
      <Text size="sm" {...(dimmed && { c: 'dimmed' })}>
        {rate}
      </Text>
      <Text size="xs" c="dimmed">
        {`${formatNumber(counts.numerator)} / ${formatNumber(counts.denominator)}`}
      </Text>
      {children}
    </Stack>
  )
}
