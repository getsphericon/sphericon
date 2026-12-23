import { round } from 'es-toolkit'

import { numberFormat } from './intlFormats.ts'
import { formatPercent } from './percent.ts'

// The change of a figure from the previous period, as a share of the size of the previous one
// (0.5 for half as many again): an amount that rose from a negative net revenue (refunds only) is
// a rise. Null when the previous period had none, where no share exists. Shared by the Automation
// report and the overview.
export function changeFrom(current: number, previous: number): number | null {
  if (previous === 0) {
    return null
  }
  return (current - previous) / Math.abs(previous)
}

// The change of a 0–1 rate from the previous period in percentage points, signed, the unit left to
// the caller: 20% to 30% is +10. A share of the earlier rate (+50%) would read as fifty points next
// to a figure that is itself a percentage, and would have none from a rate of zero.
export function formatPointChange(current: number, previous: number, locale: string): string {
  return formatPoints((current - previous) * 100, locale)
}

// A difference already in percentage points, signed.
export function formatPoints(points: number, locale: string): string {
  return numberFormat(locale, {
    maximumFractionDigits: 1,
    signDisplay: 'exceptZero',
  }).format(points)
}

// The change from the previous period as a signed percentage, or null when it has no share.
export function formatChange(current: number, previous: number, locale: string): string | null {
  const change = changeFrom(current, previous)
  return change === null ? null : formatPercent(change, locale, 'exceptZero')
}

// A change a figure shows as a Mantine `Stat.Diff`: the number it decides its direction by, and
// what the number is. `value` is rounded to what the display shows (a share to two decimals of a
// percent, points to one), so a change that reads as 0 is announced as none, not as a rise.
export interface Change {
  value: number
  // A rate's change is in percentage points, a count's or an amount's a share of the earlier one.
  points: boolean
}

// The change from the previous period as a share, or null when it has no share.
export function shareChange(current: number, previous: number): Change | null {
  const share = changeFrom(current, previous)
  return share === null ? null : { value: round(share, 4) || 0, points: false }
}

// The change of a 0–1 rate in percentage points.
export function pointsChange(current: number, previous: number): Change {
  return { value: round((current - previous) * 100, 1) || 0, points: true }
}
