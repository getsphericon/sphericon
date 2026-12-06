import { useTranslation } from 'react-i18next'

import { StatCard } from '../../../components/StatCard.tsx'
import { useAnalyticsRange } from '../../../hooks/useAnalyticsRange.ts'
import { useFormat } from '../../../hooks/useFormat.ts'

interface PeriodStatCardProps {
  label: string
  // The figure of the range, and of as many Report days just before it.
  current: number
  previous: number
  // A rate (0–1): shown as a percentage, its change in percentage points.
  percent?: boolean
  // False when the previous period has no rate to compare with (its denominator was zero): the
  // previous figure shows without a change.
  comparable?: boolean
}

// PeriodStatCard is a figure of a Channel's report with the previous period under it and the
// change since. It knows no Channel: the report hands it its figures and label.
export function PeriodStatCard({
  label,
  current,
  previous,
  percent = false,
  comparable = true,
}: PeriodStatCardProps) {
  const { t } = useTranslation()
  const range = useAnalyticsRange()
  const { formatChange, formatPointChange } = useFormat()
  function change() {
    if (!comparable) {
      return null
    }
    return percent
      ? t(($) => $.overview.pointChange, { change: formatPointChange(current, previous) })
      : formatChange(current, previous)
  }
  return (
    <StatCard
      label={label}
      value={current}
      percent={percent}
      comparison={{
        label: t(($) => $.overview.previous[range]),
        value: previous,
        change: change(),
      }}
    />
  )
}
