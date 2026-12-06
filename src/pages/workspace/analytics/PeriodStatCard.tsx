import type { ReactNode } from 'react'

import { StatCard } from '../../../components/StatCard.tsx'
import { useAnalyticsRange } from '../../../hooks/useAnalyticsRange.ts'
import type { OpenPeriodChange, PeriodChange } from './periodChange.ts'
import { usePeriodComparison } from './periodChange.ts'

// PeriodStatCard is a figure of a Channel's report with the previous period under it and the
// change since. It knows no Channel: the report hands it its figures and label.
export function PeriodStatCard({ label, ...figure }: PeriodChange & { label: string }) {
  const range = useAnalyticsRange()
  const { of } = usePeriodComparison(range)
  return (
    <StatCard
      label={label}
      value={figure.current}
      percent={figure.percent ?? false}
      comparison={of(figure)}
    />
  )
}

// OpenPeriodStatCard is an open figure of email's report (ADR 0189) the same way: the card shows
// it through OpenFigure, with its confidence, and children under it.
export function OpenPeriodStatCard({
  label,
  children,
  ...figure
}: OpenPeriodChange & { label: string; children?: ReactNode }) {
  const range = useAnalyticsRange()
  const { ofOpen } = usePeriodComparison(range)
  return (
    <StatCard
      label={label}
      value={figure.current}
      percent={figure.percent ?? false}
      comparison={ofOpen(figure)}
    >
      {children}
    </StatCard>
  )
}
