import { useTranslation } from 'react-i18next'

import { useFormat } from '../../../hooks/useFormat.ts'

export interface PeriodChange {
  // The figure of the range, and of as many Report days just before it.
  current: number
  previous: number
  // A rate (0–1): its change is in percentage points.
  percent?: boolean
  // False when the previous period has no rate to compare with (its denominator was zero): there
  // is no change.
  comparable?: boolean
}

// usePeriodChange is how a figure of a report changed since the period before: a count by its
// percentage, a rate by its percentage points, and nothing for a rate the previous period had none
// of. It knows no Channel and no page.
export function usePeriodChange() {
  const { t } = useTranslation()
  const { formatChange, formatPointChange } = useFormat()
  return ({ current, previous, percent = false, comparable = true }: PeriodChange) => {
    if (!comparable) {
      return null
    }
    return percent
      ? t(($) => $.overview.pointChange, { change: formatPointChange(current, previous) })
      : formatChange(current, previous)
  }
}
