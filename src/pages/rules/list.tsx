import { Group, Menu, Stack } from '@mantine/core'
import { IconEye, IconPencil, IconPlayerPause, IconTrash, IconUpload } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { EventActionNames } from '../../components/EventActionName.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink } from '../../components/PageHeader.tsx'
import { ButtonLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import {
  siteRulesPublishMutation,
  siteRulesDeactivateMutation,
  siteRulesDeleteMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteRuleResource } from '../../generated/site/types.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { Route as rulesDetailRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/index.tsx'
import { Route as rulesRoute } from '../../routes/workspaces/$workspaceId/rules/index.tsx'
import { Route as rulesCreateRoute } from '../../routes/workspaces/$workspaceId/rules/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { rulesListQuery } from '../../utils/listQueries.ts'
import { RuleStatusBadge } from './RuleStatusBadge.tsx'
import { usePublishReview } from './usePublishReview.tsx'

export function RulesListPage() {
  const { t } = useTranslation()
  const { workspaceId } = rulesRoute.useParams()
  const ruleDetail = (record: SiteRuleResource) =>
    linkOptions({ to: rulesDetailRoute.to, params: { workspaceId, ruleId: record.id } })

  const publish = useResourceMutation({
    mutation: siteRulesPublishMutation(),
    successMessage: t(($) => $.notifications.rulePublished),
    errorTitle: t(($) => $.alerts.ruleStatusErrorTitle),
  })
  // Publish from a row asks first, with the review of the draft (ADR 0132).
  const publishReview = usePublishReview()
  const confirm = useConfirmation()
  const deactivate = useResourceMutation({
    mutation: siteRulesDeactivateMutation(),
    successMessage: t(($) => $.notifications.ruleDeactivated),
    errorTitle: t(($) => $.alerts.ruleStatusErrorTitle),
  })
  const deleteRule = useDeleteResource({
    mutation: siteRulesDeleteMutation(),
    workspaceId,
    successMessage: t(($) => $.notifications.ruleDeleted),
    errorTitle: t(($) => $.alerts.ruleDeleteErrorTitle),
    consequence: t(($) => $.confirmations.deleteRule),
  })
  const listSearch = rulesRoute.useSearch()
  const { search } = listSearch
  const routeNavigate = rulesRoute.useNavigate()
  const textFilter = useTableSearch(
    search,
    t(($) => $.table.searchName),
    (value) =>
      void routeNavigate({
        search: (prev) => ({ ...prev, search: value, page: 1 }),
        replace: true,
      }),
  )

  return (
    <Stack flex={1}>
      {publishReview.modal}
      <PagedTable
        onPageChange={(next) => void routeNavigate({ search: withPage(next) })}
        options={rulesListQuery(workspaceId, listSearch)}
        loadErrorTitle={t(($) => $.alerts.ruleLoadErrorTitle)}
        collection={t(($) => $.nav.rules)}
        pageHeader={{
          ...textFilter.header,
          add: (
            <AddButtonLink
              label={t(($) => $.rules.addRule)}
              to={rulesCreateRoute.to}
              params={{ workspaceId }}
            />
          ),
        }}
        empty={
          search
            ? textFilter.empty
            : {
                title: t(($) => $.rules.noRecords),
                action: (
                  <ButtonLink variant="default" to={rulesCreateRoute.to} params={{ workspaceId }}>
                    {t(($) => $.rules.addRule)}
                  </ButtonLink>
                ),
              }
        }
        rowClick={{ link: ruleDetail }}
        columns={[
          {
            accessor: 'name',
            title: t(($) => $.rules.nameLabel),
            render: (record) => <RowLink link={ruleDetail(record)}>{record.name}</RowLink>,
          },
          {
            // What the Rule reacts to: its live version, else the draft of one never published.
            accessor: 'live',
            title: t(($) => $.rules.triggerColumn),
            render: (record) => (
              <EventActionNames actions={(record.live ?? record.draft)?.triggerEvents ?? []} />
            ),
          },
          {
            accessor: 'status',
            title: t(($) => $.rules.statusLabel),
            render: (record) => <RuleStatusBadge rule={record} />,
          },
          {
            accessor: 'actions',
            title: t(($) => $.table.actions),
            render: (record) => (
              <Group justify="flex-end">
                <RowActionsMenu>
                  <MenuItemLink
                    leftSection={<IconEye size={16} />}
                    to={rulesDetailRoute.to}
                    params={{ workspaceId, ruleId: record.id }}
                  >
                    {t(($) => $.actions.view)}
                  </MenuItemLink>
                  {record.status === 'active' ? (
                    <Menu.Item
                      leftSection={<IconPlayerPause size={16} />}
                      onClick={() =>
                        confirm({
                          title: t(($) => $.rules.deactivateTitle),
                          description: t(($) => $.rules.deactivateDescription),
                          confirmLabel: t(($) => $.rules.deactivate),
                          onConfirm: () =>
                            deactivate.mutate({ path: { workspaceId, id: record.id } }),
                        })
                      }
                    >
                      {t(($) => $.rules.deactivate)}
                    </Menu.Item>
                  ) : (
                    <Menu.Item
                      leftSection={<IconUpload size={16} />}
                      onClick={() =>
                        publishReview.review({
                          ruleId: record.id,
                          publish: (revision) =>
                            publish.mutate({
                              path: { workspaceId, id: record.id },
                              body: { revision },
                            }),
                        })
                      }
                    >
                      {t(($) => $.rules.publish)}
                    </Menu.Item>
                  )}
                  <MenuItemLink
                    leftSection={<IconPencil size={16} />}
                    to={rulesEditRoute.to}
                    params={{ workspaceId, ruleId: record.id }}
                  >
                    {t(($) => $.actions.edit)}
                  </MenuItemLink>
                  <Menu.Item
                    leftSection={<IconTrash size={16} />}
                    color="red"
                    onClick={() => deleteRule(record.id)}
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
