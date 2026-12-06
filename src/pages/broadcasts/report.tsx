import { Badge, Button, Group, Menu, Stack, Tabs, Text } from '@mantine/core'
import { IconX } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { LinkClickTable } from '../../components/LinkClickTable.tsx'
import { MailboxProviderTable } from '../../components/MailboxProviderTable.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ResourceActionsMenu } from '../../components/ResourceActionsMenu.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import {
  siteBroadcastLinksListOptions,
  siteBroadcastsGetOptions,
  siteSegmentsGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  BroadcastChannel,
  BroadcastStatus,
  EntityId,
  SiteBroadcastResource,
} from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { BroadcastFigureTable, BroadcastHeadline } from './BroadcastFigures.tsx'
import type { BroadcastFigures } from './BroadcastFigures.tsx'
import { BroadcastHoldAlert } from './BroadcastHold.tsx'
import { useBroadcastKind } from './BroadcastKind.tsx'
import { BroadcastMessage, BroadcastPreviewButton } from './BroadcastPreview.tsx'
import { BroadcastProgress } from './BroadcastProgress.tsx'
import { BroadcastStatusBadge } from './BroadcastStatusBadge.tsx'
import { useCancelBroadcast } from './cancelBroadcast.tsx'

// The email's subject, when it tells more than the name above it: none off email, and none when it
// is the name or starts with it, which only repeats the title.
function subjectLine(broadcast: SiteBroadcastResource): string | null {
  if (broadcast.content.channel !== 'email') {
    return null
  }
  const subject = broadcast.content.subject.trim()
  return subject.toLowerCase().startsWith(broadcast.name.trim().toLowerCase()) ? null : subject
}

// Where the audience came from (ADR 0065): the Segment, archived or not. Past draft
// the Broadcast holds a copy of the Segment's Condition, so an edit of the Segment since changes
// nothing for it.
function BroadcastAudience({
  workspaceId,
  segmentId: chosen,
  status,
}: {
  workspaceId: string
  segmentId: EntityId | null
  status: BroadcastStatus
}) {
  const { t } = useTranslation()
  const segmentId = chosen ?? ''
  const segmentQuery = useQuery({
    ...siteSegmentsGetOptions({ path: { workspaceId, id: segmentId } }),
    enabled: segmentId !== '',
  })

  if (segmentId === '') {
    return null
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
      {status !== 'draft' && (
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
  const { t } = useTranslation()
  const options = siteBroadcastLinksListOptions({ path: { workspaceId, broadcastId } })
  const links = useQuery(options).data?.items ?? []
  return (
    <>
      <TableRefresh queryKey={options.queryKey} />
      {links.length === 0 ? (
        <Text size="sm" c="dimmed">
          {t(($) => $.broadcastReport.noClicks)}
        </Text>
      ) : (
        <LinkClickTable links={links} withTitle={false} />
      )}
    </>
  )
}

// What the report reads of a Broadcast of any Channel (ADR 0210).
export interface ReportedBroadcast {
  id: EntityId
  name: string
  status: BroadcastStatus
  archivedAt: string | null
  sentAt: string | null
  segmentId: EntityId | null
  holdReason: SiteBroadcastResource['holdReason']
  progress: SiteBroadcastResource['progress']
  content: { channel: BroadcastChannel }
  stats: BroadcastFigures
}

// A Broadcast's report, whatever its Channel: its header (Edit on a draft, its Channel's preview past
// it), its status, its audience, its key figures and a table of every figure its Channel reports,
// the split by mailbox provider where its Channel reports one, and its links. `subject` is the line
// beside the status on a Channel whose message has one.
export function BroadcastReportView({
  broadcast,
  preview,
  subject = null,
}: {
  broadcast: ReportedBroadcast
  preview: ReactNode
  subject?: string | null
}) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const { workspaceId } = workspaceRoute.useParams()
  const broadcastId = broadcast.id
  const cancelBroadcast = useCancelBroadcast(workspaceId)
  const kind = useBroadcastKind(broadcast.content.channel)
  const { edit } = broadcastRoutes[broadcast.content.channel]
  // A split by provider with no message sent to any has no tab, as MailboxProviderTable has no
  // table for it: a row of zeros says nothing.
  const providers = broadcast.stats.mailboxProviders?.some((row) => row.delivered.denominator > 0)
    ? broadcast.stats.mailboxProviders
    : null

  return (
    <Stack>
      <PageHeader title={broadcast.name} kind={kind}>
        <Button.Group>
          {/* Only a draft is edited (ADR 0100 keeps an archived one read-only); past it, the page
              shows what the Broadcast sends. */}
          {broadcast.status === 'draft' && !broadcast.archivedAt ? (
            <EditLink target={{ to: edit, params: { workspaceId, broadcastId } }} />
          ) : (
            preview
          )}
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
        </Button.Group>
      </PageHeader>
      {/* What the Broadcast is now, its status first; its Channel is in the header. */}
      <Group gap="lg" c="dimmed">
        <BroadcastStatusBadge status={broadcast.status} />
        {subject !== null && (
          <Text size="sm">{t(($) => $.broadcastReport.subject, { subject })}</Text>
        )}
        {broadcast.sentAt && (
          <Text size="sm">
            {t(($) => $.broadcastReport.sentAt, { date: formatDateTime(broadcast.sentAt) })}
          </Text>
        )}
        <BroadcastAudience
          workspaceId={workspaceId}
          segmentId={broadcast.segmentId}
          status={broadcast.status}
        />
      </Group>
      {broadcast.holdReason && <BroadcastHoldAlert reason={broadcast.holdReason} />}
      {broadcast.progress && <BroadcastProgress progress={broadcast.progress} />}

      <BroadcastHeadline stats={broadcast.stats} />

      <Tabs defaultValue="figures">
        <Tabs.List>
          <Tabs.Tab value="figures">{t(($) => $.broadcastReport.allFigures)}</Tabs.Tab>
          {providers && <Tabs.Tab value="providers">{t(($) => $.mailboxProviders.title)}</Tabs.Tab>}
          <Tabs.Tab value="links">{t(($) => $.linkClicks.title)}</Tabs.Tab>
        </Tabs.List>
        <Tabs.Panel value="figures" pt="md">
          <BroadcastFigureTable status={broadcast.status} stats={broadcast.stats} />
        </Tabs.Panel>
        {providers && (
          <Tabs.Panel value="providers" pt="md">
            <MailboxProviderTable rows={providers} withTitle={false} />
          </Tabs.Panel>
        )}
        <Tabs.Panel value="links" pt="md">
          <BroadcastLinks workspaceId={workspaceId} broadcastId={broadcastId} />
        </Tabs.Panel>
      </Tabs>
    </Stack>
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

// The report of an email or Telegram Broadcast through the shared endpoint; a Broadcast of a Channel
// with pages of its own (ADR 0210) opens its report there.
function BroadcastReport() {
  const { workspaceId, broadcastId } = broadcastsReportRoute.useParams()
  const broadcast = useSuspenseQuery(
    siteBroadcastsGetOptions({ path: { workspaceId, id: broadcastId } }),
  ).data
  const { report } = broadcastRoutes[broadcast.channel]
  if (report !== broadcastsReportRoute.to) {
    return <Navigate to={report} params={{ workspaceId, broadcastId }} replace />
  }
  return (
    <BroadcastReportView
      broadcast={broadcast}
      subject={subjectLine(broadcast)}
      preview={
        <BroadcastPreviewButton mergeTags={broadcast.content.channel !== 'telegram'}>
          <BroadcastMessage content={broadcast.content} />
        </BroadcastPreviewButton>
      }
    />
  )
}
