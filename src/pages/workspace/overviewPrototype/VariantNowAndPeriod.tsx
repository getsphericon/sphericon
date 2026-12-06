// PROTOTYPE, variant B: the page splits what is live from what a period added up. The left column
// is "now" (what needs you, what is going out, what runs, how to start something) and does not
// move with the period; the right column is the period, its totals as one strip of counts, a
// line per Channel with its daily trend, and the last sends as a table.
import { Sparkline } from '@mantine/charts'
import {
  Card,
  Divider,
  Grid,
  Group,
  Progress,
  SimpleGrid,
  Stack,
  Table,
  Text,
  Title,
} from '@mantine/core'
import { IconPlus } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'

import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteAnalyticsOverviewOptions,
  siteAnalyticsRevenueOptions,
  siteBroadcastsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteAnalyticsRange } from '../../../generated/site/types.gen.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as automationsRoute } from '../../../routes/workspaces/$workspaceId/automations/index.tsx'
import { Route as broadcastsRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { broadcastRoutes } from '../../../utils/broadcastRoutes.ts'
import { AttentionSummary } from '../AttentionSummary.tsx'
import {
  CHANNELS,
  ChannelIcon,
  Checklist,
  Figure,
  PeriodControl,
  channelFigures,
  clickRate,
  sumRows,
} from './shared.tsx'

interface Props {
  workspaceId: string
  range: SiteAnalyticsRange
}

function Now({ workspaceId }: { workspaceId: string }) {
  const { formatDateTime, formatRelative } = useFormat()
  const [upcoming, overview] = useSuspenseQueries({
    queries: [
      siteBroadcastsListOptions({
        path: { workspaceId },
        query: { status: ['sending', 'scheduled'], order: 'scheduledSoonest', pageSize: 6 },
      }),
      siteAnalyticsOverviewOptions({ path: { workspaceId }, query: { range: '30d' } }),
    ],
  })
  const automations = overview.data.automations
  return (
    <Stack gap="md">
      <Stack gap="xs">
        <Text size="sm" fw={600}>
          Going out
        </Text>
        {upcoming.data.items.length === 0 ? (
          <Text size="sm" c="dimmed">
            Nothing is sending or scheduled.
          </Text>
        ) : (
          upcoming.data.items.map((b) => (
            <Group key={b.id} gap="sm" wrap="nowrap" align="flex-start">
              <ChannelIcon channel={b.channel} />
              <Stack gap={2} flex={1}>
                <AnchorLink
                  to={broadcastRoutes[b.channel].report}
                  params={{ workspaceId, broadcastId: b.id }}
                  size="sm"
                  fw={500}
                >
                  {b.name}
                </AnchorLink>
                {b.status === 'sending' ? (
                  <>
                    <Progress
                      size="sm"
                      value={
                        b.stats.recipientsTotal
                          ? (100 * b.stats.sentCount) / b.stats.recipientsTotal
                          : 0
                      }
                    />
                    <Text size="xs" c="dimmed">
                      Sending: {b.stats.sentCount} of {b.stats.recipientsTotal}
                    </Text>
                  </>
                ) : (
                  <Text size="xs" c="dimmed">
                    {b.scheduledAt
                      ? `${formatRelative(b.scheduledAt)} · ${formatDateTime(b.scheduledAt)}`
                      : ''}
                  </Text>
                )}
              </Stack>
            </Group>
          ))
        )}
      </Stack>
      <Divider />
      <Group justify="space-between">
        <Stack gap={0}>
          <Text size="sm" fw={600}>
            {automations.active} live automations
          </Text>
          <Text size="xs" c="dimmed">
            {automations.runsActive} people in progress
          </Text>
        </Stack>
        <AnchorLink to={automationsRoute.to} params={{ workspaceId }} size="sm">
          Automations
        </AnchorLink>
      </Group>
      <Divider />
      <Stack gap="xs">
        <Text size="sm" fw={600}>
          Start something
        </Text>
        <SimpleGrid cols={1} spacing="xs">
          {(['email', 'sms', 'telegram'] as const).map((c) => (
            <ButtonLink
              key={c}
              to={broadcastsRoute.to}
              params={{ workspaceId }}
              variant="default"
              size="xs"
              leftSection={<IconPlus size={12} />}
            >
              New {CHANNELS[c].label} broadcast
            </ButtonLink>
          ))}
          <ButtonLink
            to={automationsRoute.to}
            params={{ workspaceId }}
            variant="default"
            size="xs"
            leftSection={<IconPlus size={12} />}
          >
            New automation
          </ButtonLink>
        </SimpleGrid>
      </Stack>
    </Stack>
  )
}

function Total({ label, now, before }: { label: string; now: number; before: number }) {
  return (
    <Stack gap={2}>
      <Text size="xs" c="dimmed" tt="uppercase">
        {label}
      </Text>
      <Figure now={now} before={before} size="xl" />
    </Stack>
  )
}

function Period({ workspaceId, range }: Props) {
  const { formatDate, formatMoney, formatRate } = useFormat()
  const [overview, revenue, sent] = useSuspenseQueries({
    queries: [
      siteAnalyticsOverviewOptions({ path: { workspaceId }, query: { range } }),
      siteAnalyticsRevenueOptions({ path: { workspaceId }, query: { range } }),
      siteBroadcastsListOptions({
        path: { workspaceId },
        query: { status: ['sent'], order: 'sentLatest', pageSize: 6 },
      }),
    ],
  })
  const o = overview.data
  const { rows, series } = channelFigures(o)
  const now = sumRows(rows, 'current')
  const before = sumRows(rows, 'previous')
  const rev = revenue.data
  return (
    <Stack gap="lg">
      <SimpleGrid cols={{ base: 2, sm: rev.firstOrderAt ? 5 : 4 }}>
        <Total label="Sent" now={now.sent} before={before.sent} />
        <Total label="Clicked" now={now.clicked} before={before.clicked} />
        <Total label="Unsubscribed" now={now.unsubscribed} before={before.unsubscribed} />
        <Total label="New contacts" now={o.current.newContacts} before={o.previous.newContacts} />
        {rev.firstOrderAt && rev.reportingCurrency ? (
          <Stack gap={2}>
            <Text size="xs" c="dimmed" tt="uppercase">
              Revenue
            </Text>
            <Text size="xl" fw={600}>
              {formatMoney(rev.current.total, rev.reportingCurrency)}
            </Text>
            <Text size="xs" c="dimmed">
              was {formatMoney(rev.previous.total, rev.reportingCurrency)}
            </Text>
          </Stack>
        ) : null}
      </SimpleGrid>

      <Stack gap="xs">
        <Text size="sm" fw={600}>
          By Channel
        </Text>
        {rows.map((r) => (
          <Group key={r.channel} wrap="nowrap" gap="md">
            <Group gap="xs" w={120} wrap="nowrap">
              <ChannelIcon channel={r.channel} />
              <Text size="sm">{CHANNELS[r.channel].label}</Text>
            </Group>
            <Sparkline
              flex={1}
              h={36}
              data={series.map((p) => p[r.channel])}
              color={CHANNELS[r.channel].color}
              curveType="monotone"
              fillOpacity={0.3}
            />
            <Stack gap={0} w={90} align="flex-end">
              <Text size="sm" fw={600}>
                {r.current.sent}
              </Text>
              <Text size="xs" c="dimmed">
                sent
              </Text>
            </Stack>
            <Stack gap={0} w={90} align="flex-end">
              <Text size="sm" fw={600}>
                {formatRate(clickRate(r.current))}
              </Text>
              <Text size="xs" c="dimmed">
                clicked
              </Text>
            </Stack>
          </Group>
        ))}
      </Stack>

      <Stack gap="xs">
        <Group justify="space-between">
          <Text size="sm" fw={600}>
            Last sent
          </Text>
          <AnchorLink to={broadcastsRoute.to} params={{ workspaceId }} size="sm">
            All broadcasts
          </AnchorLink>
        </Group>
        <Table verticalSpacing={6}>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Broadcast</Table.Th>
              <Table.Th>Sent</Table.Th>
              <Table.Th ta="right">Recipients</Table.Th>
              <Table.Th ta="right">Click rate</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {sent.data.items.map((b) => (
              <Table.Tr key={b.id}>
                <Table.Td>
                  <Group gap="xs" wrap="nowrap">
                    <ChannelIcon channel={b.channel} size="xs" />
                    <AnchorLink
                      to={broadcastRoutes[b.channel].report}
                      params={{ workspaceId, broadcastId: b.id }}
                      size="sm"
                    >
                      {b.name}
                    </AnchorLink>
                  </Group>
                </Table.Td>
                <Table.Td>
                  <Text size="sm">{b.sentAt ? formatDate(b.sentAt) : ''}</Text>
                </Table.Td>
                <Table.Td ta="right">{b.stats.sentCount}</Table.Td>
                <Table.Td ta="right">{formatRate(b.stats.clickRate)}</Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Stack>
    </Stack>
  )
}

export function VariantNowAndPeriod({ workspaceId, range }: Props) {
  return (
    <Stack>
      <PageHeader title="Overview" />
      <Checklist workspaceId={workspaceId} />
      <Grid gap="lg" align="flex-start">
        <Grid.Col span={{ base: 12, md: 4 }}>
          <Card withBorder padding="lg">
            <Stack gap="md">
              <Title order={4}>Now</Title>
              <AttentionSummary workspaceId={workspaceId} />
              <QueryBoundary fallback={<BlockSkeleton />} errorTitle="Sends did not load">
                <Now workspaceId={workspaceId} />
              </QueryBoundary>
            </Stack>
          </Card>
        </Grid.Col>
        <Grid.Col span={{ base: 12, md: 8 }}>
          <Card withBorder padding="lg">
            <Stack gap="md">
              <Group justify="space-between">
                <Title order={4}>Period</Title>
                <PeriodControl range={range} />
              </Group>
              <QueryBoundary
                key={range}
                fallback={<BlockSkeleton />}
                errorTitle="Figures did not load"
              >
                <Period workspaceId={workspaceId} range={range} />
              </QueryBoundary>
            </Stack>
          </Card>
        </Grid.Col>
      </Grid>
    </Stack>
  )
}
