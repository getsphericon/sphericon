import { Button, DataList, Menu, Stack, Tabs } from '@mantine/core'
import { IconArchive, IconArchiveOff, IconCalendarOff, IconX } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { BroadcastStatus } from '../../components/BroadcastStatus.tsx'
import { Icon } from '../../components/Icon.tsx'
import { LinkClickTable } from '../../components/LinkClickTable.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { ResourceActionsChevron } from '../../components/ResourceActionsChevron.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SegmentAudience } from '../../components/segments/SegmentAudience.tsx'
import type {
  BroadcastChannel,
  SiteBroadcastFields,
  SiteBroadcastFigures,
  SiteBroadcastState,
} from '../../generated/site-orval/models.ts'
import {
  getSiteBroadcastLinksListQueryOptions,
  useSiteBroadcastsArchive,
  useSiteBroadcastsUnarchive,
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useScheduleText } from '../../hooks/useScheduleText.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { shownSchedule } from '../../utils/broadcastSchedule.ts'
import { BroadcastFigureTable, BroadcastHeadline } from './BroadcastFigures.tsx'
import type { ChannelFigures } from './BroadcastFigures.tsx'
import { BroadcastReportHold } from './BroadcastHold.tsx'
import { BroadcastProgress } from './BroadcastProgress.tsx'
import { useCancelBroadcast } from './cancelBroadcast.tsx'
import { useUnscheduleBroadcast } from './unscheduleBroadcast.tsx'

// The per-link figures load beside the report: while they fail or are empty, the report stays.
function BroadcastLinks({
  workspaceId,
  broadcastId,
}: {
  workspaceId: string
  broadcastId: string
}) {
  const { t } = useTranslation()
  const options = getSiteBroadcastLinksListQueryOptions(workspaceId, broadcastId)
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
  contentRefusals,
  contentHeldAt,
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
  contentRefusals?: number | undefined
  contentHeldAt?: string | undefined
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const { scheduleText } = useScheduleText()
  const schedule = shownSchedule(broadcast.sendState, broadcast.schedule)
  const { workspaceId } = workspaceRoute.useParams()
  const broadcastId = broadcast.id
  const cancelBroadcast = useCancelBroadcast(workspaceId)
  const unscheduleBroadcast = useUnscheduleBroadcast(workspaceId)
  const archive = useSiteBroadcastsArchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.broadcastArchived)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastArchiveErrorTitle),
        ),
    },
  })
  const restore = useSiteBroadcastsUnarchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.broadcastRestored)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastRestoreErrorTitle),
        ),
    },
  })

  // A scheduled or sending Broadcast is not archived, as in its row's menu.
  const archivable = broadcast.sendState !== 'scheduled' && broadcast.sendState !== 'sending'
  const { edit } = broadcastRoutes[channel]

  return (
    <Stack>
      <PageHeader
        title={broadcast.name}
        rightSection={<BroadcastStatus sendState={broadcast.sendState} />}
        description="broadcasts"
        trail={
          <AnchorLink to={broadcastsRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.broadcasts)}
          </AnchorLink>
        }
      >
        <Button.Group>
          {/* Only a draft is edited (ADR 0100 keeps an archived one read-only); past it, the page
              shows what the Broadcast sends. */}
          {broadcast.sendState === 'draft' && !broadcast.archivedAt ? (
            <EditLink target={{ to: edit, params: { workspaceId, broadcastId } }} />
          ) : (
            preview
          )}
          {/* The menu holds what the row's menu offers besides Edit (docs/standards/ui.md, "Page
              header"): Archive or Restore, undone by each other, Unschedule, undone by Schedule, and
              Cancel, which stops a send for good, so it is never in view. Every send state has one
              of them. */}
          <ResourceActionsChevron label={t(($) => $.broadcasts.actions)}>
            {archivable && broadcast.archivedAt ? (
              <Menu.Item
                leftSection={<Icon icon={IconArchiveOff} />}
                disabled={restore.isPending}
                onClick={() => restore.mutate({ workspaceId, broadcastId })}
              >
                {t(($) => $.actions.unarchive)}
              </Menu.Item>
            ) : null}
            {archivable && !broadcast.archivedAt ? (
              <Menu.Item
                leftSection={<Icon icon={IconArchive} />}
                disabled={archive.isPending}
                onClick={() => archive.mutate({ workspaceId, broadcastId })}
              >
                {t(($) => $.actions.archive)}
              </Menu.Item>
            ) : null}
            {broadcast.sendState === 'scheduled' ? (
              <Menu.Item
                leftSection={<Icon icon={IconCalendarOff} />}
                disabled={unscheduleBroadcast.isPending}
                onClick={() => unscheduleBroadcast.unschedule(broadcastId)}
              >
                {t(($) => $.broadcasts.unschedule)}
              </Menu.Item>
            ) : null}
            {broadcast.sendState === 'sending' ? (
              <Menu.Item
                leftSection={<Icon icon={IconX} />}
                onClick={() => cancelBroadcast({ ...broadcast, stats })}
              >
                {t(($) => $.broadcasts.cancel.action)}
              </Menu.Item>
            ) : null}
          </ResourceActionsChevron>
        </Button.Group>
      </PageHeader>
      <DataList>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.broadcasts.channelLabel)}</DataList.ItemLabel>
          <DataList.ItemValue>{t(($) => $.broadcasts.channels[channel])}</DataList.ItemValue>
        </DataList.Item>
        {details}
        {schedule || stats.firstDueAt || broadcast.sentAt ? (
          <DataList.Item>
            <DataList.ItemLabel>{t(($) => $.broadcasts.whenLabel)}</DataList.ItemLabel>
            <DataList.ItemValue>
              {schedule ? (
                <div>{t(($) => $.broadcasts.scheduledFor, { date: scheduleText(schedule) })}</div>
              ) : null}
              {stats.firstDueAt && stats.lastDueAt ? (
                <div>
                  {t(($) => $.broadcastReport.dueSpan, {
                    from: formatDateTime(stats.firstDueAt),
                    to: formatDateTime(stats.lastDueAt),
                  })}
                </div>
              ) : null}
              {broadcast.sentAt ? (
                <div>
                  {t(($) => $.broadcastReport.sentAt, { date: formatDateTime(broadcast.sentAt) })}
                </div>
              ) : null}
            </DataList.ItemValue>
          </DataList.Item>
        ) : null}
        {broadcast.segmentId === null ? null : (
          <DataList.Item>
            <DataList.ItemLabel>{t(($) => $.broadcasts.audience.label)}</DataList.ItemLabel>
            <DataList.ItemValue>
              <SegmentAudience
                labelled
                workspaceId={workspaceId}
                segmentId={broadcast.segmentId}
                segmentVersion={broadcast.segmentVersion}
              />
            </DataList.ItemValue>
          </DataList.Item>
        )}
      </DataList>
      <BroadcastReportHold
        workspaceId={workspaceId}
        broadcast={broadcast}
        hardBounces={hardBounces}
        contentRefusals={contentRefusals}
        contentHeldAt={contentHeldAt}
        sent={stats.sentCount}
        left={stats.pendingCount}
      />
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
