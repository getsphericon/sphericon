import { Menu, Stack } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { IconPencil, IconTrash } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink } from '../../components/PageHeader.tsx'
import { ButtonLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { siteTemplatesDeleteMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteEmailTemplateResource } from '../../generated/site/types.gen.ts'
import { zTemplatePurpose } from '../../generated/site/zod.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { Route as templatesEditRoute } from '../../routes/workspaces/$workspaceId/templates/$templateId/edit.tsx'
import { Route as templatesRoute } from '../../routes/workspaces/$workspaceId/templates/index.tsx'
import { Route as templatesCreateRoute } from '../../routes/workspaces/$workspaceId/templates/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { templatesListQuery } from '../../utils/listQueries.ts'

export function TemplatesListPage() {
  const { t } = useTranslation()
  const listSearch = templatesRoute.useSearch()
  const pageNavigate = templatesRoute.useNavigate()
  const { workspaceId } = templatesRoute.useParams()
  const templateEditor = (record: SiteEmailTemplateResource) =>
    linkOptions({ to: templatesEditRoute.to, params: { workspaceId, templateId: record.id } })

  const deleteTemplate = useDeleteResource({
    mutation: siteTemplatesDeleteMutation(),
    pathOf: (id) => ({ workspaceId, templateId: id }),
    successMessage: t(($) => $.notifications.templateDeleted),
    errorTitle: t(($) => $.alerts.templateDeleteErrorTitle),
    consequence: t(($) => $.confirmations.deleteTemplate),
  })

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={templatesListQuery(workspaceId, listSearch)}
        search={listSearch}
        loadErrorTitle={t(($) => $.alerts.templateLoadErrorTitle)}
        collection={t(($) => $.nav.templates)}
        pageHeader={{
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.table.searchNameSubject)} />,
          toolbar: (
            <DataGrid.SelectFilter
              column="purpose"
              data={zTemplatePurpose.options.map((value) => ({
                value,
                label: t(($) => $.templates.purposes[value]),
              }))}
            />
          ),
          add: (
            <AddButtonLink
              label={t(($) => $.templates.addTemplate)}
              to={templatesCreateRoute.to}
              params={{ workspaceId }}
            />
          ),
        }}
        empty={{
          title: t(($) => $.templates.noRecords),
          action: (
            <ButtonLink variant="default" to={templatesCreateRoute.to} params={{ workspaceId }}>
              {t(($) => $.templates.addTemplate)}
            </ButtonLink>
          ),
        }}
        rowClick={{ link: templateEditor }}
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.templates.nameLabel),
            cell: ({ row: { original: record } }) => (
              <RowLink link={templateEditor(record)}>{record.name}</RowLink>
            ),
          },
          {
            accessorKey: 'purpose',
            header: t(($) => $.templates.purposeLabel),
            filterFn: selectFilterFn,
            cell: ({ row: { original: record } }) => t(($) => $.templates.purposes[record.purpose]),
          },
          {
            accessorKey: 'subject',
            header: t(($) => $.templates.subjectLabel),
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) => (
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
                  onClick={() => deleteTemplate(record.id)}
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
