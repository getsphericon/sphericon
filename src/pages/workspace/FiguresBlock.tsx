import { Card, SimpleGrid, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { StatCard } from '../../components/StatCard.tsx'
import { siteAnalyticsOverviewOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteAnalyticsRange } from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as subscribedPeopleRoute } from '../../routes/workspaces/$workspaceId/analytics/subscribed-people.tsx'
import { ChannelTable } from './ChannelTable.tsx'

interface FiguresProps {
  workspaceId: string
  range: SiteAnalyticsRange
  // periodControl picks the period; it is shown above the cards, and not at all when there is no
  // card, so a new Workspace sees no control over nothing.
  periodControl: ReactNode
}

// Figures is the period's Channels and audience, each card only once it has something to show:
// the Channels from the first row the overview answers (a Channel with a live Integration, or one
// that sent in the period or the one before), the audience from the first Contact. A new Workspace
// sees neither, rather than a wall of zeros. Every figure of the period has the previous period
// under it, with the change since; the number of the Contacts is a snapshot and has none.
function Figures({ workspaceId, range, periodControl }: FiguresProps) {
  const { t } = useTranslation()
  const { formatChange } = useFormat()
  const overview = useSuspenseQuery(
    siteAnalyticsOverviewOptions({ path: { workspaceId }, query: { range } }),
  ).data
  const { current, previous, contacts, channels } = overview
  const hasChannels = channels.length > 0
  if (!hasChannels && contacts.total === 0) {
    return null
  }

  return (
    <>
      {periodControl}
      {hasChannels && (
        <Card withBorder padding="lg">
          <Stack gap="sm">
            <PageHeader order={4} title={t(($) => $.overview.channels.title)} />
            <ChannelTable overview={overview} workspaceId={workspaceId} range={range} />
          </Stack>
        </Card>
      )}
      {contacts.total > 0 && (
        <Card withBorder padding="lg">
          <Stack gap="sm">
            <PageHeader order={4} title={t(($) => $.overview.audience.title)}>
              <AnchorLink
                to={subscribedPeopleRoute.to}
                params={{ workspaceId }}
                search={{ range }}
                size="sm"
              >
                {t(($) => $.overview.audience.report)}
              </AnchorLink>
            </PageHeader>
            <SimpleGrid cols={{ base: 2, sm: 4 }}>
              <StatCard label={t(($) => $.overview.audience.total)} value={contacts.total} />
              <StatCard
                label={t(($) => $.overview.audience.new)}
                value={current.newContacts}
                comparison={{
                  label: t(($) => $.overview.previous[range]),
                  value: previous.newContacts,
                  change: formatChange(current.newContacts, previous.newContacts),
                }}
              />
            </SimpleGrid>
          </Stack>
        </Card>
      )}
    </>
  )
}

// FiguresBlock is the overview's Channels and audience for the page's period; a new period starts
// over, so a failed one does not stay on screen.
export function FiguresBlock({ workspaceId, range, periodControl }: FiguresProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      key={range}
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.overview.figuresLoadError)}
    >
      <Figures workspaceId={workspaceId} range={range} periodControl={periodControl} />
    </QueryBoundary>
  )
}
