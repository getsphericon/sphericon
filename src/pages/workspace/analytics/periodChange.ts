import { useTranslation } from 'react-i18next'

import type {
  OpenCount,
  OpenRate,
  SiteAnalyticsChannelFigures,
} from '../../../generated/site-orval/models.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { periodDays } from '../../../utils/reportPeriod.ts'
import type { ReportPeriod } from '../../../utils/reportPeriod.ts'

// OpenValue is an open figure (ADR 0189): only its own component (OpenFigure) reads its value and
// shows its change, beside its confidence.
type OpenValue = OpenCount | OpenRate

// PeriodChange is a figure of the range and of the period before it: a number, or an open figure.
export interface PeriodChange<T extends number | OpenValue = number> {
  // The figure of the range, and of as many Report days just before it.
  current: T
  previous: T
  // A rate (0–1): its change is in percentage points.
  percent?: boolean
  // False when the previous period has no rate to compare with (its denominator was zero): there
  // is no change.
  comparable?: boolean
}

// ComparedFigure is a figure a report compares with the period before, either kind.
export type ComparedFigure = PeriodChange | PeriodChange<OpenValue>

const isOpen = (figure: ComparedFigure): figure is PeriodChange<OpenValue> =>
  typeof figure.current === 'object'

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

// usePeriodComparison is the line under a figure of a report: its value in the period before,
// named by its length, and the change since. It knows no Channel and no page, and takes the period from
// its caller, since the overview reads it outside the analytics section. comparisonOf builds a
// card's comparison of a figure; an open figure's change is left to OpenFigure, handed the figure
// to change to.
export function usePeriodComparison(period: ReportPeriod) {
  const { t } = useTranslation()
  const change = usePeriodChange()
  const label = t(($) => $.overview.previous, { count: periodDays(period) })
  return {
    comparisonOf: (figure: ComparedFigure) => {
      if (isOpen(figure)) {
        const { current, previous, comparable = true } = figure
        return { label, value: previous, change: null, changeTo: comparable ? current : undefined }
      }
      return { label, value: figure.previous, change: change(figure) }
    },
  }
}
