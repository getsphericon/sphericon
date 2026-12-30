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
import { AddResultInvitation } from '../../components/results/AddResultInvitation.tsx'
import { ResultCreditNote } from '../../components/results/ResultCreditNote.tsx'
import { StillCounting } from '../../components/results/StillCounting.tsx'
import { whileCounting } from '../../components/results/whileCounting.ts'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SegmentAudience } from '../../components/segments/SegmentAudience.tsx'
import type {
  BroadcastChannel,
  SiteBroadcastFields,
  SiteBroadcastFigures,
  SiteBroadcastLinkClicks,
  SiteBroadcastState,
} from '../../generated/site-orval/models.ts'
import { getSiteBroadcastLinksListQueryOptions } from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useScheduleText } from '../../hooks/useScheduleText.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { shownSchedule } from '../../utils/broadcastSchedule.ts'
import { isArchivable, useArchiveBroadcast } from './archiveBroadcast.ts'
import { BroadcastFigureTable, BroadcastHeadline } from './BroadcastFigures.tsx'
import type { ChannelFigures } from './BroadcastFigures.tsx'
import { BroadcastReportHold } from './BroadcastHold.tsx'
import { BroadcastProgress } from './BroadcastProgress.tsx'
import { useCancelBroadcast } from './cancelBroadcast.tsx'
import { useUnscheduleBroadcast } from './unscheduleBroadcast.tsx'
import { VariantFigures } from './VariantFigures.tsx'

// The per-link figures load beside the report: while they fail or are empty, the report stays.
function BroadcastLinks({
  workspaceId,
  broadcastId,
  results,
}: {
  workspaceId: string
  broadcastId: string
  /** The Results of the report, each a column of the table. */
  results: SiteBroadcastFigures['results']
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const options = getSiteBroadcastLinksListQueryOptions(workspaceId, broadcastId)
  // While a Result's past is being credited, the counts by link grow as the report's do.
  const links = useQuery({ ...options, refetchInterval: whileCounting(results) }).data?.items ?? []
  return (
    <LinkClickTable
      links={links}
      extraColumns={results.map(({ resultId, name, counting }) => ({
        id: resultId,
        // A partial count is marked at its column, as the report's own figure is.
        header: () => (
          <>
            {name}
            <StillCounting counting={counting} />
          </>
        ),
        meta: { align: 'end' },
        cell: ({ row: { original: link } }: { row: { original: SiteBroadcastLinkClicks } }) =>
          formatNumber(link.results.find((counted) => counted.resultId === resultId)?.count ?? 0),
      }))}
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
  onReplaceTemplate,
}: {
  broadcast: SiteBroadcastState & Pick<SiteBroadcastFields, 'name' | 'segmentId' | 'testShare'>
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
  /** Picks another template for a Broadcast held for the one it has. */
  onReplaceTemplate?: () => void
}) {
  const { t } = useTranslation()
  const { formatZonedDateTime } = useFormat()
  const { scheduleText } = useScheduleText()
  const schedule = shownSchedule(broadcast.sendState, broadcast.schedule)
  const { workspaceId } = workspaceRoute.useParams()
  const broadcastId = broadcast.id
  const cancelBroadcast = useCancelBroadcast(workspaceId)
  const unscheduleBroadcast = useUnscheduleBroadcast(workspaceId)
  const { archive, restore } = useArchiveBroadcast()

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
            {isArchivable(broadcast.sendState) &&
              (broadcast.archivedAt ? (
                <Menu.Item
                  leftSection={<Icon icon={IconArchiveOff} />}
                  disabled={restore.isPending}
                  onClick={() => restore.mutate({ workspaceId, broadcastId })}
                >
                  {t(($) => $.actions.unarchive)}
                </Menu.Item>
              ) : (
                <Menu.Item
                  leftSection={<Icon icon={IconArchive} />}
                  disabled={archive.isPending}
                  onClick={() => archive.mutate({ workspaceId, broadcastId })}
                >
                  {t(($) => $.actions.archive)}
                </Menu.Item>
              ))}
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
                    from: formatZonedDateTime(stats.firstDueAt),
                    to: formatZonedDateTime(stats.lastDueAt),
                  })}
                </div>
              ) : null}
              {broadcast.sentAt ? (
                <div>
                  {t(($) => $.broadcastReport.sentAt, {
                    date: formatZonedDateTime(broadcast.sentAt),
                  })}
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
        onReplaceTemplate={onReplaceTemplate}
      />
      {broadcast.progress && (
        <BroadcastProgress progress={broadcast.progress} notYetDueCount={stats.notYetDueCount} />
      )}

      <BroadcastHeadline stats={stats} channel={figures} />

      <Tabs defaultValue="figures">
        <Tabs.List>
          <Tabs.Tab value="figures">{t(($) => $.broadcastReport.allFigures)}</Tabs.Tab>
          {stats.variants.length > 0 && (
            <Tabs.Tab value="variants">{t(($) => $.broadcasts.splitTest.variants)}</Tabs.Tab>
          )}
          {tabs.map((tab) => (
            <Tabs.Tab key={tab.value} value={tab.value}>
              {tab.label}
            </Tabs.Tab>
          ))}
          <Tabs.Tab value="links">{t(($) => $.linkClicks.title)}</Tabs.Tab>
        </Tabs.List>
        <Tabs.Panel value="figures" pt="md">
          <Stack>
            <BroadcastFigureTable
              sendState={broadcast.sendState}
              stats={stats}
              channel={figures}
              send={{ broadcastId, channel }}
            />
            {stats.results.length === 0 ? (
              <AddResultInvitation workspaceId={workspaceId} />
            ) : (
              <ResultCreditNote />
            )}
          </Stack>
        </Tabs.Panel>
        {stats.variants.length > 0 && (
          <Tabs.Panel value="variants" pt="md">
            <VariantFigures broadcast={broadcast} variants={stats.variants} />
          </Tabs.Panel>
        )}
        {tabs.map((tab) => (
          <Tabs.Panel key={tab.value} value={tab.value} pt="md">
            {tab.panel}
          </Tabs.Panel>
        ))}
        <Tabs.Panel value="links" pt="md">
          <BroadcastLinks
            workspaceId={workspaceId}
            broadcastId={broadcastId}
            results={stats.results}
          />
        </Tabs.Panel>
      </Tabs>
    </Stack>
  )
}
