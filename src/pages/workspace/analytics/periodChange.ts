import { useTranslation } from 'react-i18next'

import type {
  OpenCount,
  OpenRate,
  SiteAnalyticsChannelFigures,
  SiteAnalyticsRange,
} from '../../../generated/site/types.gen.ts'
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

// OpenPeriodChange is an open figure (ADR 0189) of the range and of the period before it, whose
// change only its own component shows (OpenFigure), beside its confidence.
export interface OpenPeriodChange {
  current: OpenCount | OpenRate
  previous: OpenCount | OpenRate
  percent?: boolean
  comparable?: boolean
}

// clickRateChange is a click rate of the range and of the period before it. The rate is over the
// tracked messages, so a previous period that tracked none has no rate to compare with.
export function clickRateChange(
  current: Pick<SiteAnalyticsChannelFigures, 'clickRate'>,
  previous: Pick<SiteAnalyticsChannelFigures, 'clickRate' | 'tracked'>,
): PeriodChange {
  return {
    current: current.clickRate,
    previous: previous.clickRate,
    percent: true,
    comparable: previous.tracked > 0,
  }
}

// usePeriodChange is how a figure of a report changed since the period before: a count by its
// percentage, a rate by its percentage points, and nothing for a rate the previous period had none
// of.
function usePeriodChange() {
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

// usePeriodComparison is the line under a figure of a report: its value in the period before,
// named by range, and the change since. It knows no Channel and no page, and takes the range from
// its caller, since the overview reads it outside the analytics section. An open figure's change is
// left to OpenFigure, handed the figure to change to.
export function usePeriodComparison(range: SiteAnalyticsRange) {
  const { t } = useTranslation()
  const change = usePeriodChange()
  const label = t(($) => $.overview.previous[range])
  return {
    of: (figure: PeriodChange) => ({ label, value: figure.previous, change: change(figure) }),
    ofOpen: ({ current, previous, comparable = true }: OpenPeriodChange) => ({
      label,
      value: previous,
      change: null,
      changeTo: comparable ? current : undefined,
    }),
  }
}
