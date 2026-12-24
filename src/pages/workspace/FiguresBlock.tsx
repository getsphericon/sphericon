import { Stack } from '@mantine/core'
import { usePrefetchQuery, useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import {
  getSiteAnalyticsNewPeopleSuspenseQueryOptions,
  getSiteAnalyticsOverviewSuspenseQueryOptions,
} from '../../generated/site-orval/site-analytics/site-analytics.ts'
import type { ReportPeriod } from '../../utils/reportPeriod.ts'
import { ChannelTable } from './ChannelTable.tsx'
import { ContactsCard } from './ContactsCard.tsx'
import { SECTION_GAP } from './sectionGap.ts'

interface FiguresProps {
  workspaceId: string
  period: ReportPeriod
  // periodControl picks the period; it is shown above the blocks, and not at all when there is no
  // block, so a new Workspace sees no control over nothing.
  periodControl: ReactNode
}

// Figures is the period's Channels and audience, each block only once it has something to show:
// the Channels from the first row the overview answers (a Channel with a live Integration, or one
// that sent in the period or the one before), the audience from the first Contact. A new Workspace
// sees neither, rather than a wall of zeros. Every figure of the period has the previous period
// under it, with the change since; the number of the Contacts is a snapshot and has none.
function Figures({ workspaceId, period, periodControl }: FiguresProps) {
  const { t } = useTranslation()
  // The Contacts card's new people start with the overview, not after it: nothing loaded before the
  // overview says whether the Workspace has Contacts, so a Workspace with none costs one cheap read.
  usePrefetchQuery(getSiteAnalyticsNewPeopleSuspenseQueryOptions(workspaceId, period))
  const overview = useSuspenseQuery(
    getSiteAnalyticsOverviewSuspenseQueryOptions(workspaceId, period),
  ).data
  const { contacts, channels } = overview
  const hasChannels = channels.length > 0
  if (!hasChannels && contacts.total === 0) {
    return null
  }

  return (
    // The period control stays close to the sections it governs.
    <Stack gap="md">
      {periodControl}
      <Stack gap={SECTION_GAP}>
        {hasChannels && (
          <Stack component="section" gap="sm">
            <PageHeader order={2} title={t(($) => $.overview.channels.title)} />
            <ChannelTable overview={overview} workspaceId={workspaceId} period={period} />
          </Stack>
        )}
        <ContactsCard workspaceId={workspaceId} period={period} overview={overview} />
      </Stack>
    </Stack>
  )
}

// FiguresBlock is the overview's Channels and audience for the page's period. A new period keeps
// the figures shown until its own are in (the page defers it), and clears a failed one, so its
// alert does not stay on screen.
export function FiguresBlock({ workspaceId, period, periodControl }: FiguresProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      resetKeys={[period]}
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.overview.figuresLoadError)}
      errorControl={periodControl}
    >
      <Figures workspaceId={workspaceId} period={period} periodControl={periodControl} />
    </QueryBoundary>
  )
}
