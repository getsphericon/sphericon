import { Menu, Stack } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { IconPencil, IconTrash } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink } from '../../components/PageHeader.tsx'
import { ButtonLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { TemplatePurpose as zTemplatePurpose } from '../../generated/site-orval/forms.ts'
import type { SiteEmailTemplateResource } from '../../generated/site-orval/models.ts'
import {
  useSiteTemplatesDelete,
  getSiteTemplatesListQueryOptions,
} from '../../generated/site-orval/site-templates/site-templates.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as templatesEditRoute } from '../../routes/workspaces/$workspaceId/templates/$templateId/edit.tsx'
import { Route as templatesRoute } from '../../routes/workspaces/$workspaceId/templates/index.tsx'
import { Route as templatesCreateRoute } from '../../routes/workspaces/$workspaceId/templates/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { templatesListParams } from '../../utils/listParams.ts'

export function TemplatesListPage() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const listSearch = templatesRoute.useSearch()
  const pageNavigate = templatesRoute.useNavigate()
  const { workspaceId } = templatesRoute.useParams()
  const templateEditor = (record: SiteEmailTemplateResource) =>
    linkOptions({ to: templatesEditRoute.to, params: { workspaceId, templateId: record.id } })

  const deleteTemplateMutation = useSiteTemplatesDelete({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.templateDeleted)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.templateDeleteErrorTitle),
        ),
    },
  })
  const deleteTemplate = useDeleteResource({
    consequence: t(($) => $.confirmations.deleteTemplate),
    remove: (id) => deleteTemplateMutation.mutate({ workspaceId, templateId: id }),
  })

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={getSiteTemplatesListQueryOptions(workspaceId, templatesListParams(listSearch))}
        search={listSearch}
        loadErrorTitle={t(($) => $.alerts.templateLoadErrorTitle)}
        collection={t(($) => $.nav.templates)}
        pageHeader={{
          description: 'templates',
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
              resetScroll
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
                  leftSection={<Icon icon={IconPencil} />}
                  to={templatesEditRoute.to}
                  params={{ workspaceId, templateId: record.id }}
                >
                  {t(($) => $.actions.edit)}
                </MenuItemLink>
                <Menu.Item
                  leftSection={<Icon icon={IconTrash} />}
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
