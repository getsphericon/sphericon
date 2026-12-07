import { Badge, Group, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { IconSearch } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { FilterTextInput } from '../components/FilterInputs.tsx'
import { PagedTable } from '../components/PagedTable.tsx'
import { RowLink } from '../components/RowLink.tsx'
import { useTableSearch } from '../components/useTableSearch.tsx'
import type { StaffWorkspaceResource } from '../generated/staffee/types.gen.ts'
import { zStaffWorkspaceReview } from '../generated/staffee/zod.gen.ts'
import { Route as consoleWorkspaceRoute } from '../routes/console/_authed/_enterprise/workspaces.$workspaceId.tsx'
import { Route as consoleWorkspacesRoute } from '../routes/console/_authed/_enterprise/workspaces.index.tsx'
import { withPage } from '../searchSchemas.ts'
import { columnFilters, filterValues } from '../utils/columnFilters.ts'
import { staffWorkspacesListQuery } from '../utils/listQueries.ts'
import { formatDateTime } from './format.ts'

const REVIEWS = zStaffWorkspaceReview.options

const consoleWorkspace = (record: StaffWorkspaceResource) =>
  linkOptions({ to: consoleWorkspaceRoute.to, params: { workspaceId: record.id } })

// The Workspace list: every tenant's metadata (never its Contacts, content or
// Events), searchable by id or name, a row opens the Workspace.
export function ConsoleWorkspacesPage() {
  const { t } = useTranslation()
  const listSearch = consoleWorkspacesRoute.useSearch()
  const { search, review } = listSearch
  const routeNavigate = consoleWorkspacesRoute.useNavigate()
  // A filter changes only its own key of the search and starts again from the first page.
  const changeSearch = (patch: Partial<typeof listSearch>) =>
    void routeNavigate({
      search: (prev) => ({ ...prev, ...patch, page: 1 }),
      replace: true,
    })
  const textFilter = useTableSearch(
    search,
    t(($) => $.console.workspaces.searchPlaceholder),
    (value) => changeSearch({ search: value }),
  )

  return (
    <PagedTable
      onPageChange={(next) => void routeNavigate({ search: withPage(next) })}
      options={staffWorkspacesListQuery(listSearch)}
      loadErrorTitle={t(($) => $.console.workspaces.loadError)}
      collection={t(($) => $.console.workspaces.title)}
      pageHeader={{
        draft: textFilter.header.draft,
        onClearDraft: textFilter.header.onClearDraft,
        search: (
          <FilterTextInput
            {...textFilter.field}
            aria-label={t(($) => $.console.workspaces.searchLabel)}
            placeholder={t(($) => $.console.workspaces.searchPlaceholder)}
            leftSection={<IconSearch size={16} />}
            w={{ base: '100%', sm: 320 }}
          />
        ),
        toolbar: (
          <DataGrid.SelectFilter
            column="review"
            label={t(($) => $.console.workspaces.review.label)}
            multiple={false}
            data={REVIEWS.map((r) => ({
              value: r,
              label: t(($) => $.console.workspaces.review[r]),
            }))}
          />
        ),
      }}
      filters={{
        value: columnFilters({ review }),
        onChange: (next) =>
          changeSearch({
            review: zStaffWorkspaceReview
              .optional()
              .catch(undefined)
              .parse(filterValues(next).review),
          }),
      }}
      empty={{ title: t(($) => $.console.workspaces.empty) }}
      rowClick={{ link: consoleWorkspace }}
      columns={[
        {
          accessorKey: 'id',
          header: t(($) => $.console.workspaces.id),
          cell: ({ row: { original: record } }) => (
            <RowLink link={consoleWorkspace(record)}>{record.id}</RowLink>
          ),
        },
        { accessorKey: 'name', header: t(($) => $.console.workspaces.name) },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.console.workspaces.createdAt),
          cell: ({ row: { original: record } }) => (
            <Text size="sm">{formatDateTime(record.createdAt)}</Text>
          ),
        },
        {
          // The Workspace's state, which the server's Review filter narrows the list by: the grid
          // filters only a column with a value, so the column reads the suspension.
          id: 'review',
          accessorKey: 'suspension',
          header: t(($) => $.console.workspaces.status),
          filterFn: selectFilterFn,
          cell: ({ row: { original: record } }) => <WorkspaceState record={record} />,
        },
      ]}
    />
  )
}

// A Workspace's state: suspended or active, and whether it is warned or exempt.
function WorkspaceState({ record }: { record: StaffWorkspaceResource }) {
  const { t } = useTranslation()
  return (
    <Group gap="xs">
      {record.suspension ? (
        <Badge color="red" variant="light">
          {t(($) => $.console.workspaces.suspended)}
        </Badge>
      ) : (
        <Badge color="green" variant="light">
          {t(($) => $.console.workspaces.active)}
        </Badge>
      )}
      {record.warned ? (
        <Badge color="yellow" variant="light">
          {t(($) => $.console.workspaces.warned)}
        </Badge>
      ) : null}
      {record.exempt ? (
        <Badge color="grape" variant="light">
          {t(($) => $.console.workspaces.exempt)}
        </Badge>
      ) : null}
    </Group>
  )
}
