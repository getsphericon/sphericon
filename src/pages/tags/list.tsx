import { Group, Menu, Stack } from '@mantine/core'
import { IconEye, IconTrash } from '@tabler/icons-react'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../components/PagedTable.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import {
  siteTagsDeleteMutation,
  siteTagsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteTagResource } from '../../generated/site/types.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { Route as tagsRoute } from '../../routes/workspaces/$workspaceId/tags/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import type { FieldColumn } from '../../utils/tableColumns.ts'

export function TagsListPage() {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const listSearch = tagsRoute.useSearch()
  const { search } = listSearch
  const pageNavigate = tagsRoute.useNavigate()
  const textFilter = useTableSearch(
    search,
    t(($) => $.table.searchName),
    (value) =>
      void pageNavigate({
        search: (prev) => ({ ...prev, search: value, page: undefined }),
        replace: true,
        viewTransition: false,
      }),
  )
  const { workspaceId } = tagsRoute.useParams()
  const navigate = useNavigate()

  const deleteTag = useDeleteResource({
    mutation: siteTagsDeleteMutation(),
    workspaceId,
    successMessage: t(($) => $.notifications.tagDeleted),
    errorTitle: t(($) => $.alerts.tagDeleteErrorTitle),
    consequence: t(($) => $.confirmations.deleteTag),
  })

  return (
    <Stack flex={1}>
      <PagedTable
        search={listSearch}
        onPageChange={(next) =>
          void pageNavigate({ search: withPage(next), viewTransition: false })
        }
        options={(shown, query) =>
          siteTagsListOptions({
            path: { workspaceId },
            query: { ...query, ...(shown.search && { search: shown.search }) },
          })
        }
        loadErrorTitle={t(($) => $.alerts.tagLoadErrorTitle)}
        collection={t(($) => $.nav.tags)}
        pageHeader={{ ...textFilter.header }}
        empty={(shown) =>
          shown.search
            ? textFilter.empty
            : {
                title: t(($) => $.tags.noRecords),
                description: t(($) => $.tags.emptyState),
              }
        }
        // A Tag opens the list of the contacts that carry it.
        onRowClick={(record) =>
          void navigate({
            to: contactsRoute.to,
            params: { workspaceId },
            search: { tag: record.name },
          })
        }
        columns={[
          {
            accessor: 'name',
            title: t(($) => $.tags.nameLabel),
          } satisfies FieldColumn<SiteTagResource>,
          {
            accessor: 'createdAt',
            title: t(($) => $.tags.createdAtLabel),
            render: (record) => formatDateTime(record.createdAt),
          },
          {
            accessor: 'actions',
            title: t(($) => $.table.actions),
            render: (record) => (
              <Group justify="flex-end">
                <RowActionsMenu>
                  <MenuItemLink
                    leftSection={<IconEye size={16} />}
                    to={contactsRoute.to}
                    params={{ workspaceId }}
                    search={{ tag: record.name }}
                  >
                    {t(($) => $.tags.viewContacts)}
                  </MenuItemLink>
                  <Menu.Item
                    leftSection={<IconTrash size={16} />}
                    color="red"
                    onClick={() => deleteTag(record.id)}
                  >
                    {t(($) => $.actions.delete)}
                  </Menu.Item>
                </RowActionsMenu>
              </Group>
            ),
          },
        ]}
      />
    </Stack>
  )
}
