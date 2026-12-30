import { Button, EmptyState, Group, Menu, Modal, Stack, Text } from '@mantine/core'
import { IconArrowDown, IconArrowUp, IconPencil, IconTrash } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { matcherDraft } from '../../../components/matcher/matcherDraft.ts'
import { AddButtonLink, EmptyAddLink } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { StillCounting } from '../../../components/results/StillCounting.tsx'
import { whileCounting } from '../../../components/results/whileCounting.ts'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowButton } from '../../../components/RowLink.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { SiteWorkspaceResultList } from '../../../generated/site-orval/forms.ts'
import type {
  SiteWorkspaceResource,
  SiteWorkspaceResultResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspaceResultsListQueryOptions,
  useSiteWorkspaceResultsDelete,
  useSiteWorkspaceResultsListSuspense,
  useSiteWorkspaceResultsReorder,
  useSiteWorkspaceResultsSuggestionsSuspense,
  useSiteWorkspaceResultsUpdate,
} from '../../../generated/site-orval/site-workspace-results/site-workspace-results.ts'
import { useDeleteResource } from '../../../hooks/useDeleteResource.ts'
import { useEventActionLabel } from '../../../hooks/useEventActionLabel.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as resultsRoute } from '../../../routes/workspaces/$workspaceId/analytics/results.tsx'
import { Route as newResultRoute } from '../../../routes/workspaces/$workspaceId/analytics/results/new.tsx'
import { maxItemsOf } from '../../../utils/bounds.ts'
import { can } from '../../../utils/permissions.ts'
import { SettingsFrame } from '../settings/SettingsFrame.tsx'
import { ResultForm } from './ResultForm.tsx'

const MAX_RESULTS = maxItemsOf(SiteWorkspaceResultList.shape.items)

// ResultsPage is the Workspace's Results list (ADR 0404): the Events it counts as what its messages
// are for, in the order they matter. No figure is here; the reports show them.
export function ResultsPage() {
  const { t } = useTranslation()
  const { workspaceId } = resultsRoute.useParams()
  // The header stands while the list loads or fails; a full list takes its Add away.
  const { data } = useQuery(getSiteWorkspaceResultsListQueryOptions(workspaceId))
  const full = (data?.items.length ?? 0) >= MAX_RESULTS

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.results.title)}
      renderAdd={(workspace) =>
        can(workspace, 'results:manage') && !full ? (
          <AddButtonLink
            label={t(($) => $.settings.results.add)}
            to={newResultRoute.to}
            params={{ workspaceId }}
            search
          />
        ) : null
      }
    >
      {(workspace) => (
        <>
          <Text variant="description" c="dimmed" size="sm">
            {t(($) => $.settings.results.description)}
          </Text>
          <QueryBoundary
            fallback={<TableSkeleton />}
            errorTitle={t(($) => $.settings.results.loadError)}
          >
            <ResultsList workspace={workspace} />
          </QueryBoundary>
          {/* The Add dialog, at an address of its own (ADR 0348). */}
          <Outlet />
        </>
      )}
    </SettingsFrame>
  )
}

function ResultsList({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const workspaceId = workspace.id
  const { data } = useSiteWorkspaceResultsListSuspense(workspaceId, {
    query: { refetchInterval: (query) => whileCounting(query.state.data?.items) },
  })
  const manage = can(workspace, 'results:manage')
  const labelOf = useEventActionLabel()
  const feedback = useMutationFeedback()
  const [openedId, setOpenedId] = useState<string | null>(null)
  const reorder = useSiteWorkspaceResultsReorder({
    mutation: {
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.results.reorderError),
        ),
    },
  })
  const remove = useSiteWorkspaceResultsDelete({
    mutation: {
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.results.removeError),
        ),
    },
  })
  const confirmRemove = useDeleteResource({
    title: t(($) => $.settings.results.removeTitle),
    consequence: t(($) => $.settings.results.removeConsequence),
    confirmLabel: t(($) => $.settings.results.remove),
    remove: (resultId) => remove.mutate({ workspaceId, resultId }),
  })

  const results = data.items
  const full = results.length >= MAX_RESULTS
  const opened = results.find((result) => result.id === openedId)
  const move = (from: number, by: -1 | 1) => {
    const ids = results.map((result) => result.id)
    const [moved] = ids.splice(from, 1)
    if (moved !== undefined) {
      ids.splice(from + by, 0, moved)
      reorder.mutate({ workspaceId, data: { ids } })
    }
  }
  return (
    <Stack>
      <DataTable
        searchPlaceholder={t(($) => $.table.searchName)}
        refreshQueryKey={getSiteWorkspaceResultsListQueryOptions(workspaceId).queryKey}
        rowClick={{ open: (result) => setOpenedId(result.id) }}
        data={results}
        getRowId={(result) => result.id}
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.settings.results.nameLabel),
            cell: ({ row: { original: result } }) => (
              <>
                <RowButton onClick={() => setOpenedId(result.id)}>{result.name}</RowButton>
                <StillCounting counting={result.counting} />
              </>
            ),
          },
          {
            id: 'event',
            header: t(($) => $.settings.results.eventLabel),
            cell: ({ row: { original: result } }) => labelOf(result.matcher.selection.action),
          },
          ...(manage
            ? [
                {
                  id: 'actions',
                  header: t(($) => $.table.actions),
                  meta: { type: 'actions' as const },
                  // The row's index is its place in the list, whatever the search shows.
                  cell: ({
                    row: { index, original: result },
                  }: {
                    row: { index: number; original: SiteWorkspaceResultResource }
                  }) => (
                    <RowActionsMenu>
                      <Menu.Item
                        leftSection={<Icon icon={IconPencil} />}
                        onClick={() => setOpenedId(result.id)}
                      >
                        {t(($) => $.actions.edit)}
                      </Menu.Item>
                      <Menu.Item
                        leftSection={<Icon icon={IconArrowUp} />}
                        disabled={index === 0 || reorder.isPending}
                        onClick={() => move(index, -1)}
                      >
                        {t(($) => $.settings.results.moveUp)}
                      </Menu.Item>
                      <Menu.Item
                        leftSection={<Icon icon={IconArrowDown} />}
                        disabled={index === results.length - 1 || reorder.isPending}
                        onClick={() => move(index, 1)}
                      >
                        {t(($) => $.settings.results.moveDown)}
                      </Menu.Item>
                      <Menu.Divider />
                      <Menu.Item
                        leftSection={<Icon icon={IconTrash} />}
                        onClick={() => confirmRemove(result.id, { name: result.name })}
                      >
                        {t(($) => $.settings.results.remove)}
                      </Menu.Item>
                    </RowActionsMenu>
                  ),
                },
              ]
            : []),
        ]}
        emptyState={
          <EmptyState
            title={t(($) => $.settings.results.emptyTitle)}
            description={t(($) => $.settings.results.empty)}
          >
            {manage ? (
              <EmptyState.Actions>
                <EmptyAddLink
                  label={t(($) => $.settings.results.add)}
                  to={newResultRoute.to}
                  params={{ workspaceId }}
                  search
                />
              </EmptyState.Actions>
            ) : null}
          </EmptyState>
        }
      />
      {manage && full ? (
        <Text size="sm" c="dimmed">
          {t(($) => $.settings.results.full, { count: MAX_RESULTS })}
        </Text>
      ) : null}
      {manage && !full ? <Suggestions workspaceId={workspaceId} /> : null}
      {opened ? (
        <OpenedResult
          key={opened.id}
          workspaceId={workspaceId}
          result={opened}
          manage={manage}
          onClose={() => setOpenedId(null)}
        />
      ) : null}
    </Stack>
  )
}

// The goals of the Workspace's Automations that are not in the list yet. One fills the new Result's
// form and saves nothing.
function Suggestions({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data } = useSiteWorkspaceResultsSuggestionsSuspense(workspaceId)
  const labelOf = useEventActionLabel()
  if (data.items.length === 0) {
    return null
  }
  return (
    <Stack gap="xs" align="flex-start">
      <Text size="sm">{t(($) => $.settings.results.suggestions)}</Text>
      <Group gap="xs">
        {data.items.map((matcher) => (
          <ButtonLink
            key={JSON.stringify(matcher)}
            to={newResultRoute.to}
            params={{ workspaceId }}
            search
            state={{ resultSuggestion: matcher }}
            resetScroll={false}
            variant="default"
          >
            {labelOf(matcher.selection.action)}
          </ButtonLink>
        ))}
      </Group>
    </Stack>
  )
}

// A Result opened from the list: its form for who may change it, and read only for the others.
function OpenedResult({
  workspaceId,
  result,
  manage,
  onClose,
}: {
  workspaceId: string
  result: SiteWorkspaceResultResource
  manage: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  const update = useSiteWorkspaceResultsUpdate()
  return (
    <Modal
      opened
      size="lg"
      title={manage ? t(($) => $.settings.results.editTitle) : result.name}
      // Nothing closes the dialog while the write is pending.
      onClose={() => {
        if (!update.isPending) {
          onClose()
        }
      }}
    >
      <ResultForm
        name={result.name}
        matcher={matcherDraft(result.matcher)}
        counted
        pending={update.isPending}
        onCancel={onClose}
        {...(manage && {
          save: async (data) => {
            await update.mutateAsync(
              { workspaceId, resultId: result.id, data },
              { onSuccess: onClose },
            )
          },
        })}
      />
      {manage ? null : (
        <Button variant="default" mt="md" onClick={onClose}>
          {t(($) => $.actions.close)}
        </Button>
      )}
    </Modal>
  )
}
