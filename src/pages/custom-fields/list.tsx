import { Badge, Button, EmptyState, Menu, Stack } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { IconPencil } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { functionalUpdate } from '@tanstack/react-table'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { Icon } from '../../components/Icon.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowButton } from '../../components/RowLink.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import type { SiteCustomFieldResource } from '../../generated/site-orval/models.ts'
import { getSiteCustomFieldsListSuspenseQueryOptions } from '../../generated/site-orval/site-custom-fields/site-custom-fields.ts'
import { Route as customFieldsRoute } from '../../routes/workspaces/$workspaceId/custom-fields/index.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { CustomFieldEditModal } from './CustomFieldEditModal.tsx'

// The catalogue is small and the server returns it whole (the segment builder needs all of it),
// so this is a plain table, not a paged one. Every member reads it; renaming a field and changing
// its type are offered only with custom_fields:manage, as the API refuses everyone else.
export function CustomFieldsListPage() {
  const { t } = useTranslation()
  const { workspaceId } = customFieldsRoute.useParams()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const { search } = customFieldsRoute.useSearch()
  const navigate = customFieldsRoute.useNavigate()
  const text = useTableSearch(
    search,
    (value) => void navigate({ search: { search: value }, replace: true }),
  )
  const canManage = can(workspace, 'custom_fields:manage')

  return (
    <Stack flex={1}>
      <PageHeader title={t(($) => $.nav.customFields)} description="customFields" />

      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.alerts.customFieldLoadErrorTitle)}
      >
        <CustomFieldsTable
          workspaceId={workspaceId}
          canManage={canManage}
          text={text}
          onClearSearch={() => void navigate({ search: {}, replace: true })}
        />
      </QueryBoundary>
    </Stack>
  )
}

function CustomFieldsTable({
  workspaceId,
  canManage,
  text,
  onClearSearch,
}: {
  workspaceId: string
  canManage: boolean
  text: { value: string; change: (text: string) => void }
  onClearSearch: () => void
}) {
  const { t } = useTranslation()
  const records = useSuspenseQuery(getSiteCustomFieldsListSuspenseQueryOptions(workspaceId)).data
    .items
  const [editing, setEditing] = useState<SiteCustomFieldResource | null>(null)

  return (
    <>
      <DataTable
        withTableBorder
        data={records}
        // The catalogue comes whole, so the grid searches its names and keys itself; the route
        // keeps the text.
        options={{
          globalFilter: text.value,
          onGlobalFilterChange: (update) => text.change(functionalUpdate(update, text.value)),
        }}
        emptyState={
          records.length === 0 ? (
            <EmptyState
              title={t(($) => $.customFields.noRecords)}
              description={t(($) => $.customFields.emptyState)}
            />
          ) : (
            <EmptyState title={t(($) => $.table.noSearchResults)}>
              <EmptyState.Actions>
                <Button variant="default" onClick={onClearSearch}>
                  {t(($) => $.table.clearFilter)}
                </Button>
              </EmptyState.Actions>
            </EmptyState>
          )
        }
        // A Custom field is edited in its modal; a member who cannot manage it has nothing to open.
        rowClick={canManage ? { open: (record) => setEditing(record) } : 'none'}
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.customFields.nameLabel),
            cell: ({ row: { original: record } }) =>
              canManage ? (
                <RowButton onClick={() => setEditing(record)}>{record.name}</RowButton>
              ) : (
                record.name
              ),
          },
          { accessorKey: 'key', header: t(($) => $.customFields.keyLabel) },
          {
            accessorKey: 'type',
            header: t(($) => $.customFields.typeLabel),
            enableGlobalFilter: false,
            cell: ({ row: { original: record } }) => (
              <Badge variant="light">{t(($) => $.customFields.types[record.type])}</Badge>
            ),
          },
          {
            id: 'actions',
            header: '',
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) =>
              canManage ? (
                <RowActionsMenu>
                  <Menu.Item
                    leftSection={<Icon icon={IconPencil} />}
                    onClick={() => setEditing(record)}
                  >
                    {t(($) => $.actions.edit)}
                  </Menu.Item>
                </RowActionsMenu>
              ) : null,
          },
        ]}
      >
        <DataGrid.Toolbar>
          <DataGrid.GlobalFilter placeholder={t(($) => $.table.searchField)} />
          <div data-toolbar-spacer />
          <TableRefresh
            queryKey={getSiteCustomFieldsListSuspenseQueryOptions(workspaceId).queryKey}
            size="grid-toolbar"
          />
        </DataGrid.Toolbar>
      </DataTable>
      <CustomFieldEditModal id={editing?.id ?? null} onClose={() => setEditing(null)} />
    </>
  )
}
