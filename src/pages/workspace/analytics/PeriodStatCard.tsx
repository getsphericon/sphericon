import type { ReactNode } from 'react'

import { StatCard } from '../../../components/StatCard.tsx'
import { useAnalyticsPeriod } from '../../../hooks/useAnalyticsPeriod.ts'
import type { ComparedFigure } from './periodChange.ts'
import { usePeriodComparison } from './periodChange.ts'

// PeriodStatCard is a figure of a Channel's report with the previous period under it and the
// change since, and children under it. It knows no Channel: the report hands it its figures and
// label. An open figure of email's report (ADR 0189) is shown through OpenFigure, with its
// confidence.
export function PeriodStatCard({
  label,
  children,
  ...figure
}: ComparedFigure & { label: string; children?: ReactNode }) {
  const period = useAnalyticsPeriod()
  const { comparisonOf } = usePeriodComparison(period)
  return (
    <StatCard
      label={label}
      value={figure.current}
      percent={figure.percent ?? false}
      comparison={comparisonOf(figure)}
    >
      {children}
    </StatCard>
  )
}
