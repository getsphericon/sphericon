import { Button, EmptyState, Group, Menu, Stack, Text } from '@mantine/core'
import { IconBolt, IconChevronDown, IconPlus, IconSpeakerphone } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { BroadcastHoldBadge } from '../../components/BroadcastHoldBadge.tsx'
import { BroadcastSendStateBadge } from '../../components/BroadcastSendStateBadge.tsx'
import {
  BroadcastClickRate,
  BroadcastRecipients,
  BroadcastWhen,
} from '../../components/BroadcastSummaryCells.tsx'
import { ChannelIcon } from '../../components/ChannelIcon.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { headerControl } from '../../components/headerControl.ts'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import type { SiteAnalyticsRange, SiteBroadcastSummary } from '../../generated/site-orval/models.ts'
import { getSiteAnalyticsOverviewSuspenseQueryOptions } from '../../generated/site-orval/site-analytics/site-analytics.ts'
import { getSiteBroadcastsListSuspenseQueryOptions } from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations.tsx'
import { Route as newAutomationRoute } from '../../routes/workspaces/$workspaceId/automations/new.tsx'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts.tsx'
import { Route as newBroadcastRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'

const LIMIT = 5

// SendsTable is what is going out and what went out last, as one table: the Broadcasts sending or
// scheduled, soonest first, then the last ones sent with their click rate, which every Channel
// reports (ADR 0211), and a line with how many Automations are live. A Workspace that has none of
// them yet gets the table's empty state instead, under its header (docs/standards/ui.md), with no
// Automations line of zeros. The Automations snapshot does not depend on
// the page's period, but it comes in the overview, so it is read with the page's period: the
// same query the figures read, once.
//
// It has no Refresh, against "every server-backed grid has Refresh" (docs/standards/ui.md): it is
// a digest of two lists and a snapshot on a landing page, not a list to manage, and each of them
// already refreshes on its own when it goes stale. The full list, with its Refresh, is a link away.
function SendsTable({ workspaceId, range }: { workspaceId: string; range: SiteAnalyticsRange }) {
  const { t } = useTranslation()
  const broadcastReport = (record: SiteBroadcastSummary) =>
    linkOptions({
      to: broadcastRoutes[record.channel].report,
      params: { workspaceId, broadcastId: record.id },
    })
  const [upcoming, sent, overview] = useSuspenseQueries({
    queries: [
      getSiteBroadcastsListSuspenseQueryOptions(workspaceId, {
        sendState: ['sending', 'scheduled'],
        order: 'scheduledSoonest',
        pageSize: LIMIT,
      }),
      getSiteBroadcastsListSuspenseQueryOptions(workspaceId, {
        sendState: ['sent'],
        order: 'sentLatest',
        pageSize: LIMIT,
      }),
      getSiteAnalyticsOverviewSuspenseQueryOptions(workspaceId, { range }),
    ],
  })
  const automations = overview.data.automations
  const records = [...upcoming.data.items, ...sent.data.items]
  const empty = records.length === 0 && automations.total === 0

  return (
    <Stack gap="sm">
      {(records.length > 0 || empty) && (
        <DataTable<SiteBroadcastSummary>
          // Striped, so the eye keeps its row across the columns (docs/standards/ui.md).
          striped
          rowClick={{ link: broadcastReport }}
          data={records}
          emptyState={
            <EmptyState
              title={t(($) => $.overview.sends.empty)}
              description={t(($) => $.overview.sends.emptyDescription)}
            />
          }
          columns={[
            {
              accessorKey: 'name',
              header: t(($) => $.overview.sends.broadcast),
              cell: ({ row: { original: b } }) => (
                <RowLink link={broadcastReport(b)}>{b.name}</RowLink>
              ),
            },
            {
              accessorKey: 'channel',
              header: t(($) => $.overview.sends.channel),
              cell: ({ row: { original: b } }) => <ChannelIcon channel={b.channel} />,
            },
            {
              accessorKey: 'sendState',
              header: t(($) => $.overview.sends.status),
              // A held Broadcast is marked as the list marks it: "Sending" alone would read as busy.
              cell: ({ row: { original: b } }) => (
                <Group gap="xs" wrap="nowrap">
                  <BroadcastSendStateBadge sendState={b.sendState} size="sm" />
                  {b.holdReason && <BroadcastHoldBadge size="sm" />}
                </Group>
              ),
            },
            {
              id: 'when',
              header: t(($) => $.overview.sends.when),
              cell: ({ row: { original: b } }) => <BroadcastWhen broadcast={b} />,
            },
            {
              id: 'recipients',
              header: t(($) => $.overview.sends.recipients),
              meta: { align: 'end' },
              cell: ({ row: { original: b } }) => <BroadcastRecipients broadcast={b} />,
            },
            {
              id: 'clickRate',
              header: t(($) => $.overview.sends.clickRate),
              meta: { align: 'end' },
              cell: ({ row: { original: b } }) => <BroadcastClickRate broadcast={b} />,
            },
          ]}
        />
      )}
      {!empty && (
        <Group justify="space-between">
          <Text size="sm">
            {t(($) => $.overview.sends.automations, {
              count: automations.active,
              runs: automations.runsActive,
            })}{' '}
            <AnchorLink to={automationsRoute.to} params={{ workspaceId }}>
              {t(($) => $.overview.sends.allAutomations)}
            </AnchorLink>
          </Text>
          <AnchorLink to={broadcastsRoute.to} params={{ workspaceId }} size="sm">
            {t(($) => $.overview.sends.allBroadcasts)}
          </AnchorLink>
        </Group>
      )}
    </Stack>
  )
}

// SendsBlock replaces the create cards and the list of what was created last: what is going out
// and what went out tells more than creation order, and creating is a button in its header. It
// is live, not bound to the page's period: `range` is only the period the overview it reads its
// Automations from is read for.
export function SendsBlock({
  workspaceId,
  range,
}: {
  workspaceId: string
  range: SiteAnalyticsRange
}) {
  const { t } = useTranslation()
  return (
    <Stack component="section" gap="md">
      <PageHeader order={3} title={t(($) => $.overview.sends.title)}>
        <Menu position="bottom-end">
          <Menu.Target>
            <Button
              {...headerControl}
              leftSection={<IconPlus size={14} aria-hidden />}
              rightSection={<IconChevronDown size={14} aria-hidden />}
            >
              {t(($) => $.overview.sends.create)}
            </Button>
          </Menu.Target>
          <Menu.Dropdown>
            <MenuItemLink
              to={newBroadcastRoute.to}
              params={{ workspaceId }}
              leftSection={<IconSpeakerphone size={14} aria-hidden />}
            >
              {t(($) => $.broadcasts.addBroadcast)}
            </MenuItemLink>
            <MenuItemLink
              to={newAutomationRoute.to}
              params={{ workspaceId }}
              leftSection={<IconBolt size={14} aria-hidden />}
            >
              {t(($) => $.automations.addAutomation)}
            </MenuItemLink>
          </Menu.Dropdown>
        </Menu>
      </PageHeader>
      <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.overview.sends.loadError)}>
        <SendsTable workspaceId={workspaceId} range={range} />
      </QueryBoundary>
    </Stack>
  )
}
