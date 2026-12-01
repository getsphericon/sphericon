import { Badge, Group, Menu, SimpleGrid, Stack, Text, Title } from '@mantine/core'
import { IconX } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { LinkClickTable } from '../../components/LinkClickTable.tsx'
import { MailboxProviderTable } from '../../components/MailboxProviderTable.tsx'
import { MachineOpensLine } from '../../components/openFigure/MachineOpensLine.tsx'
import { OutcomeCards } from '../../components/OutcomeCounts.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ResourceActionsMenu } from '../../components/ResourceActionsMenu.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { StatCard } from '../../components/StatCard.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import {
  siteBroadcastLinksListOptions,
  siteBroadcastsGetOptions,
  siteSegmentsGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  OpenCount,
  OpenRate,
  SiteBroadcastDetail,
  SiteBroadcastDetailStats,
  SiteBroadcastResource,
  SiteBroadcastStats,
} from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { formatMessageRevenue } from '../../utils/messageRevenue.ts'
import { BroadcastHoldAlert } from './BroadcastHold.tsx'
import { BroadcastProgress } from './BroadcastProgress.tsx'
import { BroadcastStatusBadge } from './BroadcastStatusBadge.tsx'
import { useCancelBroadcast } from './cancelBroadcast.tsx'

// A report card's figure: a count, an amount formatted in its currency, or an open count.
type StatValue = number | string | OpenCount

interface Entry<V> {
  label: string
  value: V | null
  // A line under the figure that qualifies it, as the machine opens qualify the opened count.
  details?: ReactNode
}

// Only the figures the Broadcast's Channel reports are shown: one it does not report is null, and
// has no card (Telegram has no delivered, opened, bounced or complained count; only SMS has an
// undelivered one, and a count of the sends its Sending window judged by one time zone).
function reported<V>(entries: Entry<V>[]): (Entry<V> & { value: V })[] {
  return entries.flatMap((entry) =>
    entry.value === null ? [] : [{ ...entry, value: entry.value }],
  )
}

// The cancelled figure is a cancelled Broadcast's own: on any other it is zero, and has no card.
function statEntries(
  t: TFunction,
  broadcast: SiteBroadcastDetail,
  locale: string,
): (Entry<StatValue> & { value: StatValue })[] {
  const { stats } = broadcast
  return [
    ...reported<StatValue>([
      { label: t(($) => $.broadcasts.stats.recipients), value: stats.recipientsTotal },
      { label: t(($) => $.broadcasts.stats.sent), value: stats.sentCount },
      { label: t(($) => $.broadcasts.stats.skipped), value: stats.skippedCount },
      { label: t(($) => $.broadcasts.stats.pending), value: stats.pendingCount },
      {
        label: t(($) => $.broadcasts.stats.cancelled),
        value: broadcast.status === 'cancelled' ? stats.cancelledCount : null,
      },
      { label: t(($) => $.broadcasts.stats.delivered), value: stats.deliveredCount },
      { label: t(($) => $.broadcasts.stats.undelivered), value: stats.undeliveredCount },
      { label: t(($) => $.broadcasts.stats.singleZone), value: stats.singleZoneCount },
      { label: t(($) => $.broadcasts.stats.bounced), value: stats.bouncedCount },
      { label: t(($) => $.broadcasts.stats.complained), value: stats.complainedCount },
      { label: t(($) => $.broadcasts.stats.captured), value: stats.capturedCount },
      {
        label: t(($) => $.broadcasts.stats.opened),
        value: stats.openedCount,
        details: (
          <MachineOpensLine
            figure={stats.machineOpenedCount}
            eventsRetentionDays={stats.eventsRetentionDays}
          />
        ),
      },
      { label: t(($) => $.broadcasts.stats.clicked), value: stats.clickedCount },
      { label: t(($) => $.broadcasts.stats.untracked), value: stats.untrackedCount },
      { label: t(($) => $.broadcasts.stats.unsubscribed), value: stats.unsubscribedCount },
      { label: t(($) => $.broadcasts.stats.failed), value: stats.failedCount },
    ]),
    ...revenueEntries(t, stats, locale),
  ]
}

// Orders and Revenue are left out while the Reporting currency is unset: no figure, not a zero.
function revenueEntries(
  t: TFunction,
  stats: SiteBroadcastDetailStats,
  locale: string,
): { label: string; value: number | string }[] {
  const revenue = formatMessageRevenue(stats.revenue, locale)
  if (revenue === null) {
    return []
  }
  return [
    { label: t(($) => $.messageRevenue.orders), value: stats.revenue.orders },
    { label: t(($) => $.messageRevenue.revenue), value: revenue },
  ]
}

function rateEntries(
  t: TFunction,
  stats: SiteBroadcastStats,
): { label: string; value: number | OpenRate }[] {
  return reported<number | OpenRate>([
    { label: t(($) => $.broadcasts.stats.deliveryRate), value: stats.deliveryRate },
    { label: t(($) => $.broadcasts.stats.openRate), value: stats.openRate },
    { label: t(($) => $.broadcasts.stats.clickRate), value: stats.clickRate },
    { label: t(($) => $.broadcasts.stats.clickToOpenRate), value: stats.clickToOpenRate },
    { label: t(($) => $.broadcasts.stats.unsubscribeRate), value: stats.unsubscribeRate },
    { label: t(($) => $.broadcasts.stats.failureRate), value: stats.failureRate },
  ])
}

// Where the audience came from (ADR 0065): the Segment, archived or not, or all contacts. Past draft
// the Broadcast holds a copy of the Segment's Condition, so an edit of the Segment since changes
// nothing for it.
function BroadcastAudience({
  workspaceId,
  broadcast,
}: {
  workspaceId: string
  broadcast: SiteBroadcastResource
}) {
  const { t } = useTranslation()
  const segmentId = broadcast.segmentId ?? ''
  const segmentQuery = useQuery({
    ...siteSegmentsGetOptions({ path: { workspaceId, id: segmentId } }),
    enabled: segmentId !== '',
  })

  if (segmentId === '') {
    return <Text size="sm">{t(($) => $.broadcasts.audience.all)}</Text>
  }
  const segment = segmentQuery.data
  if (!segment) {
    return null
  }
  return (
    <Stack gap={4}>
      <Group gap="xs">
        <Text size="sm">{t(($) => $.broadcasts.audience.segment, { name: segment.name })}</Text>
        {segment.archivedAt && (
          <Badge color="gray" variant="light" size="sm">
            {t(($) => $.archive.archived)}
          </Badge>
        )}
      </Group>
      {broadcast.status !== 'draft' && (
        <Text size="sm" c="dimmed">
          {t(($) => $.broadcasts.audience.copied)}
        </Text>
      )}
    </Stack>
  )
}

// The per-link figures load beside the report: while they fail or are empty, the report stays.
function BroadcastLinks({
  workspaceId,
  broadcastId,
}: {
  workspaceId: string
  broadcastId: string
}) {
  const options = siteBroadcastLinksListOptions({ path: { workspaceId, broadcastId } })
  const linksQuery = useQuery(options)
  return (
    <>
      <TableRefresh queryKey={options.queryKey} />
      <LinkClickTable links={linksQuery.data?.items ?? []} />
    </>
  )
}

export function BroadcastReportPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
    >
      <BroadcastReport />
    </QueryBoundary>
  )
}

function BroadcastReport() {
  const { t } = useTranslation()
  const { locale } = useFormat()
  const { workspaceId, broadcastId } = broadcastsReportRoute.useParams()

  const broadcast = useSuspenseQuery(
    siteBroadcastsGetOptions({ path: { workspaceId, id: broadcastId } }),
  ).data
  const cancelBroadcast = useCancelBroadcast(workspaceId)

  return (
    <Stack>
      <Group justify="space-between" wrap="nowrap">
        <Group gap="sm">
          <Title order={1}>{broadcast.name}</Title>
          <BroadcastStatusBadge status={broadcast.status} size="lg" />
        </Group>
        {/* Cancelling stops a send for good, so it is in the menu, never in view. */}
        {broadcast.status === 'sending' && (
          <ResourceActionsMenu label={t(($) => $.broadcasts.actions)}>
            <Menu.Item
              color="red"
              leftSection={<IconX size={16} />}
              onClick={() => cancelBroadcast(broadcast)}
            >
              {t(($) => $.broadcasts.cancel.action)}
            </Menu.Item>
          </ResourceActionsMenu>
        )}
      </Group>
      {broadcast.content.channel === 'email' && <Text c="dimmed">{broadcast.content.subject}</Text>}
      <BroadcastAudience workspaceId={workspaceId} broadcast={broadcast} />
      {broadcast.holdReason && <BroadcastHoldAlert reason={broadcast.holdReason} />}
      {broadcast.progress && <BroadcastProgress progress={broadcast.progress} />}

      <SimpleGrid cols={{ base: 2, sm: 3 }}>
        {statEntries(t, broadcast, locale).map((entry) => (
          <StatCard key={entry.label} label={entry.label} value={entry.value}>
            {entry.details}
          </StatCard>
        ))}
      </SimpleGrid>

      <SimpleGrid cols={{ base: 2, sm: 3 }}>
        {rateEntries(t, broadcast.stats).map((entry) => (
          <StatCard key={entry.label} label={entry.label} value={entry.value} percent />
        ))}
      </SimpleGrid>

      {broadcast.stats.mailboxProviders && (
        <MailboxProviderTable rows={broadcast.stats.mailboxProviders} />
      )}

      <OutcomeCards
        skippedByReason={broadcast.stats.skippedByReason}
        waitingByCause={broadcast.stats.waitingByCause}
      />

      <BroadcastLinks workspaceId={workspaceId} broadcastId={broadcastId} />
    </Stack>
  )
}
