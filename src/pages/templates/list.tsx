import { Group, Menu, Stack } from '@mantine/core'
import { IconPencil, IconTrash } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink } from '../../components/PageHeader.tsx'
import { ButtonLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import { siteTemplatesDeleteMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteEmailTemplateResource } from '../../generated/site/types.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { Route as templatesEditRoute } from '../../routes/workspaces/$workspaceId/templates/$templateId/edit.tsx'
import { Route as templatesRoute } from '../../routes/workspaces/$workspaceId/templates/index.tsx'
import { Route as templatesCreateRoute } from '../../routes/workspaces/$workspaceId/templates/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { templatesListQuery } from '../../utils/listQueries.ts'
import type { FieldColumn } from '../../utils/tableColumns.ts'

export function TemplatesListPage() {
  const { t } = useTranslation()
  const listSearch = templatesRoute.useSearch()
  const { search } = listSearch
  const pageNavigate = templatesRoute.useNavigate()
  const textFilter = useTableSearch(
    search,
    t(($) => $.table.searchNameSubject),
    (value) =>
      void pageNavigate({
        search: (prev) => ({ ...prev, search: value, page: 1 }),
        replace: true,
      }),
  )
  const { workspaceId } = templatesRoute.useParams()
  const templateEditor = (record: SiteEmailTemplateResource) =>
    linkOptions({ to: templatesEditRoute.to, params: { workspaceId, templateId: record.id } })

  const deleteTemplate = useDeleteResource({
    mutation: siteTemplatesDeleteMutation(),
    workspaceId,
    successMessage: t(($) => $.notifications.templateDeleted),
    errorTitle: t(($) => $.alerts.templateDeleteErrorTitle),
    consequence: t(($) => $.confirmations.deleteTemplate),
  })

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={templatesListQuery(workspaceId, listSearch)}
        loadErrorTitle={t(($) => $.alerts.templateLoadErrorTitle)}
        collection={t(($) => $.nav.templates)}
        pageHeader={{
          ...textFilter.header,
          add: (
            <AddButtonLink
              label={t(($) => $.templates.addTemplate)}
              to={templatesCreateRoute.to}
              params={{ workspaceId }}
            />
          ),
        }}
        empty={
          search
            ? textFilter.empty
            : {
                title: t(($) => $.templates.noRecords),
                action: (
                  <ButtonLink
                    variant="default"
                    to={templatesCreateRoute.to}
                    params={{ workspaceId }}
                  >
                    {t(($) => $.templates.addTemplate)}
                  </ButtonLink>
                ),
              }
        }
        rowClick={{ link: templateEditor }}
        columns={[
          {
            accessor: 'name',
            title: t(($) => $.templates.nameLabel),
            render: (record) => <RowLink link={templateEditor(record)}>{record.name}</RowLink>,
          },
          {
            accessor: 'subject',
            title: t(($) => $.templates.subjectLabel),
          } satisfies FieldColumn<SiteEmailTemplateResource>,
          {
            accessor: 'actions',
            title: t(($) => $.table.actions),
            render: (record) => (
              <Group justify="flex-end">
                <RowActionsMenu>
                  <MenuItemLink
                    leftSection={<IconPencil size={16} />}
                    to={templatesEditRoute.to}
                    params={{ workspaceId, templateId: record.id }}
                  >
                    {t(($) => $.actions.edit)}
                  </MenuItemLink>
                  <Menu.Item
                    leftSection={<IconTrash size={16} />}
                    color="red"
                    onClick={() => deleteTemplate(record.id)}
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
