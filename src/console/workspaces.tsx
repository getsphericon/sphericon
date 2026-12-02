import { Badge, Group, Text } from '@mantine/core'
import { IconSearch } from '@tabler/icons-react'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { FilterSelect, FilterTextInput } from '../components/FilterInputs.tsx'
import { PagedTable } from '../components/PagedTable.tsx'
import { useTableSearch } from '../components/useTableSearch.tsx'
import { staffWorkspacesListOptions } from '../generated/staffee/@tanstack/react-query.gen.ts'
import type { StaffWorkspaceResource } from '../generated/staffee/types.gen.ts'
import { zStaffWorkspaceReview } from '../generated/staffee/zod.gen.ts'
import { Route as consoleWorkspaceRoute } from '../routes/console/_authed/_enterprise/workspaces.$workspaceId.tsx'
import { Route as consoleWorkspacesRoute } from '../routes/console/_authed/_enterprise/workspaces.index.tsx'
import { withPage } from '../searchSchemas.ts'
import type { FieldColumn } from '../utils/tableColumns.ts'
import { formatDateTime } from './format.ts'

const REVIEWS = zStaffWorkspaceReview.options

// The Workspace list: every tenant's metadata (never its Contacts, content or
// Events), searchable by id or name, a row opens the Workspace.
export function ConsoleWorkspacesPage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const listSearch = consoleWorkspacesRoute.useSearch()
  const { search, review } = listSearch
  const routeNavigate = consoleWorkspacesRoute.useNavigate()
  // A filter changes only its own key of the search and starts again from the first page.
  const changeSearch = (patch: Partial<typeof listSearch>) =>
    void routeNavigate({
      search: (prev) => ({ ...prev, ...patch, page: undefined }),
      replace: true,
      viewTransition: false,
    })
  const textFilter = useTableSearch(
    search,
    t(($) => $.console.workspaces.searchPlaceholder),
    (value) => changeSearch({ search: value }),
  )

  return (
    <PagedTable
      search={listSearch}
      onPageChange={(next) => void routeNavigate({ search: withPage(next), viewTransition: false })}
      pageSize={25}
      options={(shown, query) =>
        staffWorkspacesListOptions({
          query: {
            ...query,
            ...(shown.search && { search: shown.search }),
            ...(shown.review && { review: shown.review }),
          },
        })
      }
      loadErrorTitle={t(($) => $.console.workspaces.loadError)}
      collection={t(($) => $.console.workspaces.title)}
      pageHeader={{
        draft: textFilter.header.draft,
        onClearDraft: textFilter.header.onClearDraft,
        search: (
          <Group gap="xs">
            <FilterTextInput
              {...textFilter.field}
              aria-label={t(($) => $.console.workspaces.searchLabel)}
              placeholder={t(($) => $.console.workspaces.searchPlaceholder)}
              leftSection={<IconSearch size={16} />}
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
              value={review ?? null}
              onChange={(value) => changeSearch({ review: REVIEWS.find((r) => r === value) })}
              w={{ base: '100%', sm: 220 }}
            />
          </Group>
        ),
      }}
      empty={() => ({ title: t(($) => $.console.workspaces.empty) })}
      onRowClick={(record) =>
        void navigate({ to: consoleWorkspaceRoute.to, params: { workspaceId: record.id } })
      }
      columns={[
        {
          accessor: 'id',
          title: t(($) => $.console.workspaces.id),
        } satisfies FieldColumn<StaffWorkspaceResource>,
        {
          accessor: 'name',
          title: t(($) => $.console.workspaces.name),
        } satisfies FieldColumn<StaffWorkspaceResource>,
        {
          accessor: 'createdAt',
          title: t(($) => $.console.workspaces.createdAt),
          visibleMediaQuery: (theme) => `(min-width: ${theme.breakpoints.sm})`,
          render: (record) => <Text size="sm">{formatDateTime(record.createdAt)}</Text>,
        },
        {
          accessor: 'suspension',
          title: t(($) => $.console.workspaces.status),
          render: (record) => <WorkspaceState record={record} />,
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
