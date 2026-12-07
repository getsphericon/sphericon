import { Badge, EmptyState, Group, Menu, Stack } from '@mantine/core'
import { IconPencil } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CenteredEmptyState } from '../../components/CenteredEmptyState.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowButton } from '../../components/RowLink.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { RouteFilterReset } from '../../components/TableFilters.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import { siteCustomFieldsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteCustomFieldResource } from '../../generated/site/types.gen.ts'
import { Route as customFieldsRoute } from '../../routes/workspaces/$workspaceId/custom-fields/index.tsx'
import { can } from '../../utils/permissions.ts'
import type { FieldColumn } from '../../utils/tableColumns.ts'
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
  const textFilter = useTableSearch(
    search,
    t(($) => $.table.searchField),
    (value) => void navigate({ search: { search: value }, replace: true }),
  )
  const canManage = can(workspace, 'custom_fields:manage')

  return (
    <Stack flex={1}>
      <PageHeader title={t(($) => $.nav.customFields)} />

      <Group gap="xs">
        {textFilter.header.search}
        <Group ml="auto" gap="xs">
          <RouteFilterReset
            draft={textFilter.header.draft}
            onClearDraft={textFilter.header.onClearDraft}
          />
          <TableRefresh
            queryKey={siteCustomFieldsListOptions({ path: { workspaceId } }).queryKey}
          />
        </Group>
      </Group>
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.alerts.customFieldLoadErrorTitle)}
      >
        <CustomFieldsTable
          workspaceId={workspaceId}
          canManage={canManage}
          search={search}
          clearSearch={textFilter.empty.action}
        />
      </QueryBoundary>
    </Stack>
  )
}

function CustomFieldsTable({
  workspaceId,
  canManage,
  search,
  clearSearch,
}: {
  workspaceId: string
  canManage: boolean
  search: string | undefined
  clearSearch: ReactNode
}) {
  const { t } = useTranslation()
  const records = useSuspenseQuery(siteCustomFieldsListOptions({ path: { workspaceId } })).data
    .items
  const [editing, setEditing] = useState<SiteCustomFieldResource | null>(null)

  // No field at all shows its empty state in place of the table, centered in the page.
  if (records.length === 0) {
    return (
      <CenteredEmptyState
        title={t(($) => $.customFields.noRecords)}
        description={t(($) => $.customFields.emptyState)}
      />
    )
  }

  const term = search?.toLowerCase() ?? ''
  const matches = records.filter(
    (field) => field.name.toLowerCase().includes(term) || field.key.toLowerCase().includes(term),
  )
  if (matches.length === 0) {
    return (
      <CenteredEmptyState title={t(($) => $.table.noSearchResults)}>
        <EmptyState.Actions>{clearSearch}</EmptyState.Actions>
      </CenteredEmptyState>
    )
  }
  return (
    <>
      <DataTable
        withTableBorder
        records={matches}
        // A Custom field is edited in its modal; a member who cannot manage it has nothing to open.
        rowClick={canManage ? { open: ({ record }) => setEditing(record) } : 'none'}
        columns={[
          {
            accessor: 'name',
            title: t(($) => $.customFields.nameLabel),
            render: (record) =>
              canManage ? (
                <RowButton onClick={() => setEditing(record)}>{record.name}</RowButton>
              ) : (
                record.name
              ),
          },
          { accessor: 'key', title: t(($) => $.customFields.keyLabel) } satisfies FieldColumn<
            (typeof records)[number]
          >,
          {
            accessor: 'type',
            title: t(($) => $.customFields.typeLabel),
            render: (record) => (
              <Badge variant="light">{t(($) => $.customFields.types[record.type])}</Badge>
            ),
          },
          {
            accessor: 'actions',
            title: '',
            textAlign: 'right',
            render: (record) =>
              canManage ? (
                <Group justify="flex-end">
                  <RowActionsMenu>
                    <Menu.Item
                      leftSection={<IconPencil size={16} />}
                      onClick={() => setEditing(record)}
                    >
                      {t(($) => $.actions.edit)}
                    </Menu.Item>
                  </RowActionsMenu>
                </Group>
              ) : null,
          },
        ]}
      />
      <CustomFieldEditModal id={editing?.id ?? null} onClose={() => setEditing(null)} />
    </>
  )
}
