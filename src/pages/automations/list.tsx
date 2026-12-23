import { Menu, Stack, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import {
  IconArchive,
  IconArchiveOff,
  IconChartBar,
  IconPencil,
  IconPlayerPause,
  IconUpload,
} from '@tabler/icons-react'
import { linkOptions, Outlet } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink, EmptyAddLink } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { SiteAutomationState as zSiteAutomationState } from '../../generated/site-orval/forms.ts'
import { SiteAutomationsSort } from '../../generated/site-orval/models.ts'
import type { SiteAutomationResource, SortDirection } from '../../generated/site-orval/models.ts'
import {
  useSiteAutomationsPublish,
  useSiteAutomationsArchive,
  useSiteAutomationsUnarchive,
  getSiteAutomationsListQueryOptions,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations.tsx'
import { Route as newAutomationRoute } from '../../routes/workspaces/$workspaceId/automations/new.tsx'
import { Route as automationsEditRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/edit.tsx'
import { Route as automationsReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
import { withPage } from '../../searchSchemas.ts'
import { automationsListParams } from '../../utils/listParams.ts'
import { offersPublication, publicationLabel } from '../../utils/publicationDecision.ts'
import { AutomationStatus } from './AutomationStatus.tsx'
import { useDeactivateAutomation } from './deactivateAutomation.tsx'
import { TriggerCell } from './TriggerCell.tsx'
import { usePublishRefusal } from './usePublishRefusal.tsx'
import { usePublishReview } from './usePublishReview.tsx'

// The direction a column sorts in until the person turns it: by name A to Z, by the last change
// the newest first.
const defaultDirection = (column: SiteAutomationsSort) =>
  column === SiteAutomationsSort.name ? 'asc' : 'desc'

export function AutomationsListPage() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const { workspaceId } = automationsRoute.useParams()

  const handlePublishRefusal = usePublishRefusal(workspaceId)
  const publishMutation = useSiteAutomationsPublish({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.automationPublished)),
      onError: (error) => {
        if (!handlePublishRefusal(error)) {
          actionFeedback.error(
            error,
            t(($) => $.alerts.automationStatusErrorTitle),
          )
        }
      },
    },
  })

  // Publish from a row asks first with the review of the draft (ADR 0132) and the lint's warnings
  // of the version it arms (ADR 0188), which the confirmation reads: the list holds none.
  const publishReview = usePublishReview()

  const deactivation = useDeactivateAutomation(workspaceId)

  const archiveMutation = useSiteAutomationsArchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.automationArchived)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.automationArchiveErrorTitle),
        ),
    },
  })

  const unarchiveMutation = useSiteAutomationsUnarchive({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.automationRestored)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.automationRestoreErrorTitle),
        ),
    },
  })

  const search = automationsRoute.useSearch()
  const { sort, direction } = search
  const routeNavigate = automationsRoute.useNavigate()
  const automationReport = (record: { id: string }) =>
    linkOptions({ to: automationsReportRoute.to, params: { workspaceId, automationId: record.id } })

  // A change of the order changes only its own keys of the search and starts again from the first
  // page.
  type ListSearch = ReturnType<typeof automationsRoute.useSearch>
  const changeSearch = (patch: Partial<ListSearch>) =>
    void routeNavigate({
      search: (prev) => ({ ...prev, ...patch, page: 1 }),
      replace: true,
    })

  // The order on screen: the last changed first unless the URL says otherwise, and by name A to Z
  // unless it says Z to A. The default order is the absent params, so the plain URL is the list.
  const column = sort
  // A column picked anew starts in its own direction; the column already sorted by turns round.
  const changeSort = (nextColumn: string, nextDirection: SortDirection) => {
    const nextSort =
      nextColumn === SiteAutomationsSort.name
        ? SiteAutomationsSort.name
        : SiteAutomationsSort.updatedAt
    const turned = nextSort === column ? nextDirection : defaultDirection(nextSort)
    changeSearch({
      sort: nextSort === SiteAutomationsSort.updatedAt ? undefined : nextSort,
      direction: turned === defaultDirection(nextSort) ? undefined : turned,
    })
  }

  const empty = {
    title: t(($) => $.automations.noRecords),
    action: (
      <EmptyAddLink
        label={t(($) => $.automations.addAutomation)}
        to={newAutomationRoute.to}
        params={{ workspaceId }}
        search
      />
    ),
  }

  // A row's actions in the order of docs/standards/ui.md: view, edit, the others. Publish and
  // Deactivate follow the detail page's DraftControls, so an active automation with
  // unpublished changes offers both. An automation is archived, never deleted (ADR 0100), and
  // Archive is undone by Restore, so no action is red; an archived one is read-only until then.
  const rowActions = (record: SiteAutomationResource) => {
    const path = { workspaceId, automationId: record.id }
    const params = { workspaceId, automationId: record.id }
    const reportLink = (
      <MenuItemLink
        leftSection={<Icon icon={IconChartBar} />}
        to={automationsReportRoute.to}
        params={params}
      >
        {t(($) => $.actions.report)}
      </MenuItemLink>
    )
    if (record.archivedAt) {
      return (
        <>
          {reportLink}
          <Menu.Item
            leftSection={<Icon icon={IconArchiveOff} />}
            onClick={() =>
              unarchiveMutation.mutate({
                workspaceId: path.workspaceId,
                automationId: path.automationId,
              })
            }
          >
            {t(($) => $.actions.unarchive)}
          </Menu.Item>
        </>
      )
    }
    return (
      <>
        {reportLink}
        <MenuItemLink
          leftSection={<Icon icon={IconPencil} />}
          to={automationsEditRoute.to}
          params={params}
        >
          {t(($) => $.actions.edit)}
        </MenuItemLink>
        {offersPublication(record.publicationDecision) ? (
          <Menu.Item
            leftSection={<Icon icon={IconUpload} />}
            onClick={() =>
              publishReview.review({
                automationId: record.id,
                publish: (revision) =>
                  publishMutation.mutate({
                    workspaceId: path.workspaceId,
                    automationId: path.automationId,
                    data: { revision },
                  }),
              })
            }
          >
            {publicationLabel(t, record.publicationDecision)}
          </Menu.Item>
        ) : null}
        {record.activityState === 'active' ? (
          <Menu.Item
            leftSection={<Icon icon={IconPlayerPause} />}
            onClick={() => deactivation.deactivate(record.id)}
          >
            {t(($) => $.automations.deactivate)}
          </Menu.Item>
        ) : null}
        <Menu.Item
          leftSection={<Icon icon={IconArchive} />}
          onClick={() =>
            archiveMutation.mutate({
              workspaceId: path.workspaceId,
              automationId: path.automationId,
            })
          }
        >
          {t(($) => $.actions.archive)}
        </Menu.Item>
      </>
    )
  }

  return (
    <Stack flex={1}>
      {publishReview.modal}
      <PagedTable
        onPageChange={(next) => void routeNavigate({ search: withPage(next) })}
        options={getSiteAutomationsListQueryOptions(workspaceId, automationsListParams(search))}
        search={search}
        loadErrorTitle={t(($) => $.alerts.automationLoadErrorTitle)}
        collection={t(($) => $.nav.automations)}
        pageHeader={{
          description: 'automations',
          add: (
            <AddButtonLink
              label={t(($) => $.automations.addAutomation)}
              to={newAutomationRoute.to}
              params={{ workspaceId }}
              search
            />
          ),
          toolbar: (
            <>
              <DataGrid.SelectFilter
                column="state"
                data={zSiteAutomationState.options.map((value) => ({
                  value,
                  label: t(($) => $.automations.state[value]),
                }))}
              />
              <DataGrid.ToggleFilter column="archived" />
            </>
          ),
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.automations.searchPlaceholder)} />,
        }}
        sort={{
          column,
          direction: direction ?? defaultDirection(column),
          onChange: changeSort,
        }}
        empty={empty}
        columnVisibility={{ archived: false }}
        rowClick={{ link: automationReport }}
        columns={[
          {
            accessorKey: SiteAutomationsSort.name,
            header: t(($) => $.automations.nameLabel),
            enableSorting: true,
            cell: ({ row: { original: record } }) => (
              <RowLink link={automationReport(record)}>{record.name}</RowLink>
            ),
          },
          {
            // The column shows the status and filters by the state the list's query names, which
            // tells a draft from a published automation.
            id: 'state',
            accessorKey: 'status',
            header: t(($) => $.automations.statusLabel),
            filterFn: selectFilterFn,
            cell: ({ row: { original: record } }) => (
              <AutomationStatus automation={record} withDraftDetails />
            ),
          },
          {
            id: 'trigger',
            header: t(($) => $.automations.triggerColumn),
            // What enrolls Contacts: the live version's Trigger, or the draft's before publishing.
            cell: ({ row: { original: record } }) => {
              const trigger = (record.live ?? record.draft)?.trigger
              if (trigger === undefined) {
                return '-'
              }
              return <TriggerCell trigger={trigger} workspaceId={workspaceId} />
            },
          },
          {
            id: 'inProgress',
            header: t(($) => $.automations.inProgressColumn),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) =>
              record.counts === null ? '-' : formatNumber(record.counts.inProgress),
          },
          {
            id: 'entered',
            header: t(($) => $.automations.enteredColumn),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => {
              const { counts } = record
              if (counts === null) {
                return '-'
              }
              return (
                <Stack gap={0} align="flex-end">
                  <Text span size="sm">
                    {formatNumber(counts.entered)}
                  </Text>
                  {counts.failed > 0 && (
                    <Text span size="xs" c="dimmed">
                      {t(($) => $.automations.failedCount, { count: counts.failed })}
                    </Text>
                  )}
                </Stack>
              )
            },
          },
          {
            accessorKey: SiteAutomationsSort.updatedAt,
            header: t(($) => $.automations.updatedLabel),
            enableSorting: true,
            cell: ({ row: { original: record } }) => <RelativeTime value={record.updatedAt} />,
          },
          {
            // Filters by, not shown: the grid's toggle chip lists the archived automations instead of
            // the kept ones (archivableSearch).
            id: 'archived',
            accessorFn: (record) => Boolean(record.archivedAt),
            header: t(($) => $.archive.archived),
            filterFn: 'equals',
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) => (
              <RowActionsMenu>{rowActions(record)}</RowActionsMenu>
            ),
          },
        ]}
      />
      <Outlet />
    </Stack>
  )
}
