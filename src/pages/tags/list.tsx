import { Menu, Stack } from '@mantine/core'
import { IconEye, IconTrash } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../components/PagedTable.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import { siteTagsDeleteMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteTagResource } from '../../generated/site/types.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { Route as tagsRoute } from '../../routes/workspaces/$workspaceId/tags/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { tagsListQuery } from '../../utils/listQueries.ts'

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
        search: (prev) => ({ ...prev, search: value, page: 1 }),
        replace: true,
      }),
  )
  const { workspaceId } = tagsRoute.useParams()
  const taggedContacts = (record: SiteTagResource) =>
    linkOptions({ to: contactsRoute.to, params: { workspaceId }, search: { tag: record.name } })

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
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={tagsListQuery(workspaceId, listSearch)}
        loadErrorTitle={t(($) => $.alerts.tagLoadErrorTitle)}
        collection={t(($) => $.nav.tags)}
        pageHeader={{ ...textFilter.header }}
        empty={
          search
            ? textFilter.empty
            : {
                title: t(($) => $.tags.noRecords),
                description: t(($) => $.tags.emptyState),
              }
        }
        // A Tag opens the list of the contacts that carry it.
        rowClick={{ link: taggedContacts }}
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.tags.nameLabel),
            cell: ({ row: { original: record } }) => (
              <RowLink link={taggedContacts(record)}>{record.name}</RowLink>
            ),
          },
          {
            accessorKey: 'createdAt',
            header: t(($) => $.tags.createdAtLabel),
            cell: ({ row: { original: record } }) => formatDateTime(record.createdAt),
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) => (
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
            ),
          },
        ]}
      />
    </Stack>
  )
}
