import { Badge, Group, Stack, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { IconEye } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Icon } from '#core/components/Icon.tsx'
import { PagedTable } from '#core/components/PagedTable.tsx'
import { RelativeTime } from '#core/components/RelativeTime.tsx'
import { MenuItemLink } from '#core/components/RouterLink.tsx'
import { RowLink } from '#core/components/RowLink.tsx'
import { formatDateTime } from '#core/console/format.ts'
import { withPage } from '#core/searchSchemas.ts'

import { StaffWorkspaceReview as zStaffWorkspaceReview } from './generated/staffee-orval/forms.ts'
import type { StaffWorkspaceResource } from './generated/staffee-orval/models.ts'
import { getStaffWorkspacesListQueryOptions } from './generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
import { staffWorkspacesListParams } from './listParams.ts'
import { Route as consoleWorkspaceRoute } from './routes/console/_authed/_enterprise/workspaces.$workspaceId.tsx'
import { Route as consoleWorkspacesRoute } from './routes/console/_authed/_enterprise/workspaces.index.tsx'
import { WorkspaceActionsMenu } from './SuspensionActions.tsx'
import { WorkspaceState } from './WorkspaceState.tsx'

const REVIEWS = zStaffWorkspaceReview.options

const consoleWorkspace = (record: StaffWorkspaceResource) =>
  linkOptions({ to: consoleWorkspaceRoute.to, params: { workspaceId: record.id } })

// The Workspace list: every tenant's metadata (never its Contacts, content or
// Events), searchable by id or name, a row opens the Workspace.
export function ConsoleWorkspacesPage() {
  const { t } = useTranslation('edition')
  const listSearch = consoleWorkspacesRoute.useSearch()
  const routeNavigate = consoleWorkspacesRoute.useNavigate()

  return (
    <PagedTable
      onPageChange={(next) => void routeNavigate({ search: withPage(next) })}
      options={getStaffWorkspacesListQueryOptions(staffWorkspacesListParams(listSearch))}
      search={listSearch}
      loadErrorTitle={t(($) => $.workspaces.loadError)}
      collection={t(($) => $.workspaces.title)}
      pageHeader={{
        search: <DataGrid.GlobalFilter placeholder={t(($) => $.workspaces.searchPlaceholder)} />,
        toolbar: (
          <DataGrid.SelectFilter
            column="review"
            label={t(($) => $.workspaces.review.label)}
            data={REVIEWS.map((r) => ({
              value: r,
              label: t(($) => $.workspaces.review[r]),
            }))}
          />
        ),
      }}
      empty={{ title: t(($) => $.workspaces.empty) }}
      rowClick={{ link: consoleWorkspace }}
      columns={[
        {
          accessorKey: 'id',
          header: t(($) => $.workspaces.id),
          cell: ({ row: { original: record } }) => (
            <RowLink link={consoleWorkspace(record)}>{record.id}</RowLink>
          ),
        },
        { accessorKey: 'name', header: t(($) => $.workspaces.name) },
        {
          // The Workspace's state, which the server's Review filter narrows the list by: the grid
          // filters only a column with a value, so the column reads the suspension.
          id: 'review',
          accessorKey: 'suspension',
          header: t(($) => $.workspaces.status),
          filterFn: selectFilterFn,
          cell: ({ row: { original: record } }) => <WorkspaceState record={record} />,
        },
        {
          // Why the Workspace is worth a look and when it last happened (ADR 0273): the list shows
          // them for 7 days after the last. The review filter above narrows it to each.
          id: 'reasons',
          accessorKey: 'reasons',
          header: t(($) => $.workspaces.reasons.label),
          enableColumnFilter: false,
          cell: ({ row: { original: record } }) => (
            <Stack gap={4}>
              {record.reasons.map((reason) => (
                <Group key={reason.kind} gap="xs" wrap="nowrap">
                  <Badge color="orange" variant="light">
                    {t(($) => $.workspaces.reasons[reason.kind])}
                  </Badge>
                  <Text size="sm" c="dimmed">
                    <RelativeTime value={reason.at} />
                  </Text>
                </Group>
              ))}
            </Stack>
          ),
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.workspaces.createdAt),
          cell: ({ row: { original: record } }) => (
            <Text size="sm">{formatDateTime(record.createdAt)}</Text>
          ),
        },
        {
          id: 'actions',
          header: t(($) => $.table.actions, { ns: 'translation' }),
          meta: { type: 'actions' },
          cell: ({ row: { original: record } }) => (
            <WorkspaceActionsMenu record={record}>
              <MenuItemLink {...consoleWorkspace(record)} leftSection={<Icon icon={IconEye} />}>
                {t(($) => $.actions.view, { ns: 'translation' })}
              </MenuItemLink>
            </WorkspaceActionsMenu>
          ),
        },
      ]}
    />
  )
}
