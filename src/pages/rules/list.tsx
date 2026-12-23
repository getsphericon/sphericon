import { Menu, Stack } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { IconEye, IconPencil, IconPlayerPause, IconTrash, IconUpload } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { ButtonLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { SiteRuleState as zSiteRuleState } from '../../generated/site-orval/forms.ts'
import { SiteRulesSort } from '../../generated/site-orval/models.ts'
import type { SiteRuleResource, SortDirection } from '../../generated/site-orval/models.ts'
import {
  useSiteRulesPublish,
  useSiteRulesDeactivate,
  useSiteRulesDelete,
  getSiteRulesListQueryOptions,
} from '../../generated/site-orval/site-rules/site-rules.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { Route as rulesDetailRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/index.tsx'
import { Route as rulesRoute } from '../../routes/workspaces/$workspaceId/rules/index.tsx'
import { Route as rulesCreateRoute } from '../../routes/workspaces/$workspaceId/rules/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { rulesListParams } from '../../utils/listParams.ts'
import { offersPublication, publicationLabel } from '../../utils/publicationDecision.ts'
import { RuleDoesCell } from './RuleDoesCell.tsx'
import { RuleStatus } from './RuleStatus.tsx'
import { usePublishReview } from './usePublishReview.tsx'

// The direction a column sorts in until the person turns it: by name A to Z, by the last change
// the newest first.
const defaultDirection = (column: SiteRulesSort) => (column === SiteRulesSort.name ? 'asc' : 'desc')

export function RulesListPage() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = rulesRoute.useParams()
  const ruleDetail = (record: SiteRuleResource) =>
    linkOptions({ to: rulesDetailRoute.to, params: { workspaceId, ruleId: record.id } })

  const publish = useSiteRulesPublish({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.rulePublished)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.ruleStatusErrorTitle),
        ),
    },
  })
  // Publish from a row asks first, with the review of the draft (ADR 0132).
  const publishReview = usePublishReview()
  const confirm = useConfirmation()
  const deactivate = useSiteRulesDeactivate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.ruleDeactivated)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.ruleStatusErrorTitle),
        ),
    },
  })
  const deleteRuleMutation = useSiteRulesDelete({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.ruleDeleted)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.ruleDeleteErrorTitle),
        ),
    },
  })
  const deleteRule = useDeleteResource({
    title: t(($) => $.confirmations.deleteRuleTitle),
    consequence: t(($) => $.confirmations.deleteRule),
    remove: (id) => deleteRuleMutation.mutate({ workspaceId, ruleId: id }),
  })
  const listSearch = rulesRoute.useSearch()
  const { sort: column, direction } = listSearch
  const routeNavigate = rulesRoute.useNavigate()

  // A column picked anew starts in its own direction; the column already sorted by turns round. The
  // default order is the absent params, so the plain URL is the list, and a new order starts again
  // from the first page.
  const changeSort = (nextColumn: string, nextDirection: SortDirection) => {
    const nextSort =
      nextColumn === SiteRulesSort.name ? SiteRulesSort.name : SiteRulesSort.updatedAt
    const turned = nextSort === column ? nextDirection : defaultDirection(nextSort)
    void routeNavigate({
      search: (prev) => ({
        ...prev,
        sort: nextSort === SiteRulesSort.updatedAt ? undefined : nextSort,
        direction: turned === defaultDirection(nextSort) ? undefined : turned,
        page: 1,
      }),
      replace: true,
    })
  }

  return (
    <Stack flex={1}>
      {publishReview.modal}
      <PagedTable
        onPageChange={(next) => void routeNavigate({ search: withPage(next) })}
        options={getSiteRulesListQueryOptions(workspaceId, rulesListParams(listSearch))}
        search={listSearch}
        loadErrorTitle={t(($) => $.alerts.ruleLoadErrorTitle)}
        collection={t(($) => $.nav.rules)}
        pageHeader={{
          description: 'rules',
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.table.searchName)} />,
          toolbar: (
            <DataGrid.SelectFilter
              column="state"
              data={zSiteRuleState.options.map((value) => ({
                value,
                label: t(($) => $.rules.state[value]),
              }))}
            />
          ),
          add: (
            <AddButtonLink
              label={t(($) => $.rules.addRule)}
              to={rulesCreateRoute.to}
              resetScroll
              params={{ workspaceId }}
            />
          ),
        }}
        empty={{
          title: t(($) => $.rules.noRecords),
          action: (
            <ButtonLink variant="default" to={rulesCreateRoute.to} params={{ workspaceId }}>
              {t(($) => $.rules.addRule)}
            </ButtonLink>
          ),
        }}
        sort={{ column, direction: direction ?? defaultDirection(column), onChange: changeSort }}
        rowClick={{ link: ruleDetail }}
        columns={[
          {
            accessorKey: SiteRulesSort.name,
            header: t(($) => $.rules.nameLabel),
            enableSorting: true,
            cell: ({ row: { original: record } }) => (
              <RowLink link={ruleDetail(record)}>{record.name}</RowLink>
            ),
          },
          {
            // The column shows the status and filters by the state the list's query names, which
            // tells a draft from a published Rule.
            id: 'state',
            accessorKey: 'activityState',
            header: t(($) => $.rules.statusLabel),
            filterFn: selectFilterFn,
            cell: ({ row: { original: record } }) => <RuleStatus rule={record} withDraftDetails />,
          },
          {
            // What the Rule does: its live version, else the draft of one never published.
            id: 'does',
            header: t(($) => $.rules.doesColumn),
            cell: ({ row: { original: record } }) => {
              const version = record.live ?? record.draft
              return version ? <RuleDoesCell version={version} /> : '-'
            },
          },
          {
            id: 'lastFiredAt',
            header: t(($) => $.rules.lastFiredColumn),
            cell: ({ row: { original: record } }) =>
              record.lastFiredAt ? <RelativeTime value={record.lastFiredAt} /> : '-',
          },
          {
            accessorKey: SiteRulesSort.updatedAt,
            header: t(($) => $.rules.updatedLabel),
            enableSorting: true,
            cell: ({ row: { original: record } }) => <RelativeTime value={record.updatedAt} />,
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) => (
              <RowActionsMenu>
                <MenuItemLink
                  leftSection={<Icon icon={IconEye} />}
                  to={rulesDetailRoute.to}
                  params={{ workspaceId, ruleId: record.id }}
                >
                  {t(($) => $.actions.view)}
                </MenuItemLink>
                {record.activityState === 'active' ? (
                  <Menu.Item
                    leftSection={<Icon icon={IconPlayerPause} />}
                    onClick={() =>
                      confirm({
                        title: t(($) => $.rules.deactivateTitle),
                        name: record.name,
                        description: t(($) => $.rules.deactivateDescription),
                        confirmLabel: t(($) => $.rules.deactivate),
                        onConfirm: () => deactivate.mutate({ workspaceId, ruleId: record.id }),
                      })
                    }
                  >
                    {t(($) => $.rules.deactivate)}
                  </Menu.Item>
                ) : null}
                {offersPublication(record.publicationDecision) ? (
                  <Menu.Item
                    leftSection={<Icon icon={IconUpload} />}
                    onClick={() =>
                      publishReview.review({
                        ruleId: record.id,
                        publish: (revision) =>
                          publish.mutate({ workspaceId, ruleId: record.id, data: { revision } }),
                      })
                    }
                  >
                    {publicationLabel(t, record.publicationDecision)}
                  </Menu.Item>
                ) : null}
                <MenuItemLink
                  leftSection={<Icon icon={IconPencil} />}
                  to={rulesEditRoute.to}
                  params={{ workspaceId, ruleId: record.id }}
                >
                  {t(($) => $.actions.edit)}
                </MenuItemLink>
                <Menu.Item
                  leftSection={<Icon icon={IconTrash} />}
                  onClick={() => deleteRule(record.id, { name: record.name })}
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
