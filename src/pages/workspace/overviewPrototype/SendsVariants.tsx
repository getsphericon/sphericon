// PROTOTYPE, throwaway: three ways to lay out variant A's Sends block, which today is three columns
// filled unevenly (one scheduled Broadcast, five sent, one line of Automations).
//   table  — one table of Broadcasts, the ones going out on top, Automations as its footer line;
//   tabs   — Upcoming | Sent | Automations, one full-width list at a time;
//   tiles  — three equal tiles of counts, then one feed of sends in time order around "now".
import {
  Badge,
  Button,
  Card,
  Divider,
  Group,
  SimpleGrid,
  Stack,
  Table,
  Tabs,
  Text,
} from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { AddButtonLink, PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteAnalyticsOverviewOptions,
  siteAutomationsListOptions,
  siteBroadcastsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteBroadcastSummary } from '../../../generated/site/types.gen.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as automationReportRoute } from '../../../routes/workspaces/$workspaceId/automations/$automationId/report.tsx'
import { Route as automationsRoute } from '../../../routes/workspaces/$workspaceId/automations/index.tsx'
import { Route as broadcastsRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { broadcastRoutes } from '../../../utils/broadcastRoutes.ts'
import { CHANNELS, ChannelIcon } from './shared.tsx'

export type SendsLayout = 'table' | 'tabs' | 'tiles'

const DAY = 24 * 60 * 60 * 1000

function useSends(workspaceId: string) {
  const [upcoming, sent, overview, automations] = useSuspenseQueries({
    queries: [
      siteBroadcastsListOptions({
        path: { workspaceId },
        query: { status: ['sending', 'scheduled'], order: 'scheduledSoonest', pageSize: 5 },
      }),
      siteBroadcastsListOptions({
        path: { workspaceId },
        query: { status: ['sent'], order: 'sentLatest', pageSize: 30 },
      }),
      siteAnalyticsOverviewOptions({ path: { workspaceId }, query: { range: '30d' } }),
      siteAutomationsListOptions({
        path: { workspaceId },
        query: { state: 'active', pageSize: 10 },
      }),
    ],
  })
  return {
    upcoming: upcoming.data.items,
    sent: sent.data.items,
    automationCounts: overview.data.automations,
    automations: automations.data.items,
  }
}

function BroadcastName({ workspaceId, b }: { workspaceId: string; b: SiteBroadcastSummary }) {
  return (
    <Group gap="xs" wrap="nowrap">
      <ChannelIcon channel={b.channel} size="xs" />
      <AnchorLink
        to={broadcastRoutes[b.channel].report}
        params={{ workspaceId, broadcastId: b.id }}
        size="sm"
        fw={500}
      >
        {b.name}
      </AnchorLink>
    </Group>
  )
}

function StatusBadge({ b }: { b: SiteBroadcastSummary }) {
  const look = {
    sending: { color: 'blue', variant: 'filled', label: 'Sending' },
    scheduled: { color: 'blue', variant: 'light', label: 'Scheduled' },
  } as const
  const s = b.status === 'sending' || b.status === 'scheduled' ? look[b.status] : null
  return s ? (
    <Badge size="sm" color={s.color} variant={s.variant}>
      {s.label}
    </Badge>
  ) : (
    <Badge size="sm" color="gray" variant="light">
      Sent
    </Badge>
  )
}

function useWhen() {
  const { formatDateTime, formatRelative } = useFormat()
  return (b: SiteBroadcastSummary) => {
    const at = b.status === 'sent' ? b.sentAt : b.scheduledAt
    return at ? { relative: formatRelative(at), exact: formatDateTime(at) } : null
  }
}

function AutomationsLine({
  workspaceId,
  counts,
}: {
  workspaceId: string
  counts: { active: number; runsActive: number }
}) {
  return (
    <Text size="sm">
      <Text span fw={600} inherit>
        {counts.active} live automations
      </Text>{' '}
      with {counts.runsActive} people in progress ·{' '}
      <AnchorLink to={automationsRoute.to} params={{ workspaceId }} size="sm">
        All automations
      </AnchorLink>
    </Text>
  )
}

// ---- table -------------------------------------------------------------------------------------

function SendsAsTable({ workspaceId }: { workspaceId: string }) {
  const { upcoming, sent, automationCounts } = useSends(workspaceId)
  const { formatNumber, formatRate } = useFormat()
  const when = useWhen()
  const rows = [...upcoming, ...sent.slice(0, 5)]
  return (
    <Stack gap="sm">
      <Table verticalSpacing={8} highlightOnHover>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>Broadcast</Table.Th>
            <Table.Th>Channel</Table.Th>
            <Table.Th>Status</Table.Th>
            <Table.Th>When</Table.Th>
            <Table.Th ta="right">Recipients</Table.Th>
            <Table.Th ta="right">Click rate</Table.Th>
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>
          {rows.map((b, i) => {
            const w = when(b)
            const firstSent = i === upcoming.length && i > 0
            return (
              <Table.Tr
                key={b.id}
                {...(firstSent
                  ? { style: { borderTop: '2px solid var(--mantine-color-default-border)' } }
                  : {})}
              >
                <Table.Td>
                  <AnchorLink
                    to={broadcastRoutes[b.channel].report}
                    params={{ workspaceId, broadcastId: b.id }}
                    size="sm"
                    fw={500}
                  >
                    {b.name}
                  </AnchorLink>
                </Table.Td>
                <Table.Td>
                  <Group gap="xs" wrap="nowrap">
                    <ChannelIcon channel={b.channel} size="xs" />
                    <Text size="sm">{CHANNELS[b.channel].label}</Text>
                  </Group>
                </Table.Td>
                <Table.Td>
                  <StatusBadge b={b} />
                </Table.Td>
                <Table.Td>
                  <Text size="sm">{w?.relative}</Text>
                  <Text size="xs" c="dimmed">
                    {w?.exact}
                  </Text>
                </Table.Td>
                <Table.Td ta="right">
                  {b.status === 'sending'
                    ? `${formatNumber(b.stats.sentCount)} / ${formatNumber(b.stats.recipientsTotal)}`
                    : b.status === 'scheduled'
                      ? '–'
                      : formatNumber(b.stats.recipientsTotal)}
                </Table.Td>
                <Table.Td ta="right">
                  {b.status === 'sent' ? formatRate(b.stats.clickRate) : '–'}
                </Table.Td>
              </Table.Tr>
            )
          })}
        </Table.Tbody>
      </Table>
      <Group justify="space-between">
        <AutomationsLine workspaceId={workspaceId} counts={automationCounts} />
        <AnchorLink to={broadcastsRoute.to} params={{ workspaceId }} size="sm">
          All broadcasts
        </AnchorLink>
      </Group>
    </Stack>
  )
}

// ---- tabs --------------------------------------------------------------------------------------

function SendsAsTabs({ workspaceId }: { workspaceId: string }) {
  const { upcoming, sent, automations, automationCounts } = useSends(workspaceId)
  const { formatNumber, formatRate } = useFormat()
  const when = useWhen()
  const list = (items: SiteBroadcastSummary[], detail: (b: SiteBroadcastSummary) => ReactNode) => (
    <Table verticalSpacing={8} highlightOnHover>
      <Table.Tbody>
        {items.map((b) => (
          <Table.Tr key={b.id}>
            <Table.Td>
              <BroadcastName workspaceId={workspaceId} b={b} />
            </Table.Td>
            <Table.Td>
              <Text size="sm" c="dimmed">
                {when(b)?.exact}
              </Text>
            </Table.Td>
            <Table.Td ta="right">{detail(b)}</Table.Td>
          </Table.Tr>
        ))}
      </Table.Tbody>
    </Table>
  )
  return (
    <Tabs defaultValue={upcoming.length > 0 ? 'upcoming' : 'sent'} keepMounted={false}>
      <Tabs.List>
        <Tabs.Tab
          value="upcoming"
          rightSection={
            <Badge size="xs" variant="light" circle>
              {upcoming.length}
            </Badge>
          }
        >
          Going out
        </Tabs.Tab>
        <Tabs.Tab value="sent">Last sent</Tabs.Tab>
        <Tabs.Tab
          value="automations"
          rightSection={
            <Badge size="xs" variant="light" circle>
              {automationCounts.active}
            </Badge>
          }
        >
          Live automations
        </Tabs.Tab>
      </Tabs.List>
      <Tabs.Panel value="upcoming" pt="xs">
        {upcoming.length === 0 ? (
          <Text size="sm" c="dimmed" py="sm">
            Nothing is sending or scheduled.
          </Text>
        ) : (
          list(upcoming, (b) => <StatusBadge b={b} />)
        )}
      </Tabs.Panel>
      <Tabs.Panel value="sent" pt="xs">
        {list(sent.slice(0, 5), (b) => (
          <Text size="sm">
            {formatNumber(b.stats.recipientsTotal)} · {formatRate(b.stats.clickRate)} clicked
          </Text>
        ))}
        <AnchorLink to={broadcastsRoute.to} params={{ workspaceId }} size="sm">
          All broadcasts
        </AnchorLink>
      </Tabs.Panel>
      <Tabs.Panel value="automations" pt="xs">
        <Table verticalSpacing={8} highlightOnHover>
          <Table.Tbody>
            {automations.map((a) => (
              <Table.Tr key={a.id}>
                <Table.Td>
                  <AnchorLink
                    to={automationReportRoute.to}
                    params={{ workspaceId, automationId: a.id }}
                    size="sm"
                    fw={500}
                  >
                    {a.name}
                  </AnchorLink>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
        <Text size="sm" c="dimmed">
          {automationCounts.runsActive} people in progress across them ·{' '}
          <AnchorLink to={automationsRoute.to} params={{ workspaceId }} size="sm">
            All automations
          </AnchorLink>
        </Text>
      </Tabs.Panel>
    </Tabs>
  )
}

// ---- tiles + feed ------------------------------------------------------------------------------

function Tile({
  label,
  value,
  children,
}: {
  label: string
  value: ReactNode
  children: ReactNode
}) {
  return (
    <Card withBorder padding="md" h="100%">
      <Text size="xs" c="dimmed" tt="uppercase">
        {label}
      </Text>
      <Text fw={700} size="xl">
        {value}
      </Text>
      <Text size="xs" c="dimmed" lineClamp={2}>
        {children}
      </Text>
    </Card>
  )
}

function SendsAsTilesAndFeed({ workspaceId }: { workspaceId: string }) {
  const { upcoming, sent, automationCounts } = useSends(workspaceId)
  const { formatNumber, formatRate } = useFormat()
  const when = useWhen()
  // Date.now() in render is fine for a throwaway prototype.
  const since = Date.now() - 30 * DAY
  const sentIn30 = sent.filter((b) => b.sentAt && Date.parse(b.sentAt) >= since)
  const next = upcoming[0]
  const nextWhen = next ? when(next) : null
  const last = sent[0]
  const feedRow = (b: SiteBroadcastSummary) => {
    const w = when(b)
    return (
      <Group key={b.id} justify="space-between" wrap="nowrap" py={6}>
        <Group gap="sm" wrap="nowrap">
          <Text size="xs" c="dimmed" w={110}>
            {w?.relative}
          </Text>
          <BroadcastName workspaceId={workspaceId} b={b} />
        </Group>
        <Text size="sm" c="dimmed">
          {b.status === 'sent'
            ? `${formatNumber(b.stats.recipientsTotal)} · ${formatRate(b.stats.clickRate)} clicked`
            : b.status === 'sending'
              ? `Sending ${formatNumber(b.stats.sentCount)} / ${formatNumber(b.stats.recipientsTotal)}`
              : 'Scheduled'}
        </Text>
      </Group>
    )
  }
  return (
    <Stack gap="md">
      <SimpleGrid cols={{ base: 1, sm: 3 }}>
        <Tile label="Going out" value={upcoming.length}>
          {next && nextWhen ? `Next: ${next.name}, ${nextWhen.relative}` : 'Nothing scheduled'}
        </Tile>
        <Tile label="Sent, last 30 days" value={sentIn30.length}>
          {last ? `Last: ${last.name}, ${when(last)?.relative}` : 'Nothing sent yet'}
        </Tile>
        <Tile label="Live automations" value={automationCounts.active}>
          {automationCounts.runsActive} people in progress
        </Tile>
      </SimpleGrid>
      <Stack gap={0}>
        {upcoming.toReversed().map(feedRow)}
        <Divider label="Now" labelPosition="left" my={4} />
        {sent.slice(0, 5).map(feedRow)}
      </Stack>
      <Group gap="md">
        <AnchorLink to={broadcastsRoute.to} params={{ workspaceId }} size="sm">
          All broadcasts
        </AnchorLink>
        <AnchorLink to={automationsRoute.to} params={{ workspaceId }} size="sm">
          All automations
        </AnchorLink>
      </Group>
    </Stack>
  )
}

// ---- the block ---------------------------------------------------------------------------------

export function SendsBlockPrototype({
  workspaceId,
  layout,
}: {
  workspaceId: string
  layout: SendsLayout
}) {
  return (
    <Card withBorder padding="lg">
      <Stack gap="md">
        <PageHeader order={4} title="Sends">
          <Button.Group>
            <AddButtonLink
              label="Add automation"
              to={automationsRoute.to}
              params={{ workspaceId }}
            />
            <AddButtonLink label="Add broadcast" to={broadcastsRoute.to} params={{ workspaceId }} />
          </Button.Group>
        </PageHeader>
        <QueryBoundary fallback={<BlockSkeleton />} errorTitle="Sends did not load">
          {layout === 'table' && <SendsAsTable workspaceId={workspaceId} />}
          {layout === 'tabs' && <SendsAsTabs workspaceId={workspaceId} />}
          {layout === 'tiles' && <SendsAsTilesAndFeed workspaceId={workspaceId} />}
        </QueryBoundary>
      </Stack>
    </Card>
  )
}
