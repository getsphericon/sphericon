import { Button, Group, Menu, Stack, Text } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ArchiveViewControl } from '../../components/ArchiveViewControl.tsx'
import { FilterSelect } from '../../components/FilterInputs.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { ButtonLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { ActiveTableFilters } from '../../components/TableFilters.tsx'
import {
  siteBroadcastsArchiveMutation,
  siteBroadcastsListOptions,
  siteBroadcastsUnarchiveMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteBroadcastResource } from '../../generated/site/types.gen.ts'
import { zBroadcastChannel, zBroadcastStatus } from '../../generated/site/zod.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { Route as broadcastsCreateRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { messageRevenueCells } from '../../utils/messageRevenue.tsx'
import type { FieldColumn } from '../../utils/tableColumns.ts'
import { BroadcastHoldBadge } from './BroadcastHold.tsx'
import { BroadcastStatusBadge } from './BroadcastStatusBadge.tsx'
import { useCancelBroadcast } from './cancelBroadcast.tsx'

export function BroadcastsListPage() {
  const { t } = useTranslation()
  const { locale } = useFormat()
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
  const { archived = false, channel, status, page } = broadcastsRoute.useSearch()
  const routeNavigate = broadcastsRoute.useNavigate()
  // The filters a change keeps; a change starts again from the first page.
  const changeFilter = (patch: Partial<ReturnType<typeof broadcastsRoute.useSearch>>) =>
    void routeNavigate({
      search: (prev) => ({ ...prev, ...patch, page: undefined }),
      replace: true,
      viewTransition: false,
    })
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
      <ButtonLink variant="default" to={broadcastsCreateRoute.to} params={{ workspaceId }}>
        {t(($) => $.broadcasts.addBroadcast)}
      </ButtonLink>
    ),
  }
  if (channel || status) {
    empty = {
      title: t(($) => $.broadcasts.noMatches),
      action: (
        <Button
          variant="default"
          onClick={() =>
            void routeNavigate({
              search: {},
              replace: true,
              viewTransition: false,
            })
          }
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
      <PagedTable
        page={page}
        onPageChange={(next) =>
          void routeNavigate({ search: withPage(next), viewTransition: false })
        }
        options={(query) =>
          siteBroadcastsListOptions({
            path: { workspaceId },
            query: {
              ...query,
              archived,
              ...(channel && { channel }),
              ...(status && { status: [status] }),
            },
          })
        }
        loadErrorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
        collection={t(($) => $.nav.broadcasts)}
        pageHeader={{
          actions: (
            <ButtonLink to={broadcastsCreateRoute.to} params={{ workspaceId }}>
              {t(($) => $.broadcasts.addBroadcast)}
            </ButtonLink>
          ),
          view: (
            <ArchiveViewControl
              archived={archived}
              onChange={(next) => changeFilter({ archived: next || undefined })}
            />
          ),
          toolbar: <ActiveTableFilters filters={activeFilters} />,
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
            textAlign: 'right',
            render: (record) => record.stats.recipientsTotal,
          },
          {
            accessor: 'opened',
            title: t(($) => $.broadcasts.openedLabel),
            textAlign: 'right',
            render: (record) => record.stats.openedCount ?? '–',
          },
          {
            accessor: 'orders',
            title: t(($) => $.messageRevenue.orders),
            textAlign: 'right',
            render: (record) => messageRevenueCells(record.stats, locale).orders,
          },
          {
            accessor: 'revenue',
            title: t(($) => $.messageRevenue.revenue),
            textAlign: 'right',
            render: (record) => messageRevenueCells(record.stats, locale).revenue,
          },
          {
            accessor: 'revenuePerRecipient',
            title: t(($) => $.messageRevenue.perRecipient),
            textAlign: 'right',
            render: (record) => messageRevenueCells(record.stats, locale).perRecipient,
          },
          {
            accessor: 'actions',
            title: t(($) => $.table.actions),
            render: (record) => (
              <Group justify="flex-end">
                <RowActionsMenu>
                  <MenuItemLink
                    to={broadcastsReportRoute.to}
                    params={{ workspaceId, broadcastId: record.id }}
                  >
                    {t(($) => $.broadcasts.report)}
                  </MenuItemLink>
                  <MenuItemLink
                    disabled={record.status !== 'draft' || Boolean(record.archivedAt)}
                    to={broadcastsEditRoute.to}
                    params={{ workspaceId, broadcastId: record.id }}
                  >
                    {t(($) => $.actions.edit)}
                  </MenuItemLink>
                  {record.status === 'sending' && (
                    <Menu.Item color="red" onClick={() => cancelBroadcast(record)}>
                      {t(($) => $.broadcasts.cancel.action)}
                    </Menu.Item>
                  )}
                  {record.status !== 'scheduled' &&
                    record.status !== 'sending' &&
                    (record.archivedAt ? (
                      <Menu.Item
                        onClick={() =>
                          restoreBroadcast.mutate({ path: { workspaceId, id: record.id } })
                        }
                      >
                        {t(($) => $.actions.unarchive)}
                      </Menu.Item>
                    ) : (
                      <Menu.Item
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
