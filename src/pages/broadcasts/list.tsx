import { Badge, Button, Group, Menu, Stack, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { useDisclosure } from '@mantine/hooks'
import { IconArchive, IconArchiveOff, IconChartBar, IconPencil, IconX } from '@tabler/icons-react'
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
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButton } from '../../components/PageHeader.tsx'
import { AnchorLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import {
  siteBroadcastsArchiveMutation,
  siteBroadcastsUnarchiveMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteBroadcastSummary } from '../../generated/site/types.gen.ts'
import { zBroadcastChannel, zBroadcastSendState } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { broadcastsListQuery } from '../../utils/listQueries.ts'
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
  const routeNavigate = broadcastsRoute.useNavigate()
  const empty = {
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
            // The Segment's own name, read live (ADR 0316); a dash for a draft whose audience is not
            // chosen yet.
            id: 'audience',
            header: t(($) => $.broadcasts.audience.label),
            cell: ({ row: { original: record } }) => {
              const segment = record.segment
              if (!segment) {
                return <Text c="dimmed">{t(($) => $.broadcasts.audience.none)}</Text>
              }
              return (
                <Group gap="xs">
                  <AnchorLink
                    to={segmentsDetailRoute.to}
                    params={{ workspaceId, segmentId: segment.id }}
                    onClick={(event) => event.stopPropagation()}
                  >
                    {segment.name}
                  </AnchorLink>
                  {segment.archivedAt && (
                    <Badge color="gray" variant="light" size="sm">
                      {t(($) => $.archive.archived)}
                    </Badge>
                  )}
                </Group>
              )
            },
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
                <BroadcastSendStateBadge sendState={record.sendState} />
                {record.holdReason && <BroadcastHoldBadge />}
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
                  leftSection={<IconChartBar size={16} />}
                  to={broadcastRoutes[record.channel].report}
                  params={{ workspaceId, broadcastId: record.id }}
                >
                  {t(($) => $.actions.report)}
                </MenuItemLink>
                <MenuItemLink
                  leftSection={<IconPencil size={16} />}
                  disabled={record.sendState !== 'draft' || Boolean(record.archivedAt)}
                  to={broadcastRoutes[record.channel].edit}
                  params={{ workspaceId, broadcastId: record.id }}
                >
                  {t(($) => $.actions.edit)}
                </MenuItemLink>
                {record.sendState === 'sending' && (
                  <Menu.Item
                    leftSection={<IconX size={16} />}
                    onClick={() => cancelBroadcast(record)}
                  >
                    {t(($) => $.broadcasts.cancel.action)}
                  </Menu.Item>
                )}
                {record.sendState !== 'scheduled' &&
                  record.sendState !== 'sending' &&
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
