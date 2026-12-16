import { Badge, Button, Group, Menu, Stack, Tabs, Text } from '@mantine/core'
import { IconArchive, IconArchiveOff, IconX } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { BroadcastSendStateBadge } from '../../components/BroadcastSendStateBadge.tsx'
import { LinkClickTable } from '../../components/LinkClickTable.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { ResourceActionsChevron } from '../../components/ResourceActionsChevron.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { StatusLine } from '../../components/StatusLine.tsx'
import {
  siteBroadcastLinksListOptions,
  siteBroadcastsArchiveMutation,
  siteBroadcastsUnarchiveMutation,
  siteSegmentsGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { BroadcastSendState } from '../../generated/site/types.gen.ts'
import type {
  BroadcastChannel,
  EntityId,
  SiteBroadcastFields,
  SiteBroadcastFigures,
  SiteBroadcastState,
} from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useScheduleText } from '../../hooks/useScheduleText.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { shownSchedule } from '../../utils/broadcastSchedule.ts'
import { BroadcastFigureTable, BroadcastHeadline } from './BroadcastFigures.tsx'
import type { ChannelFigures } from './BroadcastFigures.tsx'
import { BounceHoldAlert, BroadcastHoldAlert } from './BroadcastHold.tsx'
import { useBroadcastKind } from './BroadcastKind.tsx'
import { BroadcastProgress } from './BroadcastProgress.tsx'
import { useCancelBroadcast } from './cancelBroadcast.tsx'
import { useContinueBroadcast } from './continueBroadcast.tsx'

// Where the audience came from (ADR 0065): the Segment, archived or not. Past draft
// the Broadcast holds a copy of the Segment's Condition, so an edit of the Segment since changes
// nothing for it.
function BroadcastAudience({
  workspaceId,
  segmentId: chosen,
  sendState,
}: {
  workspaceId: string
  segmentId: EntityId | null
  sendState: BroadcastSendState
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
      {sendState !== 'draft' && (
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
    <LinkClickTable
      links={links}
      withTitle={false}
      refreshQueryKey={options.queryKey}
      emptyTitle={t(($) => $.broadcastReport.noClicks)}
    />
  )
}

// A tab a Channel's report adds beside All figures and Clicked links.
export interface ReportTab {
  value: string
  label: string
  panel: ReactNode
}

// A Broadcast's report, whatever its Channel (ADR 0210): its header (Edit on a draft, its Channel's
// preview past it), its status, its audience, the key figures and the table of the figures every
// Channel has, typed by the shared figures model, and its links. Its Channel's page reads the rest
// from its own figures model and hands it here: its own key figures and rows (`figures`), its own
// tabs, and `details`, its line beside the status. Every one of them is named by every Channel's
// page, so a Channel added later states what it adds.
export function BroadcastReportView({
  broadcast,
  channel,
  stats,
  figures,
  tabs,
  details,
  preview,
  hardBounces,
}: {
  broadcast: SiteBroadcastState & Pick<SiteBroadcastFields, 'name' | 'segmentId'>
  channel: BroadcastChannel
  stats: SiteBroadcastFigures
  figures: ChannelFigures
  tabs: ReportTab[]
  details: ReactNode
  preview: ReactNode
  /** The messages that bounced hard: only a Channel whose provider reports bounces has it. */
  hardBounces?: number
}) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const { scheduleText } = useScheduleText()
  const schedule = shownSchedule(broadcast.sendState, broadcast.schedule)
  const { workspaceId } = workspaceRoute.useParams()
  const broadcastId = broadcast.id
  const cancelBroadcast = useCancelBroadcast(workspaceId)
  const continueBroadcast = useContinueBroadcast(workspaceId)
  const archive = useResourceMutation({
    mutation: siteBroadcastsArchiveMutation(),
    successMessage: t(($) => $.notifications.broadcastArchived),
    errorTitle: t(($) => $.alerts.broadcastArchiveErrorTitle),
  })
  const restore = useResourceMutation({
    mutation: siteBroadcastsUnarchiveMutation(),
    successMessage: t(($) => $.notifications.broadcastRestored),
    errorTitle: t(($) => $.alerts.broadcastRestoreErrorTitle),
  })
  const path = { workspaceId, id: broadcastId }
  // A scheduled or sending Broadcast is not archived, as in its row's menu.
  const archivable = broadcast.sendState !== 'scheduled' && broadcast.sendState !== 'sending'
  const kind = useBroadcastKind(channel)
  const { edit } = broadcastRoutes[channel]

  return (
    <Stack>
      <PageHeader title={broadcast.name} kind={kind}>
        <Button.Group>
          {/* Only a draft is edited (ADR 0100 keeps an archived one read-only); past it, the page
              shows what the Broadcast sends. */}
          {broadcast.sendState === 'draft' && !broadcast.archivedAt ? (
            <EditLink target={{ to: edit, params: { workspaceId, broadcastId } }} />
          ) : (
            preview
          )}
          {/* The menu holds what the row's menu offers besides Edit (docs/standards/ui.md, "Page
              header"): Archive or Restore, undone by each other, and Cancel, which stops a send
              for good, so it is red and never in view. */}
          {broadcast.sendState === 'sending' || archivable ? (
            <ResourceActionsChevron label={t(($) => $.broadcasts.actions)}>
              {archivable && broadcast.archivedAt ? (
                <Menu.Item
                  leftSection={<IconArchiveOff size={16} />}
                  disabled={restore.isPending}
                  onClick={() => restore.mutate({ path })}
                >
                  {t(($) => $.actions.unarchive)}
                </Menu.Item>
              ) : null}
              {archivable && !broadcast.archivedAt ? (
                <Menu.Item
                  leftSection={<IconArchive size={16} />}
                  disabled={archive.isPending}
                  onClick={() => archive.mutate({ path })}
                >
                  {t(($) => $.actions.archive)}
                </Menu.Item>
              ) : null}
              {broadcast.sendState === 'sending' ? (
                <Menu.Item
                  leftSection={<IconX size={16} />}
                  onClick={() => cancelBroadcast({ ...broadcast, stats })}
                >
                  {t(($) => $.broadcasts.cancel.action)}
                </Menu.Item>
              ) : null}
            </ResourceActionsChevron>
          ) : null}
        </Button.Group>
      </PageHeader>
      {/* What the Broadcast is now, its status first; its Channel is in the header. A Broadcast
          past its draft changes no more, so the line says when it goes or went out, not when it
          changed. */}
      <StatusLine status={<BroadcastSendStateBadge sendState={broadcast.sendState} />}>
        {details}
        {schedule ? (
          <Text size="sm">
            {t(($) => $.broadcasts.scheduledFor, {
              date: scheduleText(schedule),
            })}
          </Text>
        ) : null}
        {stats.firstDueAt && stats.lastDueAt ? (
          <Text size="sm">
            {t(($) => $.broadcastReport.dueSpan, {
              from: formatDateTime(stats.firstDueAt),
              to: formatDateTime(stats.lastDueAt),
            })}
          </Text>
        ) : null}
        {broadcast.sentAt && (
          <Text size="sm">
            {t(($) => $.broadcastReport.sentAt, { date: formatDateTime(broadcast.sentAt) })}
          </Text>
        )}
        <BroadcastAudience
          workspaceId={workspaceId}
          segmentId={broadcast.segmentId}
          sendState={broadcast.sendState}
        />
      </StatusLine>
      {broadcast.holdReason === 'high_bounces' ? (
        <BounceHoldAlert
          hardBounces={hardBounces ?? 0}
          sent={stats.sentCount}
          left={stats.pendingCount}
          onContinue={() =>
            continueBroadcast({
              id: broadcastId,
              name: broadcast.name,
              revision: broadcast.revision,
              left: stats.pendingCount,
            })
          }
        />
      ) : (
        broadcast.holdReason && <BroadcastHoldAlert reason={broadcast.holdReason} />
      )}
      {broadcast.progress && (
        <BroadcastProgress progress={broadcast.progress} notYetDueCount={stats.notYetDueCount} />
      )}

      <BroadcastHeadline stats={stats} channel={figures} />

      <Tabs defaultValue="figures">
        <Tabs.List>
          <Tabs.Tab value="figures">{t(($) => $.broadcastReport.allFigures)}</Tabs.Tab>
          {tabs.map((tab) => (
            <Tabs.Tab key={tab.value} value={tab.value}>
              {tab.label}
            </Tabs.Tab>
          ))}
          <Tabs.Tab value="links">{t(($) => $.linkClicks.title)}</Tabs.Tab>
        </Tabs.List>
        <Tabs.Panel value="figures" pt="md">
          <BroadcastFigureTable
            sendState={broadcast.sendState}
            stats={stats}
            channel={figures}
            send={{ broadcastId, channel }}
          />
        </Tabs.Panel>
        {tabs.map((tab) => (
          <Tabs.Panel key={tab.value} value={tab.value} pt="md">
            {tab.panel}
          </Tabs.Panel>
        ))}
        <Tabs.Panel value="links" pt="md">
          <BroadcastLinks workspaceId={workspaceId} broadcastId={broadcastId} />
        </Tabs.Panel>
      </Tabs>
    </Stack>
  )
}
