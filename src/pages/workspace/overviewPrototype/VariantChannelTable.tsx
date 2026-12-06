// PROTOTYPE, variant A: the overview #2213 describes, literally. Today's order of blocks; the
// Sending and Audience cards become one table of Channels with a totals row and a stacked series.
import { Card, Group, SimpleGrid, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'

import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { StatCard } from '../../../components/StatCard.tsx'
import { siteAnalyticsOverviewOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteAnalyticsRange } from '../../../generated/site/types.gen.ts'
import { Route as emailMetricsRoute } from '../../../routes/workspaces/$workspaceId/analytics/email-metrics.tsx'
import { AttentionSummary } from '../AttentionSummary.tsx'
import { RevenueBlock } from '../RevenueBlock.tsx'
import { SendsBlockPrototype } from './SendsVariants.tsx'
import type { SendsLayout } from './SendsVariants.tsx'
import { ChannelSeries, ChannelTable, Checklist, PeriodControl, channelFigures } from './shared.tsx'

interface Props {
  workspaceId: string
  range: SiteAnalyticsRange
}

function Channels({ workspaceId, range }: Props) {
  const overview = useSuspenseQuery(
    siteAnalyticsOverviewOptions({ path: { workspaceId }, query: { range } }),
  ).data
  const { rows, series } = channelFigures(overview)
  return (
    <>
      <Card withBorder padding="lg">
        <Stack gap="sm">
          <PageHeader order={4} title="Channels">
            <AnchorLink
              to={emailMetricsRoute.to}
              params={{ workspaceId }}
              search={{ range }}
              size="sm"
            >
              Analytics
            </AnchorLink>
          </PageHeader>
          <ChannelTable rows={rows} />
          <ChannelSeries series={series} />
        </Stack>
      </Card>
      <Card withBorder padding="lg">
        <PageHeader order={4} title="Contacts" />
        <SimpleGrid cols={{ base: 2, sm: 4 }}>
          <StatCard label="Contacts" value={overview.contacts.total} />
          <StatCard
            label="New contacts"
            value={overview.current.newContacts}
            comparison={{
              label: 'Previous period',
              value: overview.previous.newContacts,
              change: null,
            }}
          />
        </SimpleGrid>
      </Card>
    </>
  )
}

export function VariantChannelTable({ workspaceId, range, sends }: Props & { sends: SendsLayout }) {
  return (
    <Stack>
      <PageHeader title="Overview" />
      <AttentionSummary workspaceId={workspaceId} />
      <Checklist workspaceId={workspaceId} />
      <SendsBlockPrototype workspaceId={workspaceId} layout={sends} />
      <Group>
        <PeriodControl range={range} />
      </Group>
      <QueryBoundary key={range} fallback={<BlockSkeleton />} errorTitle="The figures did not load">
        <Channels workspaceId={workspaceId} range={range} />
      </QueryBoundary>
      <RevenueBlock workspaceId={workspaceId} range={range} />
    </Stack>
  )
}
