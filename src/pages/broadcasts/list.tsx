import { Button, Group, Menu, Stack, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { useDisclosure } from '@mantine/hooks'
import { IconArchive, IconArchiveOff, IconChartBar, IconPencil, IconX } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ArchiveViewControl } from '../../components/ArchiveViewControl.tsx'
import { BroadcastStatusBadge } from '../../components/BroadcastStatusBadge.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButton } from '../../components/PageHeader.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import {
  siteBroadcastsArchiveMutation,
  siteBroadcastsUnarchiveMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteBroadcastSummary } from '../../generated/site/types.gen.ts'
import { zBroadcastChannel, zBroadcastStatus } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { broadcastsListQuery } from '../../utils/listQueries.ts'
import { BroadcastHoldBadge } from './BroadcastHold.tsx'
import { useCancelBroadcast } from './cancelBroadcast.tsx'
import { CreateBroadcastModal } from './CreateBroadcastModal.tsx'

export function BroadcastsListPage() {
  const { t } = useTranslation()
  const { workspaceId } = broadcastsRoute.useParams()
  const broadcastReport = (record: SiteBroadcastSummary) =>
    linkOptions({
      to: broadcastRoutes[record.channel].report,
      params: { workspaceId, broadcastId: record.id },
    })

  const archiveBroadcast = useResourceMutation({
    mutation: siteBroadcastsArchiveMutation(),
    successMessage: t(($) => $.notifications.broadcastArchived),
    errorTitle: t(($) => $.alerts.broadcastArchiveErrorTitle),
  })
  const restoreBroadcast = useResourceMutation({
    mutation: siteBroadcastsUnarchiveMutation(),
    successMessage: t(($) => $.notifications.broadcastRestored),
    errorTitle: t(($) => $.alerts.broadcastRestoreErrorTitle),
  })
  const cancelBroadcast = useCancelBroadcast(workspaceId)
  const [createOpened, { open: openCreate, close: closeCreate }] = useDisclosure(false)
  const search = broadcastsRoute.useSearch()
  const { archived } = search
  const routeNavigate = broadcastsRoute.useNavigate()
  // A change of the view keeps the filters and starts again from the first page.
  const changeFilter = (patch: Partial<ReturnType<typeof broadcastsRoute.useSearch>>) =>
    void routeNavigate({
      search: (prev) => ({ ...prev, ...patch, page: 1 }),
      replace: true,
    })
  const empty = archived
    ? { title: t(($) => $.broadcasts.noArchived) }
    : {
        title: t(($) => $.broadcasts.noRecords),
        action: (
          <Button variant="default" onClick={openCreate}>
            {t(($) => $.broadcasts.addBroadcast)}
          </Button>
        ),
      }

  return (
    <Stack flex={1}>
      <CreateBroadcastModal opened={createOpened} onClose={closeCreate} />
      <PagedTable
        onPageChange={(next) => void routeNavigate({ search: withPage(next) })}
        options={broadcastsListQuery(workspaceId, search)}
        search={search}
        loadErrorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
        collection={t(($) => $.nav.broadcasts)}
        pageHeader={{
          add: <AddButton label={t(($) => $.broadcasts.addBroadcast)} onClick={openCreate} />,
          view: (
            <ArchiveViewControl
              archived={archived}
              onChange={(next) => changeFilter({ archived: next })}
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
                column="status"
                data={zBroadcastStatus.options.map((value) => ({
                  value,
                  label: t(($) => $.broadcasts.status[value]),
                }))}
              />
            </>
          ),
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.broadcasts.searchPlaceholder)} />,
        }}
        empty={empty}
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
            cell: ({ row }) => t(($) => $.broadcasts.channels[row.original.channel]),
          },
          {
            accessorKey: 'status',
            header: t(($) => $.broadcasts.statusLabel),
            filterFn: selectFilterFn,
            cell: ({ row: { original: record } }) => (
              <Group gap="xs">
                <BroadcastStatusBadge status={record.status} />
                {record.holdReason && <BroadcastHoldBadge />}
                {record.status === 'cancelled' && (
                  <Text size="sm" c="dimmed">
                    {t(($) => $.broadcasts.cancel.unsent, { count: record.stats.cancelledCount })}
                  </Text>
                )}
              </Group>
            ),
          },
          {
            id: 'recipients',
            header: t(($) => $.broadcasts.recipientsLabel),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => record.stats.recipientsTotal,
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) => (
              <RowActionsMenu>
                <MenuItemLink
                  leftSection={<IconChartBar size={16} />}
                  to={broadcastRoutes[record.channel].report}
                  params={{ workspaceId, broadcastId: record.id }}
                >
                  {t(($) => $.actions.report)}
                </MenuItemLink>
                <MenuItemLink
                  leftSection={<IconPencil size={16} />}
                  disabled={record.status !== 'draft' || Boolean(record.archivedAt)}
                  to={broadcastRoutes[record.channel].edit}
                  params={{ workspaceId, broadcastId: record.id }}
                >
                  {t(($) => $.actions.edit)}
                </MenuItemLink>
                {record.status === 'sending' && (
                  <Menu.Item
                    leftSection={<IconX size={16} />}
                    color="red"
                    onClick={() => cancelBroadcast(record)}
                  >
                    {t(($) => $.broadcasts.cancel.action)}
                  </Menu.Item>
                )}
                {record.status !== 'scheduled' &&
                  record.status !== 'sending' &&
                  (record.archivedAt ? (
                    <Menu.Item
                      leftSection={<IconArchiveOff size={16} />}
                      onClick={() =>
                        restoreBroadcast.mutate({ path: { workspaceId, id: record.id } })
                      }
                    >
                      {t(($) => $.actions.unarchive)}
                    </Menu.Item>
                  ) : (
                    <Menu.Item
                      leftSection={<IconArchive size={16} />}
                      onClick={() =>
                        archiveBroadcast.mutate({ path: { workspaceId, id: record.id } })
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
    </Stack>
  )
}
