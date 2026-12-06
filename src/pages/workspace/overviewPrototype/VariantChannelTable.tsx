// PROTOTYPE, variant A: the overview #2213 describes, literally. Today's order of blocks; the
// Sending and Audience cards become one table of Channels with a totals row and a stacked series.
import { Card, Group, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'

import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteAnalyticsOverviewOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteAnalyticsRange } from '../../../generated/site/types.gen.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as emailMetricsRoute } from '../../../routes/workspaces/$workspaceId/analytics/email-metrics.tsx'
import { Route as contactsRoute } from '../../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { RevenueBlock } from '../RevenueBlock.tsx'
import { SendsBlockPrototype } from './SendsVariants.tsx'
import type { SendsLayout } from './SendsVariants.tsx'
import {
  AttentionAlert,
  ChannelSeries,
  ChannelTable,
  Checklist,
  Figure,
  PeriodControl,
  channelFigures,
} from './shared.tsx'

interface Props {
  workspaceId: string
  range: SiteAnalyticsRange
}

function Channels({ workspaceId, range }: Props) {
  const { formatNumber } = useFormat()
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
        <Group justify="space-between" align="center" wrap="nowrap">
          <Group gap={48} align="flex-start" wrap="nowrap">
            <Title order={4}>Contacts</Title>
            <Stack gap={0}>
              <Text size="xs" c="dimmed" tt="uppercase">
                In all
              </Text>
              <Text size="lg" fw={600}>
                {formatNumber(overview.contacts.total)}
              </Text>
            </Stack>
            <Stack gap={0}>
              <Text size="xs" c="dimmed" tt="uppercase">
                New in the period
              </Text>
              <Figure
                now={overview.current.newContacts}
                before={overview.previous.newContacts}
                size="lg"
              />
            </Stack>
          </Group>
          <AnchorLink to={contactsRoute.to} params={{ workspaceId }} size="sm">
            People
          </AnchorLink>
        </Group>
      </Card>
    </>
  )
}

export function VariantChannelTable({ workspaceId, range, sends }: Props & { sends: SendsLayout }) {
  return (
    <Stack>
      <PageHeader title="Overview" />
      <AttentionAlert workspaceId={workspaceId} />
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
