import { Button, Group, Menu, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconArchive, IconArchiveOff, IconChartBar, IconPencil, IconX } from '@tabler/icons-react'
import { useNavigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ArchiveViewControl } from '../../components/ArchiveViewControl.tsx'
import { FilterSelect } from '../../components/FilterInputs.tsx'
import { OpenFigure } from '../../components/openFigure/OpenFigure.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButton } from '../../components/PageHeader.tsx'
import { ButtonLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { ActiveTableFilters } from '../../components/TableFilters.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import {
  siteBroadcastsArchiveMutation,
  siteBroadcastsUnarchiveMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteBroadcastResource } from '../../generated/site/types.gen.ts'
import { zBroadcastChannel, zBroadcastStatus } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { broadcastsListQuery } from '../../utils/listQueries.ts'
import type { FieldColumn } from '../../utils/tableColumns.ts'
import { BroadcastHoldBadge } from './BroadcastHold.tsx'
import { BroadcastStatusBadge } from './BroadcastStatusBadge.tsx'
import { useCancelBroadcast } from './cancelBroadcast.tsx'
import { CreateBroadcastModal } from './CreateBroadcastModal.tsx'

export function BroadcastsListPage() {
  const { t } = useTranslation()
  const { workspaceId } = broadcastsRoute.useParams()
  const navigate = useNavigate()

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
  const { archived = false, name, channel, status } = search
  const routeNavigate = broadcastsRoute.useNavigate()
  // The filters a change keeps; a change starts again from the first page.
  const changeFilter = (patch: Partial<ReturnType<typeof broadcastsRoute.useSearch>>) =>
    void routeNavigate({
      search: (prev) => ({ ...prev, ...patch, page: undefined }),
      replace: true,
      viewTransition: false,
    })
  const textFilter = useTableSearch(
    name,
    t(($) => $.broadcasts.searchPlaceholder),
    (value) => changeFilter({ name: value }),
  )
  const activeFilters = []
  if (channel) {
    activeFilters.push({
      key: 'channel',
      label: t(($) => $.table.activeFilter, {
        label: t(($) => $.broadcasts.channelLabel),
        value: t(($) => $.broadcasts.channels[channel]),
      }),
      onRemove: () => changeFilter({ channel: undefined }),
    })
  }
  if (status) {
    activeFilters.push({
      key: 'status',
      label: t(($) => $.table.activeFilter, {
        label: t(($) => $.broadcasts.statusLabel),
        value: t(($) => $.broadcasts.status[status]),
      }),
      onRemove: () => changeFilter({ status: undefined }),
    })
  }

  let empty: { title: string; action?: ReactNode } = {
    title: t(($) => $.broadcasts.noRecords),
    action: (
      <Button variant="default" onClick={openCreate}>
        {t(($) => $.broadcasts.addBroadcast)}
      </Button>
    ),
  }
  if (name || channel || status) {
    empty = {
      title: t(($) => $.broadcasts.noMatches),
      action: (
        <Button
          variant="default"
          onClick={() => {
            textFilter.header.onClearDraft()
            void routeNavigate({
              search: {},
              replace: true,
              viewTransition: false,
            })
          }}
        >
          {t(($) => $.table.clearFilter)}
        </Button>
      ),
    }
  } else if (archived) {
    empty = { title: t(($) => $.broadcasts.noArchived) }
  }

  return (
    <Stack flex={1}>
      <CreateBroadcastModal opened={createOpened} onClose={closeCreate} />
      <PagedTable
        onPageChange={(next) =>
          void routeNavigate({ search: withPage(next), viewTransition: false })
        }
        options={broadcastsListQuery(workspaceId, search)}
        loadErrorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
        collection={t(($) => $.nav.broadcasts)}
        pageHeader={{
          add: (
            <AddButton label={t(($) => $.broadcasts.addBroadcast)} onClick={openCreate} />
          ),
          view: (
            <ArchiveViewControl
              archived={archived}
              onChange={(next) => changeFilter({ archived: next || undefined })}
            />
          ),
          toolbar: <ActiveTableFilters filters={activeFilters} />,
          ...textFilter.header,
        }}
        empty={empty}
        onRowClick={(record) =>
          void navigate({
            to: broadcastsReportRoute.to,
            params: { workspaceId, broadcastId: record.id },
          })
        }
        columns={[
          {
            accessor: 'name',
            title: t(($) => $.broadcasts.nameLabel),
          } satisfies FieldColumn<SiteBroadcastResource>,
          {
            accessor: 'channel',
            title: t(($) => $.broadcasts.channelLabel),
            filter: (
              <FilterSelect
                comboboxProps={{ withinPortal: false }}
                w={200}
                clearable
                aria-label={t(($) => $.broadcasts.channelFilter)}
                placeholder={t(($) => $.broadcasts.channelAll)}
                data={zBroadcastChannel.options.map((value) => ({
                  value,
                  label: t(($) => $.broadcasts.channels[value]),
                }))}
                value={channel ?? null}
                onChange={(next) =>
                  changeFilter({
                    channel: zBroadcastChannel
                      .optional()
                      .catch(undefined)
                      .parse(next ?? undefined),
                  })
                }
              />
            ),
            filtering: Boolean(channel),
            filterButtonLabel: t(($) => $.broadcasts.channelFilter),
            render: (record) => t(($) => $.broadcasts.channels[record.channel]),
          },
          {
            accessor: 'status',
            title: t(($) => $.broadcasts.statusLabel),
            filter: (
              <FilterSelect
                comboboxProps={{ withinPortal: false }}
                w={200}
                clearable
                aria-label={t(($) => $.broadcasts.statusFilter)}
                placeholder={t(($) => $.broadcasts.statusAll)}
                data={zBroadcastStatus.options.map((value) => ({
                  value,
                  label: t(($) => $.broadcasts.status[value]),
                }))}
                value={status ?? null}
                onChange={(next) =>
                  changeFilter({
                    status: zBroadcastStatus
                      .optional()
                      .catch(undefined)
                      .parse(next ?? undefined),
                  })
                }
              />
            ),
            filtering: Boolean(status),
            filterButtonLabel: t(($) => $.broadcasts.statusFilter),
            render: (record) => (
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
            accessor: 'recipients',
            title: t(($) => $.broadcasts.recipientsLabel),
            render: (record) => record.stats.recipientsTotal,
          },
          {
            accessor: 'opened',
            title: t(($) => $.broadcasts.openedLabel),
            render: (record) =>
              record.stats.openedCount ? <OpenFigure figure={record.stats.openedCount} /> : '–',
          },
          {
            accessor: 'actions',
            title: t(($) => $.table.actions),
            render: (record) => (
              <Group justify="flex-end">
                <RowActionsMenu>
                  <MenuItemLink
                    leftSection={<IconChartBar size={16} />}
                    to={broadcastsReportRoute.to}
                    params={{ workspaceId, broadcastId: record.id }}
                  >
                    {t(($) => $.broadcasts.report)}
                  </MenuItemLink>
                  <MenuItemLink
                    leftSection={<IconPencil size={16} />}
                    disabled={record.status !== 'draft' || Boolean(record.archivedAt)}
                    to={broadcastsEditRoute.to}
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
              </Group>
            ),
          },
        ]}
      />
    </Stack>
  )
}
