import { Menu, Stack } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { IconEye, IconTrash } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import type { SiteTagResource } from '../../generated/site-orval/models.ts'
import {
  useSiteTagsDelete,
  getSiteTagsListQueryOptions,
} from '../../generated/site-orval/site-tags/site-tags.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as tagsRoute } from '../../routes/workspaces/$workspaceId/tags/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { tagsListParams } from '../../utils/listParams.ts'

export function TagsListPage() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const listSearch = tagsRoute.useSearch()
  const pageNavigate = tagsRoute.useNavigate()
  const { workspaceId } = tagsRoute.useParams()
  const taggedContacts = (record: SiteTagResource) =>
    linkOptions({
      to: contactsRoute.to,
      params: { workspaceId },
      search: { tags: Array.of(record.name) },
    })

  const deleteTagMutation = useSiteTagsDelete({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.tagDeleted)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.tagDeleteErrorTitle),
        ),
    },
  })
  const deleteTag = useDeleteResource({
    consequence: t(($) => $.confirmations.deleteTag),
    remove: (id) => deleteTagMutation.mutate({ workspaceId, tagId: id }),
  })

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={getSiteTagsListQueryOptions(workspaceId, tagsListParams(listSearch))}
        search={listSearch}
        loadErrorTitle={t(($) => $.alerts.tagLoadErrorTitle)}
        collection={t(($) => $.nav.tags)}
        pageHeader={{
          description: 'tags',
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.table.searchName)} />,
        }}
        empty={{
          title: t(($) => $.tags.noRecords),
          description: t(($) => $.tags.emptyState),
        }}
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
                  leftSection={<Icon icon={IconEye} />}
                  to={contactsRoute.to}
                  params={{ workspaceId }}
                  search={{ tags: Array.of(record.name) }}
                >
                  {t(($) => $.tags.viewContacts)}
                </MenuItemLink>
                <Menu.Item
                  leftSection={<Icon icon={IconTrash} />}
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
