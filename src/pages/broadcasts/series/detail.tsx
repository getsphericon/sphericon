import { Button, DataList, Menu, Stack } from '@mantine/core'
import { IconArchive, IconPlayerPause } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { BroadcastStatus } from '../../../components/BroadcastStatus.tsx'
import {
  BroadcastClickRate,
  BroadcastRecipients,
} from '../../../components/BroadcastSummaryCells.tsx'
import { DraftActions } from '../../../components/DraftControls.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { PagedTable } from '../../../components/PagedTable.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ResourceActionsChevron } from '../../../components/ResourceActionsChevron.tsx'
import { EditLink } from '../../../components/ResourceLinks.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import type {
  BroadcastSeriesSkipReason,
  SiteBroadcastSeriesResource,
  SiteBroadcastSummary,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteBroadcastSeriesGetSuspenseQueryOptions,
  getSiteBroadcastSeriesListOccurrencesSuspenseQueryOptions,
  useSiteBroadcastSeriesPublish,
  useSiteBroadcastSeriesRevert,
} from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as seriesListRoute } from '../../../routes/workspaces/$workspaceId/broadcast-series.tsx'
import { Route as seriesRoute } from '../../../routes/workspaces/$workspaceId/broadcast-series_/$broadcastSeriesId/index.tsx'
import { withPage } from '../../../searchSchemas.ts'
import { broadcastRoutes } from '../../../utils/broadcastRoutes.ts'
import { broadcastSeriesEditRoutes } from '../../../utils/broadcastSeriesRoutes.ts'
import { broadcastSeriesOccurrencesListParams } from '../../../utils/listParams.ts'
import { SeriesNotices } from './SeriesNotices.tsx'
import { SeriesStatus } from './SeriesStatus.tsx'
import { usePublishSeriesReview } from './usePublishSeriesReview.tsx'
import { useSeriesActions } from './useSeriesActions.ts'
import { useSeriesScheduleText } from './useSeriesScheduleText.ts'

// A series with its occurrences (ADR 0135): each is the issue it made, with the issue's figures and its
// report a click away, or why it was skipped. Its draft is published or reverted here (ADR 0065).
export function BroadcastSeriesDetailPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastSeriesLoadErrorTitle)}
    >
      <BroadcastSeriesDetail />
    </QueryBoundary>
  )
}

function BroadcastSeriesDetail() {
  const { workspaceId, broadcastSeriesId } = seriesRoute.useParams()
  const { data: series } = useSuspenseQuery(
    getSiteBroadcastSeriesGetSuspenseQueryOptions(workspaceId, broadcastSeriesId),
  )
  return (
    <Stack>
      <SeriesHeader series={series} />
      <SeriesNotices series={series} />
      <SeriesFacts series={series} />
      <Occurrences />
    </Stack>
  )
}

// The name, the status and what can be done: an archived series is only restored.
function SeriesHeader({ series }: { series: SiteBroadcastSeriesResource }) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const { workspaceId, broadcastSeriesId } = seriesRoute.useParams()
  const path = { workspaceId, broadcastSeriesId }
  const actions = useSeriesActions(workspaceId)
  const publishReview = usePublishSeriesReview()
  const onError = (error: unknown) =>
    feedback.error(
      error,
      t(($) => $.alerts.broadcastSeriesStatusErrorTitle),
    )
  const publish = useSiteBroadcastSeriesPublish({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.notifications.broadcastSeriesPublished)),
      onError,
    },
  })
  const revert = useSiteBroadcastSeriesRevert({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.notifications.broadcastSeriesReverted)),
      onError,
    },
  })
  return (
    <>
      {publishReview.modal}
      <PageHeader
        rightSection={<SeriesStatus series={series} />}
        title={series.name}
        description="broadcastSeries"
        trail={
          <AnchorLink to={seriesListRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.broadcastSeries)}
          </AnchorLink>
        }
      >
        {series.archivedAt ? (
          <Button
            variant="default"
            loading={actions.pending}
            onClick={() => actions.restore(series.id)}
          >
            {t(($) => $.actions.unarchive)}
          </Button>
        ) : (
          <DraftActions
            revertTitle={t(($) => $.broadcastSeries.revertTitle)}
            name={series.name}
            pending={series.liveVersion !== null && series.draftVersion !== null}
            decision={series.publicationDecision}
            publishing={publish.isPending || publishReview.reading}
            reverting={revert.isPending}
            onPublish={() =>
              publishReview.review({
                broadcastSeriesId,
                publish: (revision) => publish.mutate({ ...path, data: { revision } }),
              })
            }
            onRevert={() => revert.mutate({ ...path, data: { revision: series.revision } })}
          >
            <EditLink target={{ to: broadcastSeriesEditRoutes[series.channel], params: path }} />
            <ResourceActionsChevron label={t(($) => $.broadcastSeries.actions)}>
              {series.activityState === 'active' && (
                <Menu.Item
                  leftSection={<Icon icon={IconPlayerPause} />}
                  disabled={actions.pending}
                  onClick={() => actions.deactivate(series)}
                >
                  {t(($) => $.broadcastSeries.deactivate)}
                </Menu.Item>
              )}
              <Menu.Item
                leftSection={<Icon icon={IconArchive} />}
                disabled={actions.pending}
                onClick={() => actions.archive(series.id)}
              >
                {t(($) => $.actions.archive)}
              </Menu.Item>
            </ResourceActionsChevron>
          </DraftActions>
        )}
      </PageHeader>
    </>
  )
}

// What the series sends and when: the live version's, or the draft's before the first Publish.
function SeriesFacts({ series }: { series: SiteBroadcastSeriesResource }) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const scheduleText = useSeriesScheduleText()
  const facts = [
    {
      label: t(($) => $.broadcasts.channelLabel),
      value: t(($) => $.broadcasts.channels[series.channel]),
    },
    {
      // The address as text: a Member gave it, and what it answers is a stranger's.
      label: t(($) => $.broadcastSeries.feed.urlLabel),
      value: series.feedUrl ?? t(($) => $.broadcastSeries.checklist.feedEmpty),
    },
    { label: t(($) => $.broadcastSeries.scheduleLabel), value: scheduleText(series.schedule) },
    {
      label: t(($) => $.broadcastSeries.nextLabel),
      value: series.nextOccurrenceAt ? formatDateTime(series.nextOccurrenceAt) : '-',
    },
  ]
  return (
    <DataList>
      {facts.map(({ label, value }) => (
        <DataList.Item key={label}>
          <DataList.ItemLabel>{label}</DataList.ItemLabel>
          <DataList.ItemValue>{value}</DataList.ItemValue>
        </DataList.Item>
      ))}
    </DataList>
  )
}

function Occurrences() {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const search = seriesRoute.useSearch()
  const navigate = seriesRoute.useNavigate()
  const { workspaceId, broadcastSeriesId } = seriesRoute.useParams()
  const reportOf = (issue: SiteBroadcastSummary) =>
    linkOptions({
      to: broadcastRoutes[issue.channel].report,
      params: { workspaceId, broadcastId: issue.id },
    })
  return (
    <PagedTable
      onPageChange={(next) => void navigate({ search: withPage(next) })}
      options={getSiteBroadcastSeriesListOccurrencesSuspenseQueryOptions(
        workspaceId,
        broadcastSeriesId,
        broadcastSeriesOccurrencesListParams(search),
      )}
      search={search}
      loadErrorTitle={t(($) => $.broadcastSeries.issues.loadError)}
      collection={t(($) => $.broadcastSeries.issues.title)}
      pageHeader={{ order: 2 }}
      empty={{ title: t(($) => $.broadcastSeries.issues.empty) }}
      // A skipped occurrence made no issue, so it opens nothing.
      rowClick={{ link: ({ issue }) => (issue ? reportOf(issue) : null) }}
      columns={[
        {
          accessorKey: 'occursAt',
          header: t(($) => $.broadcastSeries.issues.date),
          cell: ({ row: { original: occurrence } }) =>
            occurrence.issue ? (
              <RowLink link={reportOf(occurrence.issue)}>
                {formatDateTime(occurrence.occursAt)}
              </RowLink>
            ) : (
              formatDateTime(occurrence.occursAt)
            ),
        },
        {
          id: 'result',
          header: t(($) => $.broadcastSeries.issues.result),
          cell: ({ row: { original: occurrence } }) =>
            occurrence.issue ? (
              <BroadcastStatus sendState={occurrence.issue.sendState} />
            ) : (
              <Skipped reason={occurrence.skipReason} />
            ),
        },
        {
          id: 'recipients',
          header: t(($) => $.broadcasts.recipientsLabel),
          meta: { align: 'end' },
          cell: ({ row: { original: occurrence } }) =>
            occurrence.issue ? <BroadcastRecipients broadcast={occurrence.issue} /> : '-',
        },
        {
          id: 'clickRate',
          header: t(($) => $.broadcasts.clickRateLabel),
          meta: { align: 'end' },
          cell: ({ row: { original: occurrence } }) =>
            occurrence.issue ? <BroadcastClickRate broadcast={occurrence.issue} /> : '-',
        },
      ]}
    />
  )
}

function Skipped({ reason }: { reason: BroadcastSeriesSkipReason | null }) {
  const { t } = useTranslation()
  return reason === null
    ? '-'
    : t(($) => $.broadcastSeries.issues.skipped, {
        reason: t(($) => $.broadcastSeries.skipReason[reason]),
      })
}
