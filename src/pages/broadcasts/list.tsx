import { Group, Menu, Stack, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import {
  IconArchive,
  IconArchiveOff,
  IconCalendarOff,
  IconChartBar,
  IconPencil,
  IconX,
} from '@tabler/icons-react'
import { linkOptions, Outlet } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { BroadcastHoldStatus } from '../../components/BroadcastHoldStatus.tsx'
import { BroadcastStatus } from '../../components/BroadcastStatus.tsx'
import {
  BroadcastClickRate,
  BroadcastRecipients,
  BroadcastWhen,
} from '../../components/BroadcastSummaryCells.tsx'
import { ChannelIcon } from '../../components/ChannelIcon.tsx'
import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink, EmptyAddLink } from '../../components/PageHeader.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import {
  BroadcastChannel as zBroadcastChannel,
  BroadcastSendState as zBroadcastSendState,
} from '../../generated/site-orval/forms.ts'
import type { SiteBroadcastSummary } from '../../generated/site-orval/models.ts'
import {
  useSiteBroadcastsArchive,
  useSiteBroadcastsUnarchive,
  getSiteBroadcastsListQueryOptions,
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts.tsx'
import { Route as newBroadcastRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { broadcastsListParams } from '../../utils/listParams.ts'
import { useCancelBroadcast } from './cancelBroadcast.tsx'
import { useUnscheduleBroadcast } from './unscheduleBroadcast.tsx'

export function BroadcastsListPage() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = broadcastsRoute.useParams()
  const broadcastReport = (record: SiteBroadcastSummary) =>
    linkOptions({
      to: broadcastRoutes[record.channel].report,
      params: { workspaceId, broadcastId: record.id },
    })

  const archiveBroadcast = useSiteBroadcastsArchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.broadcastArchived)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastArchiveErrorTitle),
        ),
    },
  })
  const restoreBroadcast = useSiteBroadcastsUnarchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.broadcastRestored)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastRestoreErrorTitle),
        ),
    },
  })
  const cancelBroadcast = useCancelBroadcast(workspaceId)
  const unscheduleBroadcast = useUnscheduleBroadcast(workspaceId)
  const search = broadcastsRoute.useSearch()
  const routeNavigate = broadcastsRoute.useNavigate()
  const empty = {
    title: t(($) => $.broadcasts.noRecords),
    action: (
      <EmptyAddLink
        label={t(($) => $.broadcasts.addBroadcast)}
        to={newBroadcastRoute.to}
        params={{ workspaceId }}
        search
      />
    ),
  }

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void routeNavigate({ search: withPage(next) })}
        options={getSiteBroadcastsListQueryOptions(workspaceId, broadcastsListParams(search))}
        search={search}
        loadErrorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
        collection={t(($) => $.nav.broadcasts)}
        pageHeader={{
          description: 'broadcasts',
          add: (
            <AddButtonLink
              label={t(($) => $.broadcasts.addBroadcast)}
              to={newBroadcastRoute.to}
              params={{ workspaceId }}
              search
            />
          ),
          toolbar: (
            <>
              <DataGrid.SelectFilter
                column="channel"
                data={zBroadcastChannel.options.map((value) => ({
                  value,
                  label: t(($) => $.broadcasts.channels[value]),
                }))}
              />
              <DataGrid.SelectFilter
                column="sendState"
                data={zBroadcastSendState.options.map((value) => ({
                  value,
                  label: t(($) => $.broadcasts.status[value]),
                }))}
              />
              <DataGrid.ToggleFilter column="archived" />
            </>
          ),
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.broadcasts.searchPlaceholder)} />,
        }}
        empty={empty}
        columnVisibility={{ archived: false }}
        rowClick={{ link: broadcastReport }}
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.broadcasts.nameLabel),
            cell: ({ row }) => (
              <RowLink link={broadcastReport(row.original)}>{row.original.name}</RowLink>
            ),
          },
          {
            accessorKey: 'channel',
            header: t(($) => $.broadcasts.channelLabel),
            filterFn: selectFilterFn,
            cell: ({ row }) => <ChannelIcon channel={row.original.channel} />,
          },
          {
            accessorKey: 'sendState',
            header: t(($) => $.broadcasts.statusLabel),
            filterFn: selectFilterFn,
            cell: ({ row: { original: record } }) => (
              <Group gap="xs">
                <BroadcastStatus sendState={record.sendState} />
                {record.holdReason && <BroadcastHoldStatus />}
                {record.sendState === 'cancelled' && (
                  <Text size="sm" c="dimmed">
                    {t(($) => $.broadcasts.cancel.unsent, { count: record.stats.cancelledCount })}
                  </Text>
                )}
              </Group>
            ),
          },
          {
            id: 'when',
            header: t(($) => $.broadcasts.whenLabel),
            cell: ({ row: { original: record } }) => <BroadcastWhen broadcast={record} />,
          },
          {
            id: 'recipients',
            header: t(($) => $.broadcasts.recipientsLabel),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => <BroadcastRecipients broadcast={record} />,
          },
          {
            id: 'clickRate',
            header: t(($) => $.broadcasts.clickRateLabel),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => <BroadcastClickRate broadcast={record} />,
          },
          {
            // Filters by, not shown: the grid's toggle chip lists the archived broadcasts instead of
            // the kept ones (archivableSearch).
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
                <MenuItemLink
                  leftSection={<Icon icon={IconChartBar} />}
                  to={broadcastRoutes[record.channel].report}
                  params={{ workspaceId, broadcastId: record.id }}
                >
                  {t(($) => $.actions.report)}
                </MenuItemLink>
                <MenuItemLink
                  leftSection={<Icon icon={IconPencil} />}
                  disabled={record.sendState !== 'draft' || Boolean(record.archivedAt)}
                  to={broadcastRoutes[record.channel].edit}
                  params={{ workspaceId, broadcastId: record.id }}
                >
                  {t(($) => $.actions.edit)}
                </MenuItemLink>
                {record.sendState === 'scheduled' && (
                  <Menu.Item
                    leftSection={<Icon icon={IconCalendarOff} />}
                    disabled={unscheduleBroadcast.isPending}
                    onClick={() => unscheduleBroadcast.unschedule(record.id)}
                  >
                    {t(($) => $.broadcasts.unschedule)}
                  </Menu.Item>
                )}
                {record.sendState === 'sending' && (
                  <Menu.Item
                    leftSection={<Icon icon={IconX} />}
                    onClick={() => cancelBroadcast(record)}
                  >
                    {t(($) => $.broadcasts.cancel.action)}
                  </Menu.Item>
                )}
                {record.sendState !== 'scheduled' &&
                  record.sendState !== 'sending' &&
                  (record.archivedAt ? (
                    <Menu.Item
                      leftSection={<Icon icon={IconArchiveOff} />}
                      onClick={() =>
                        restoreBroadcast.mutate({ workspaceId, broadcastId: record.id })
                      }
                    >
                      {t(($) => $.actions.unarchive)}
                    </Menu.Item>
                  ) : (
                    <Menu.Item
                      leftSection={<Icon icon={IconArchive} />}
                      onClick={() =>
                        archiveBroadcast.mutate({ workspaceId, broadcastId: record.id })
                      }
                    >
                      {t(($) => $.actions.archive)}
                    </Menu.Item>
                  ))}
              </RowActionsMenu>
            ),
          },
        ]}
      />
      <Outlet />
    </Stack>
  )
}
