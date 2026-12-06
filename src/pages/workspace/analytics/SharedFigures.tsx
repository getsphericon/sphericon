import { SimpleGrid, Stack, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type {
  SiteAnalyticsClickCohort,
  SiteAnalyticsSurfaces,
} from '../../../generated/site/types.gen.ts'
import { PeriodStatCard } from './PeriodStatCard.tsx'

// The figures every Channel's report shows (ADR 0211), each with the previous period under it.
// They know no Channel: a report hands them its periods' figures.

// SurfaceFigures is what a Channel sent by the surface that asked for it.
export function SurfaceFigures({
  current,
  previous,
}: {
  current: SiteAnalyticsSurfaces
  previous: SiteAnalyticsSurfaces
}) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={4}>{t(($) => $.analytics.report.bySurface)}</Title>
      <SimpleGrid cols={{ base: 1, sm: 3 }}>
        <PeriodStatCard
          label={t(($) => $.analytics.report.broadcast)}
          current={current.broadcast}
          previous={previous.broadcast}
        />
        <PeriodStatCard
          label={t(($) => $.analytics.report.automation)}
          current={current.automation}
          previous={previous.automation}
        />
        <PeriodStatCard
          label={t(($) => $.analytics.report.transactional)}
          current={current.transactional}
          previous={previous.transactional}
        />
      </SimpleGrid>
    </Stack>
  )
}

// ClickFigures is a Channel's send cohort: its tracked messages, their clicks and the click rate,
// and the untracked messages beside them, which no rate counts.
export function ClickFigures({
  current,
  previous,
}: {
  current: SiteAnalyticsClickCohort
  previous: SiteAnalyticsClickCohort
}) {
  const { t } = useTranslation()
  return (
    <SimpleGrid cols={{ base: 2, sm: 4 }}>
      <PeriodStatCard
        label={t(($) => $.analytics.report.tracked)}
        current={current.tracked}
        previous={previous.tracked}
      />
      <PeriodStatCard
        label={t(($) => $.analytics.report.clicked)}
        current={current.clicked}
        previous={previous.clicked}
      />
      <PeriodStatCard
        label={t(($) => $.analytics.report.clickRate)}
        current={current.clickRate}
        previous={previous.clickRate}
        percent
        comparable={previous.tracked > 0}
      />
      <PeriodStatCard
        label={t(($) => $.analytics.report.untracked)}
        current={current.untracked}
        previous={previous.untracked}
      />
    </SimpleGrid>
  )
}
