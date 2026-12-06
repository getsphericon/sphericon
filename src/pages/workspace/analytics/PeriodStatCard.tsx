import { useTranslation } from 'react-i18next'

import { StatCard } from '../../../components/StatCard.tsx'
import { useAnalyticsRange } from '../../../hooks/useAnalyticsRange.ts'
import type { PeriodChange } from './periodChange.ts'
import { usePeriodChange } from './periodChange.ts'

// PeriodStatCard is a figure of a Channel's report with the previous period under it and the
// change since. It knows no Channel: the report hands it its figures and label.
export function PeriodStatCard({ label, ...figure }: PeriodChange & { label: string }) {
  const { t } = useTranslation()
  const range = useAnalyticsRange()
  const change = usePeriodChange()
  return (
    <StatCard
      label={label}
      value={figure.current}
      percent={figure.percent ?? false}
      comparison={{
        label: t(($) => $.overview.previous[range]),
        value: figure.previous,
        change: change(figure),
      }}
    />
  )
}
