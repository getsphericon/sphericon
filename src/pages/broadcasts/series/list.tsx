import { Menu, Stack, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import {
  IconArchive,
  IconArchiveOff,
  IconEye,
  IconPencil,
  IconPlayerPause,
  IconUpload,
} from '@tabler/icons-react'
import { linkOptions, Outlet } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ChannelIcon } from '../../../components/ChannelIcon.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { PagedTable } from '../../../components/PagedTable.tsx'
import { AddButtonLink, EmptyAddLink } from '../../../components/PageHeader.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import type { SiteBroadcastSeriesResource } from '../../../generated/site-orval/models.ts'
import { getSiteBroadcastSeriesListQueryOptions } from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.ts'
import { Route as seriesListRoute } from '../../../routes/workspaces/$workspaceId/broadcast-series.tsx'
import { Route as newSeriesRoute } from '../../../routes/workspaces/$workspaceId/broadcast-series/new.tsx'
import { Route as seriesRoute } from '../../../routes/workspaces/$workspaceId/broadcast-series_/$broadcastSeriesId/index.tsx'
import { withPage } from '../../../searchSchemas.ts'
import { BROADCAST_CHANNELS } from '../../../utils/broadcastRoutes.ts'
import { broadcastSeriesEditRoutes } from '../../../utils/broadcastSeriesRoutes.ts'
import { broadcastSeriesListParams } from '../../../utils/listParams.ts'
import { offersPublication, publicationLabel } from '../../../utils/publicationDecision.ts'
import { SeriesStatus } from './SeriesStatus.tsx'
import { usePublishSeriesReview } from './usePublishSeriesReview.tsx'
import { useSeriesActions } from './useSeriesActions.ts'
import { useSeriesScheduleText } from './useSeriesScheduleText.ts'

// The Broadcast series of the Workspace, of every Channel (ADR 0135).
export function BroadcastSeriesListPage() {
  const { t } = useTranslation()
  const { workspaceId } = seriesListRoute.useParams()
  const search = seriesListRoute.useSearch()
  const routeNavigate = seriesListRoute.useNavigate()
  const scheduleText = useSeriesScheduleText()
  const actions = useSeriesActions(workspaceId)
  const publishReview = usePublishSeriesReview()
  const pageOf = (record: SiteBroadcastSeriesResource) =>
    linkOptions({
      to: seriesRoute.to,
      params: { workspaceId, broadcastSeriesId: record.id },
    })

  return (
    <Stack flex={1}>
      {publishReview.modal}
      <PagedTable
        onPageChange={(next) => void routeNavigate({ search: withPage(next) })}
        options={getSiteBroadcastSeriesListQueryOptions(
          workspaceId,
          broadcastSeriesListParams(search),
        )}
        search={search}
        loadErrorTitle={t(($) => $.alerts.broadcastSeriesLoadErrorTitle)}
        collection={t(($) => $.nav.broadcastSeries)}
        pageHeader={{
          description: 'broadcastSeries',
          add: (
            <AddButtonLink
              label={t(($) => $.broadcastSeries.add)}
              to={newSeriesRoute.to}
              params={{ workspaceId }}
              search
            />
          ),
          toolbar: (
            <>
              <DataGrid.SelectFilter
                column="channel"
                data={BROADCAST_CHANNELS.map((value) => ({
                  value,
                  label: t(($) => $.broadcasts.channels[value]),
                }))}
              />
              <DataGrid.ToggleFilter column="archived" />
            </>
          ),
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.broadcasts.searchPlaceholder)} />,
        }}
        empty={{
          title: t(($) => $.broadcastSeries.noRecords),
          action: (
            <EmptyAddLink
              label={t(($) => $.broadcastSeries.add)}
              to={newSeriesRoute.to}
              params={{ workspaceId }}
              search
            />
          ),
        }}
        columnVisibility={{ archived: false }}
        rowClick={{ link: pageOf }}
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.broadcasts.nameLabel),
            // What it sends is under the name: series of similar names differ by it.
            cell: ({ row: { original: record } }) => (
              <Stack gap={0}>
                <RowLink link={pageOf(record)}>{record.name}</RowLink>
                <Text size="xs" c="dimmed">
                  {record.feedUrl ?? t(($) => $.broadcastSeries.checklist.feedEmpty)}
                </Text>
              </Stack>
            ),
          },
          {
            accessorKey: 'channel',
            header: t(($) => $.broadcasts.channelLabel),
            filterFn: selectFilterFn,
            cell: ({ row }) => <ChannelIcon channel={row.original.channel} />,
          },
          {
            id: 'status',
            header: t(($) => $.broadcasts.statusLabel),
            cell: ({ row }) => <SeriesStatus series={row.original} withDraftDetails />,
          },
          {
            id: 'schedule',
            header: t(($) => $.broadcastSeries.scheduleLabel),
            cell: ({ row }) => scheduleText(row.original.schedule),
          },
          {
            id: 'next',
            header: t(($) => $.broadcastSeries.nextLabel),
            cell: ({ row: { original: record } }) =>
              record.nextOccurrenceAt === null ? (
                '-'
              ) : (
                <RelativeTime value={record.nextOccurrenceAt} />
              ),
          },
          {
            // Filters by, not shown: the grid's toggle chip lists the archived series instead of the
            // kept ones (archivableSearch).
            id: 'archived',
            accessorFn: (record) => Boolean(record.archivedAt),
            header: t(($) => $.archive.archived),
            filterFn: 'equals',
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) => (
              <RowActionsMenu>
                <MenuItemLink leftSection={<Icon icon={IconEye} />} {...pageOf(record)}>
                  {t(($) => $.actions.view)}
                </MenuItemLink>
                <MenuItemLink
                  leftSection={<Icon icon={IconPencil} />}
                  disabled={Boolean(record.archivedAt)}
                  to={broadcastSeriesEditRoutes[record.channel]}
                  params={{ workspaceId, broadcastSeriesId: record.id }}
                >
                  {t(($) => $.actions.edit)}
                </MenuItemLink>
                {!record.archivedAt && offersPublication(record.publicationDecision) && (
                  <Menu.Item
                    leftSection={<Icon icon={IconUpload} />}
                    onClick={() =>
                      publishReview.review({
                        broadcastSeriesId: record.id,
                        publish: (revision) => actions.publish(record.id, revision),
                      })
                    }
                  >
                    {publicationLabel(t, record.publicationDecision)}
                  </Menu.Item>
                )}
                {record.activityState === 'active' && (
                  <Menu.Item
                    leftSection={<Icon icon={IconPlayerPause} />}
                    onClick={() => actions.deactivate(record)}
                  >
                    {t(($) => $.broadcastSeries.deactivate)}
                  </Menu.Item>
                )}
                {record.archivedAt ? (
                  <Menu.Item
                    leftSection={<Icon icon={IconArchiveOff} />}
                    onClick={() => actions.restore(record.id)}
                  >
                    {t(($) => $.actions.unarchive)}
                  </Menu.Item>
                ) : (
                  <Menu.Item
                    leftSection={<Icon icon={IconArchive} />}
                    onClick={() => actions.archive(record.id)}
                  >
                    {t(($) => $.actions.archive)}
                  </Menu.Item>
                )}
              </RowActionsMenu>
            ),
          },
        ]}
      />
      <Outlet />
    </Stack>
  )
}
