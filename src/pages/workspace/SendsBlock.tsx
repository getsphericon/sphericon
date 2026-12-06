import { Button, Card, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { BroadcastStatusBadge } from '../../components/BroadcastStatusBadge.tsx'
import { ChannelIcon } from '../../components/ChannelIcon.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { AddButtonLink, PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import {
  siteAnalyticsOverviewOptions,
  siteBroadcastsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteBroadcastSummary } from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations/index.tsx'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'

const LIMIT = 5

// when is the moment a row is about: when it went out, or when it is due to go.
const when = (b: SiteBroadcastSummary) => (b.status === 'sent' ? b.sentAt : b.scheduledAt)

// SendsTable is what is going out and what went out last, as one table: the Broadcasts sending or
// scheduled, soonest first, then the last ones sent with their click rate, which every Channel
// reports (ADR 0211), and a line with how many Automations are live. A Workspace that has none of
// them yet gets one line instead of an empty table. The Automations snapshot does not depend on
// the page's period, so it is read once, for the route's default period (30 days): on the default
// load that is the same query the figures read.
//
// It has no Refresh, against "every server-backed grid has Refresh" (docs/standards/ui.md): it is
// a digest of two lists and a snapshot on a landing page, not a list to manage, and each of them
// already refreshes on its own when it goes stale. The full list, with its Refresh, is a link away.
function SendsTable({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { formatNumber, formatPercent } = useFormat()
  const navigate = useNavigate()
  const [upcoming, sent, overview] = useSuspenseQueries({
    queries: [
      siteBroadcastsListOptions({
        path: { workspaceId },
        query: { status: ['sending', 'scheduled'], order: 'scheduledSoonest', pageSize: LIMIT },
      }),
      siteBroadcastsListOptions({
        path: { workspaceId },
        query: { status: ['sent'], order: 'sentLatest', pageSize: LIMIT },
      }),
      siteAnalyticsOverviewOptions({ path: { workspaceId }, query: { range: '30d' } }),
    ],
  })
  const automations = overview.data.automations
  const records = [...upcoming.data.items, ...sent.data.items]
  if (records.length === 0 && automations.total === 0) {
    return (
      <Text size="sm" c="dimmed">
        {t(($) => $.overview.sends.empty)}
      </Text>
    )
  }

  // recipients is how many a Broadcast is for; while it sends, how far it is; before it starts,
  // nothing, as the audience is counted at the send.
  const recipients = (b: SiteBroadcastSummary) => {
    if (b.status === 'sending') {
      return t(($) => $.overview.sends.progress, {
        sent: b.stats.sentCount,
        total: b.stats.recipientsTotal,
      })
    }
    return b.status === 'scheduled' ? '-' : formatNumber(b.stats.recipientsTotal)
  }

  return (
    <Stack gap="sm">
      {records.length > 0 && (
        <DataTable<SiteBroadcastSummary>
          withTableBorder
          // Striped, so the eye keeps its row across the columns (docs/standards/ui.md).
          striped
          highlightOnHover
          onRowClick={({ record }) =>
            void navigate({
              to: broadcastRoutes[record.channel].report,
              params: { workspaceId, broadcastId: record.id },
            })
          }
          records={records}
          idAccessor="id"
          columns={[
            {
              accessor: 'name',
              title: t(($) => $.overview.sends.broadcast),
              render: (b) => (
                <AnchorLink
                  to={broadcastRoutes[b.channel].report}
                  params={{ workspaceId, broadcastId: b.id }}
                >
                  {b.name}
                </AnchorLink>
              ),
            },
            {
              accessor: 'channel',
              title: t(($) => $.overview.sends.channel),
              render: (b) => <ChannelIcon channel={b.channel} />,
            },
            {
              accessor: 'status',
              title: t(($) => $.overview.sends.status),
              render: (b) => <BroadcastStatusBadge status={b.status} size="sm" />,
            },
            {
              accessor: 'when',
              title: t(($) => $.overview.sends.when),
              render: (b) => {
                const at = when(b)
                return at ? <RelativeTime value={at} /> : '-'
              },
            },
            {
              accessor: 'recipients',
              title: t(($) => $.overview.sends.recipients),
              textAlign: 'right',
              render: recipients,
            },
            {
              accessor: 'clickRate',
              title: t(($) => $.overview.sends.clickRate),
              textAlign: 'right',
              render: (b) => (b.status === 'sent' ? formatPercent(b.stats.clickRate) : '-'),
            },
          ]}
        />
      )}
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
    </Stack>
  )
}

// SendsBlock replaces the create cards and the list of what was created last: what is going out
// and what went out tells more than creation order, and creating is a button in its header. It
// is live, not bound to the page's period.
export function SendsBlock({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  return (
    <Card withBorder padding="lg">
      <Stack gap="md">
        <PageHeader order={4} title={t(($) => $.overview.sends.title)}>
          <Button.Group>
            {/* An automation and a broadcast are each created in a modal of its list, which a page
                of another feature cannot open (easement.yml, web-pages): each Add leads to the
                list. */}
            <AddButtonLink
              label={t(($) => $.automations.addAutomation)}
              to={automationsRoute.to}
              params={{ workspaceId }}
            />
            <AddButtonLink
              label={t(($) => $.broadcasts.addBroadcast)}
              to={broadcastsRoute.to}
              params={{ workspaceId }}
            />
          </Button.Group>
        </PageHeader>
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.overview.sends.loadError)}
        >
          <SendsTable workspaceId={workspaceId} />
        </QueryBoundary>
      </Stack>
    </Card>
  )
}
