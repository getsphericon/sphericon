import { Group, Stack, Text } from '@mantine/core'
import { usePrefetchQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import {
  getSiteAnalyticsNewPeopleSuspenseQueryOptions,
  getSiteAnalyticsOverviewSuspenseQueryOptions,
  getSiteAnalyticsRevenueSuspenseQueryOptions,
} from '../../generated/site-orval/site-analytics/site-analytics.ts'
import { Route as summaryRoute } from '../../routes/workspaces/$workspaceId/analytics/summary.tsx'
import { OVERVIEW_PERIOD } from '../../utils/reportPeriod.ts'
import { ChannelTable } from './ChannelTable.tsx'
import { ContactsCard } from './ContactsCard.tsx'
import { FigureCards } from './FigureCard.tsx'
import { RevenueBlock } from './RevenueBlock.tsx'
import { SECTION_GAP } from './sectionGap.ts'

// Figures is the Channels, audience and revenue of the overview's period, each block only once it
// has something to show: the Channels from the first row the overview answers (a Channel with a live
// Integration, or one that sent in the period or the one before), the audience from the first
// Contact, the revenue from the first Order. A new Workspace sees none, rather than a wall of zeros.
// Every figure of the period has the previous period under it, with the change since; the number of
// the Contacts is a snapshot and has none.
function Figures({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  // The cards' new people and revenue start with the overview, not after it: nothing loaded before
  // the overview says whether the Workspace has Contacts, so one with none costs two cheap reads.
  usePrefetchQuery(getSiteAnalyticsNewPeopleSuspenseQueryOptions(workspaceId, OVERVIEW_PERIOD))
  usePrefetchQuery(getSiteAnalyticsRevenueSuspenseQueryOptions(workspaceId, OVERVIEW_PERIOD))
  const overview = useSuspenseQuery(
    getSiteAnalyticsOverviewSuspenseQueryOptions(workspaceId, OVERVIEW_PERIOD),
  ).data
  const { contacts, channels } = overview
  const periodName = (
    <Text size="sm" c="dimmed">
      {t(($) => $.analytics.range[OVERVIEW_PERIOD.range])}
    </Text>
  )
  const cards = (
    <FigureCards>
      <ContactsCard workspaceId={workspaceId} period={OVERVIEW_PERIOD} overview={overview} />
      <RevenueBlock workspaceId={workspaceId} period={OVERVIEW_PERIOD} />
    </FigureCards>
  )
  if (channels.length === 0) {
    return (
      <Stack gap="md">
        {contacts.total > 0 && <Group justify="flex-end">{periodName}</Group>}
        {cards}
      </Stack>
    )
  }
  return (
    <Stack gap={SECTION_GAP}>
      <Stack component="section" gap="sm">
        <PageHeader order={2} title={t(($) => $.overview.channels.title)}>
          <Group gap="md">
            {periodName}
            <AnchorLink
              to={summaryRoute.to}
              params={{ workspaceId }}
              search={OVERVIEW_PERIOD}
              size="sm"
            >
              {t(($) => $.overview.otherDates)}
            </AnchorLink>
          </Group>
        </PageHeader>
        <ChannelTable overview={overview} workspaceId={workspaceId} period={OVERVIEW_PERIOD} />
      </Stack>
      {cards}
    </Stack>
  )
}

// FiguresBlock is the overview's Channels, audience and revenue over its one period.
export function FiguresBlock({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.overview.figuresLoadError)}>
      <Figures workspaceId={workspaceId} />
    </QueryBoundary>
  )
}
