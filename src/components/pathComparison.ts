import type { ComparisonDirection, PathComparison } from '../generated/site-orval/models.ts'

// What a comparison of a Split's path with the first says (ADR 0192), decided once for every screen
// that draws it: which words (by key), what the difference is measured in, how the status reads and
// in which colour, and whether an interval can be drawn. The component formats and words it.

export interface ComparisonView {
  // The Revenue per recipient's difference is money in the Reporting currency; the others are rates,
  // so their difference is in percentage points.
  measure: 'points' | 'amount'
  // The status, and the direction a significant difference goes: the badge says the direction when
  // there is one, else the status.
  status: PathComparison['status']
  direction: ComparisonDirection | undefined
  // Better is teal and worse is red; whatever is not significant is gray.
  color: 'teal' | 'red' | 'gray'
  // The interval as its bounds, or none while the test has no width to give.
  interval: { lower: number; upper: number } | null
}

const DIRECTION_COLOR = { better: 'teal', worse: 'red' } as const satisfies Record<
  ComparisonDirection,
  ComparisonView['color']
>

// The direction of a comparison that is judged, undefined before and when it is not significant.
export function significantDirection(comparison: PathComparison): ComparisonDirection | undefined {
  return comparison.status === 'significant' ? comparison.direction : undefined
}

// The colour of a direction, gray for none.
export function directionColor(
  direction: ComparisonDirection | undefined,
): ComparisonView['color'] {
  return direction === undefined ? 'gray' : DIRECTION_COLOR[direction]
}

export function comparisonView(comparison: PathComparison): ComparisonView {
  const direction = significantDirection(comparison)
  const { lower, upper } = comparison
  return {
    measure: comparison.figure === 'revenue_per_recipient' ? 'amount' : 'points',
    status: comparison.status,
    direction,
    color: directionColor(direction),
    interval: lower === undefined || upper === undefined ? null : { lower, upper },
  }
}
