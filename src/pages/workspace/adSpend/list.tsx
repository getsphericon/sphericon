import { ActionBar, Button, Menu, Stack, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { IconPencil, IconTrash, IconUpload } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions, Outlet } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../../components/Icon.tsx'
import { PagedTable } from '../../../components/PagedTable.tsx'
import type { Selected } from '../../../components/PagedTable.tsx'
import { AddSplitButton, EmptyAddLink } from '../../../components/PageHeader.tsx'
import { ButtonLink, MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { UnavailableAction } from '../../../components/UnavailableAction.tsx'
import { AdSpendOrigin as zAdSpendOrigin } from '../../../generated/site-orval/forms.ts'
import type { SiteAdSpendResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteAdSpendListQueryOptions,
  useSiteAdSpendDeleteMany,
  useSiteAdSpendEntriesDelete,
} from '../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useDeleteResource } from '../../../hooks/useDeleteResource.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import {
  Route as adSpendRoute,
  adSpendListParams,
} from '../../../routes/workspaces/$workspaceId/analytics/ad-spend.tsx'
import { Route as entryRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend/entries/$entryId.tsx'
import { Route as importRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend/import.tsx'
import { Route as newEntryRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend/new.tsx'
import { Route as importsRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend_/imports.tsx'
import { withPage } from '../../../searchSchemas.ts'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'

// The campaign as the list names it: its name, or its id where the origin gave no name.
const campaignOf = (record: SiteAdSpendResource) => record.campaignName ?? record.campaignId ?? '-'

// The Workspace's ad spend (ADR 0427), a row for a campaign and a day of one origin. A row entered by
// hand opens its entry, which it is a day of, for who may change it; a row of a file or of the API is replaced by the next
// one sent, so it can only be deleted.
export function AdSpendPage() {
  const { t } = useTranslation()
  const { workspaceId } = adSpendRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const manage = can(workspace, 'ad_spend:manage')
  const search = adSpendRoute.useSearch()
  const navigate = adSpendRoute.useNavigate()
  const { formatDay, formatMoney, formatNumber } = useFormat()
  const feedback = useMutationFeedback()
  const deleteEntry = useSiteAdSpendEntriesDelete({
    mutation: {
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.adSpend.deleteError),
        ),
    },
  })
  const confirmDeleteEntry = useDeleteResource({
    title: t(($) => $.adSpend.entry.deleteTitle),
    consequence: t(($) => $.adSpend.entry.deleteConsequence),
    remove: (entryId) => deleteEntry.mutate({ workspaceId, entryId }),
  })
  const entryLink = ({ entryId }: SiteAdSpendResource) =>
    entryId === null || !manage
      ? null
      : linkOptions({
          to: entryRoute.to,
          params: { workspaceId, entryId },
          search: true,
          resetScroll: false,
        })

  return (
    // The space under the table keeps its last row and the pages clear of the bar of the selection.
    <Stack flex={1} pb={80}>
      <PagedTable
        onPageChange={(next) => void navigate({ search: withPage(next) })}
        options={getSiteAdSpendListQueryOptions(workspaceId, adSpendListParams(search))}
        search={search}
        loadErrorTitle={t(($) => $.adSpend.loadError)}
        collection={t(($) => $.adSpend.title)}
        pageHeader={{
          description: 'adSpend',
          add: manage ? (
            <AddSplitButton
              label={t(($) => $.adSpend.add)}
              to={newEntryRoute.to}
              params={{ workspaceId }}
              search
              moreLabel={t(($) => $.adSpend.moreWaysToAdd)}
            >
              <MenuItemLink
                leftSection={<Icon icon={IconUpload} />}
                to={importRoute.to}
                params={{ workspaceId }}
                search
                resetScroll={false}
              >
                {t(($) => $.adSpend.importCsv)}
              </MenuItemLink>
            </AddSplitButton>
          ) : null,
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.adSpend.searchCampaign)} />,
          toolbar: (
            <DataGrid.SelectFilter
              column="origin"
              data={zAdSpendOrigin.options.map((value) => ({
                value,
                label: t(($) => $.adSpend.origins[value]),
              }))}
            />
          ),
        }}
        tableActions={
          <ButtonLink
            variant="default"
            size="grid-toolbar"
            to={importsRoute.to}
            params={{ workspaceId }}
          >
            {t(($) => $.adSpend.imports.title)}
          </ButtonLink>
        }
        empty={{
          title: t(($) => $.adSpend.noRecords),
          description: t(($) => $.adSpend.emptyState),
          action: manage ? (
            <EmptyAddLink
              label={t(($) => $.adSpend.add)}
              to={newEntryRoute.to}
              params={{ workspaceId }}
              search
            />
          ) : null,
        }}
        rowClick={{ link: entryLink }}
        selection={
          manage
            ? {
                rowId: (record) => record.id,
                bar: (selected) => (
                  <AdSpendSelectionBar workspaceId={workspaceId} selected={selected} />
                ),
              }
            : undefined
        }
        columns={[
          {
            id: 'campaign',
            accessorFn: campaignOf,
            header: t(($) => $.adSpend.campaign),
            cell: ({ row: { original: record } }) => (
              <Stack gap={0}>
                <RowLink link={entryLink(record)}>{campaignOf(record)}</RowLink>
                {record.campaignId === null || record.campaignName === null ? null : (
                  <Text size="xs" c="dimmed">
                    {t(($) => $.adSpend.campaignIdOf, { campaignId: record.campaignId })}
                  </Text>
                )}
                {record.accountId === null ? null : (
                  <Text size="xs" c="dimmed">
                    {t(($) => $.adSpend.account, { account: record.accountId })}
                  </Text>
                )}
              </Stack>
            ),
          },
          {
            accessorKey: 'day',
            header: t(($) => $.adSpend.day),
            cell: ({ row: { original: record } }) => formatDay(record.day),
          },
          {
            accessorKey: 'spend',
            header: t(($) => $.adSpend.spend),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => formatMoney(record.spend, record.currency),
          },
          {
            accessorKey: 'impressions',
            header: t(($) => $.adSpend.impressions),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) =>
              record.impressions === null ? '-' : formatNumber(record.impressions),
          },
          {
            accessorKey: 'clicks',
            header: t(($) => $.adSpend.clicks),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) =>
              record.clicks === null ? '-' : formatNumber(record.clicks),
          },
          {
            accessorKey: 'origin',
            header: t(($) => $.adSpend.origin),
            filterFn: selectFilterFn,
            cell: ({ row: { original: record } }) => t(($) => $.adSpend.origins[record.origin]),
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) => {
              const { entryId } = record
              return entryId === null || !manage ? null : (
                <RowActionsMenu>
                  <MenuItemLink
                    leftSection={<Icon icon={IconPencil} />}
                    to={entryRoute.to}
                    params={{ workspaceId, entryId }}
                    search
                    resetScroll={false}
                  >
                    {t(($) => $.adSpend.entry.edit)}
                  </MenuItemLink>
                  <Menu.Divider />
                  <Menu.Item
                    leftSection={<Icon icon={IconTrash} />}
                    onClick={() => confirmDeleteEntry(entryId, { name: campaignOf(record) })}
                  >
                    {t(($) => $.adSpend.entry.delete)}
                  </Menu.Item>
                </RowActionsMenu>
              )
            },
          },
        ]}
      />
      {/* The dialogs, each at an address of its own (ADR 0348). */}
      <Outlet />
    </Stack>
  )
}

// The bar of the ticked rows. A row entered by hand is a day of its entry, so it is not deleted alone.
function AdSpendSelectionBar({
  workspaceId,
  selected: { records, untick },
}: {
  workspaceId: string
  selected: Selected<SiteAdSpendResource>
}) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const confirm = useConfirmation()
  const ids = records.map(({ id }) => id)
  const remove = useSiteAdSpendDeleteMany({
    mutation: {
      onSuccess: (_, { data }) => {
        feedback.success(t(($) => $.adSpend.selection.deleted, { count: data.ids.length }))
        untick(data.ids)
      },
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.adSpend.deleteError),
        ),
    },
  })
  const count = t(($) => $.adSpend.selection.count, { n: records.length })
  const label = t(($) => $.actions.delete)
  return (
    <ActionBar
      opened={records.length > 0}
      onClose={() => untick(ids)}
      shadow="md"
      aria-label={t(($) => $.adSpend.selection.label)}
      announcement={count}
    >
      <Text size="sm">{count}</Text>
      <ActionBar.Divider />
      {records.some(({ entryId }) => entryId !== null) ? (
        <UnavailableAction
          icon={IconTrash}
          label={label}
          reason={t(($) => $.adSpend.selection.entrySelected)}
        />
      ) : (
        <Button
          variant="default"
          size="compact-sm"
          leftSection={<Icon icon={IconTrash} />}
          loading={remove.isPending}
          onClick={() =>
            confirm({
              title: t(($) => $.adSpend.selection.deleteTitle),
              description: t(($) => $.adSpend.selection.deleteConsequence, {
                count: records.length,
              }),
              onConfirm: () => remove.mutate({ workspaceId, data: { ids } }),
            })
          }
        >
          {label}
        </Button>
      )}
    </ActionBar>
  )
}
