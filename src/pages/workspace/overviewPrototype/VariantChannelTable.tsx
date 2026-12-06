// PROTOTYPE, variant A: the overview #2213 describes, literally. Today's order of blocks; the
// Sending and Audience cards become one table of Channels with a totals row and a stacked series.
import { BarChart } from '@mantine/charts'
import { Badge, Card, Grid, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'

import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteAnalyticsNewPeopleOptions,
  siteAnalyticsOverviewOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteAnalyticsOverview,
  SiteAnalyticsRange,
} from '../../../generated/site/types.gen.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as emailMetricsRoute } from '../../../routes/workspaces/$workspaceId/analytics/email-metrics.tsx'
import { Route as newPeopleRoute } from '../../../routes/workspaces/$workspaceId/analytics/new-people.tsx'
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

const SOURCES = [
  { key: 'import', label: 'Import', color: 'indigo.4' },
  { key: 'api', label: 'API', color: 'teal.4' },
  { key: 'tracker', label: 'Tracker', color: 'orange.4' },
  { key: 'manual', label: 'Manual', color: 'gray.5' },
] as const

// ContactsCard is built like the Channels card: the figures at the left, the period's series at
// the right. The total and the new are the overview's; the series and the split by source are the
// New people report's, which is shared by every Channel.
function ContactsCard({
  workspaceId,
  range,
  overview,
}: Props & { overview: SiteAnalyticsOverview }) {
  const { formatNumber, formatDay } = useFormat()
  const people = useSuspenseQuery(
    siteAnalyticsNewPeopleOptions({ path: { workspaceId }, query: { range } }),
  ).data
  const bySource = SOURCES.map((s) => ({
    ...s,
    count: people.timeseries.reduce((sum, p) => sum + p[s.key], 0),
  })).filter((s) => s.count > 0)
  return (
    <Card withBorder padding="lg">
      <Stack gap="sm">
        <PageHeader order={4} title="Contacts">
          <AnchorLink to={newPeopleRoute.to} params={{ workspaceId }} search={{ range }} size="sm">
            New people
          </AnchorLink>
        </PageHeader>
        <Grid gap="xl" align="stretch">
          <Grid.Col span={{ base: 12, md: 4 }}>
            <Stack gap="md">
              <Stack gap={0}>
                <Text size="xs" c="dimmed" tt="uppercase">
                  In all
                </Text>
                <AnchorLink
                  to={contactsRoute.to}
                  params={{ workspaceId }}
                  fz="xl"
                  fw={700}
                  c="inherit"
                  underline="hover"
                >
                  {formatNumber(overview.contacts.total)}
                </AnchorLink>
              </Stack>
              <Stack gap={0}>
                <Text size="xs" c="dimmed" tt="uppercase">
                  New in the period
                </Text>
                <Figure
                  now={overview.current.newContacts}
                  before={overview.previous.newContacts}
                  size="xl"
                />
              </Stack>
              {bySource.length > 0 ? (
                <Stack gap={4}>
                  {bySource.map((s) => (
                    <Group key={s.key} justify="space-between" gap="xs">
                      <Badge variant="dot" color={s.color} size="sm" tt="none" fw={400}>
                        {s.label}
                      </Badge>
                      <Text size="sm">{formatNumber(s.count)}</Text>
                    </Group>
                  ))}
                </Stack>
              ) : null}
            </Stack>
          </Grid.Col>
          <Grid.Col span={{ base: 12, md: 8 }}>
            <BarChart
              h={180}
              data={people.timeseries}
              dataKey="date"
              type="stacked"
              xAxisProps={{ tickFormatter: (d: string) => formatDay(d) }}
              series={SOURCES.map((s) => ({ name: s.key, label: s.label, color: s.color }))}
            />
          </Grid.Col>
        </Grid>
      </Stack>
    </Card>
  )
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
      <ContactsCard workspaceId={workspaceId} range={range} overview={overview} />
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
