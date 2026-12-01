import { EmptyState, Badge, Group, Stack, Text } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { IconSearch } from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../components/ApiErrorAlert.tsx'
import { CenteredEmptyState } from '../components/CenteredEmptyState.tsx'
import { DataTable } from '../components/DataTable.tsx'
import { FilterTextInput, FilterSelect } from '../components/FilterInputs.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { TableRefresh } from '../components/TableRefresh.tsx'
import { staffWorkspacesListOptions } from '../generated/staffee/@tanstack/react-query.gen.ts'
import type { StaffWorkspaceReview } from '../generated/staffee/types.gen.ts'
import { zStaffWorkspaceReview } from '../generated/staffee/zod.gen.ts'
import { Route as consoleWorkspaceRoute } from '../routes/console/_authed/_enterprise/workspaces.$workspaceId.tsx'
import type { FieldColumn } from '../utils/tableColumns.ts'
import { formatDateTime } from './format.ts'

const PAGE_SIZE = 25
const REVIEWS = zStaffWorkspaceReview.options

// The Workspace list: every tenant's metadata (never its Contacts, content or
// Events), searchable by id or name, a row opens the Workspace.
export function ConsoleWorkspacesPage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const [search, setSearch] = useState('')
  const [debounced] = useDebouncedValue(search.trim(), 250)
  const [page, setPage] = useState(1)
  const [review, setReview] = useState<StaffWorkspaceReview | null>(null)

  const listOptions = staffWorkspacesListOptions({
    // An empty search is no filter: the request schema takes an absent key, not undefined.
    query: {
      page,
      pageSize: PAGE_SIZE,
      ...(debounced ? { search: debounced } : {}),
      ...(review ? { review } : {}),
    },
  })
  const workspacesQuery = useQuery({
    ...listOptions,
    placeholderData: keepPreviousData,
  })

  return (
    <Stack flex={1}>
      <PageHeader title={t(($) => $.console.workspaces.title)} />
      <Group>
        <FilterTextInput
          aria-label={t(($) => $.console.workspaces.searchLabel)}
          placeholder={t(($) => $.console.workspaces.searchPlaceholder)}
          leftSection={<IconSearch size={16} />}
          value={search}
          onChange={(event) => {
            setSearch(event.currentTarget.value)
            setPage(1)
          }}
          w={{ base: '100%', sm: 320 }}
        />
        <FilterSelect
          aria-label={t(($) => $.console.workspaces.review.label)}
          placeholder={t(($) => $.console.workspaces.review.all)}
          clearable
          data={REVIEWS.map((r) => ({
            value: r,
            label: t(($) => $.console.workspaces.review[r]),
          }))}
          value={review}
          onChange={(value) => {
            setReview(REVIEWS.find((r) => r === value) ?? null)
            setPage(1)
          }}
          w={{ base: '100%', sm: 220 }}
        />
        <TableRefresh queryKey={listOptions.queryKey} />
      </Group>
      {workspacesQuery.isError ? (
        <ApiErrorAlert
          error={workspacesQuery.error}
          title={t(($) => $.console.workspaces.loadError)}
        />
      ) : null}
      {/* No Workspace matches (the total, not the page) shows its empty state in place of the
          table, centered in the page. */}
      {workspacesQuery.data?.totalItems === 0 ? (
        <CenteredEmptyState title={t(($) => $.console.workspaces.empty)} />
      ) : (
        <DataTable
          minHeight={workspacesQuery.data?.items.length ? 0 : 200}
          withTableBorder
          highlightOnHover
          fetching={workspacesQuery.isFetching}
          records={workspacesQuery.data?.items ?? []}
          idAccessor="id"
          columns={[
            { accessor: 'id', title: t(($) => $.console.workspaces.id) } satisfies FieldColumn<
              NonNullable<typeof workspacesQuery.data>['items'][number]
            >,
            { accessor: 'name', title: t(($) => $.console.workspaces.name) } satisfies FieldColumn<
              NonNullable<typeof workspacesQuery.data>['items'][number]
            >,
            {
              accessor: 'createdAt',
              title: t(($) => $.console.workspaces.createdAt),
              visibleMediaQuery: (theme) => `(min-width: ${theme.breakpoints.sm})`,
              render: (record) => <Text size="sm">{formatDateTime(record.createdAt)}</Text>,
            },
            {
              accessor: 'suspension',
              title: t(($) => $.console.workspaces.status),
              render: (record) => (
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
              ),
            },
          ]}
          onRowClick={({ record }) =>
            void navigate({ to: consoleWorkspaceRoute.to, params: { workspaceId: record.id } })
          }
          emptyState={<EmptyState title={t(($) => $.console.workspaces.empty)} />}
          totalRecords={workspacesQuery.data?.totalItems ?? 0}
          recordsPerPage={PAGE_SIZE}
          page={page}
          onPageChange={setPage}
        />
      )}
    </Stack>
  )
}
