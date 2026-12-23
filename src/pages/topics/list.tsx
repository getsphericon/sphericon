import { Group, Menu, Stack } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { IconArchive, IconArchiveOff, IconPencil } from '@tabler/icons-react'
import { Outlet } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink, EmptyAddLink } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowButton } from '../../components/RowLink.tsx'
import type { SiteTopicResource } from '../../generated/site-orval/models.ts'
import {
  getSiteTopicsListQueryOptions,
  useSiteTopicsArchive,
  useSiteTopicsUnarchive,
} from '../../generated/site-orval/site-topics/site-topics.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as automationsReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
import {
  Route as topicsRoute,
  topicListParams,
} from '../../routes/workspaces/$workspaceId/topics.tsx'
import { Route as newTopicRoute } from '../../routes/workspaces/$workspaceId/topics/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { TopicModal } from './TopicModal.tsx'

// The Topics of the Workspace (ADR 0276): created and renamed in a modal (the new one at an address
// of its own, ADR 0348), archived and restored from a row, never deleted. An archived Topic is
// read-only until it is restored (ADR 0100).
export function TopicsListPage() {
  const { t } = useTranslation()
  const { workspaceId } = topicsRoute.useParams()
  const listSearch = topicsRoute.useSearch()
  const routeNavigate = topicsRoute.useNavigate()
  const [editing, setEditing] = useState<SiteTopicResource | null>(null)

  const feedback = useMutationFeedback()
  const archiveTopic = useSiteTopicsArchive({
    mutation: {
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.alerts.topicArchiveErrorTitle),
        ),
    },
  })
  const restoreTopic = useSiteTopicsUnarchive({
    mutation: {
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.alerts.topicRestoreErrorTitle),
        ),
    },
  })

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void routeNavigate({ search: withPage(next) })}
        options={getSiteTopicsListQueryOptions(workspaceId, topicListParams(listSearch))}
        search={listSearch}
        loadErrorTitle={t(($) => $.alerts.topicLoadErrorTitle)}
        collection={t(($) => $.nav.topics)}
        pageHeader={{
          description: {
            text: t(($) => $.topics.description),
            docs: { id: 'guide-deliverability', label: t(($) => $.topics.guide) },
          },
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.table.searchName)} />,
          add: (
            <AddButtonLink
              label={t(($) => $.topics.addTopic)}
              to={newTopicRoute.to}
              params={{ workspaceId }}
              search
            />
          ),
          toolbar: <DataGrid.ToggleFilter column="archived" />,
        }}
        empty={{
          title: t(($) => $.topics.noRecords),
          description: t(($) => $.topics.emptyState),
          action: (
            <EmptyAddLink
              label={t(($) => $.topics.addTopic)}
              to={newTopicRoute.to}
              params={{ workspaceId }}
              search
            />
          ),
        }}
        columnVisibility={{ archived: false }}
        // A kept Topic opens its rename; an archived one has nothing to open until it is restored.
        rowClick={{
          open: (record) => {
            if (!record.archivedAt) {
              setEditing(record)
            }
          },
        }}
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.topics.nameLabel),
            cell: ({ row: { original: record } }) =>
              record.archivedAt ? (
                record.name
              ) : (
                <RowButton onClick={() => setEditing(record)}>{record.name}</RowButton>
              ),
          },
          {
            // The Automations that belong to the Topic (ADR 0276): the page of the Topic, since a
            // Topic has none of its own.
            id: 'automations',
            header: t(($) => $.topics.automations),
            enableSorting: false,
            cell: ({ row: { original: record } }) =>
              record.automations.length === 0 ? (
                '-'
              ) : (
                <Group gap="xs">
                  {record.automations.map((automation) => (
                    <AnchorLink
                      key={automation.id}
                      to={automationsReportRoute.to}
                      params={{ workspaceId, automationId: automation.id }}
                      size="sm"
                    >
                      {automation.name}
                    </AnchorLink>
                  ))}
                </Group>
              ),
          },
          {
            // The Broadcasts that belong to the Topic (ADR 0276), each on its Channel's report.
            id: 'broadcasts',
            header: t(($) => $.topics.broadcasts),
            enableSorting: false,
            cell: ({ row: { original: record } }) =>
              record.broadcasts.length === 0 ? (
                '-'
              ) : (
                <Group gap="xs">
                  {record.broadcasts.map((broadcast) => (
                    <AnchorLink
                      key={broadcast.id}
                      to={broadcastRoutes[broadcast.channel].report}
                      params={{ workspaceId, broadcastId: broadcast.id }}
                      size="sm"
                    >
                      {broadcast.name}
                    </AnchorLink>
                  ))}
                </Group>
              ),
          },
          {
            accessorKey: 'updatedAt',
            header: t(($) => $.table.updated),
            cell: ({ row: { original: record } }) => <RelativeTime value={record.updatedAt} />,
          },
          {
            // Filters by, not shown: the grid's toggle chip lists the archived Topics instead of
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
              <RowActionsMenu>
                {record.archivedAt ? (
                  <Menu.Item
                    leftSection={<Icon icon={IconArchiveOff} />}
                    onClick={() => restoreTopic.mutate({ workspaceId, topicId: record.id })}
                  >
                    {t(($) => $.actions.unarchive)}
                  </Menu.Item>
                ) : (
                  <>
                    <Menu.Item
                      leftSection={<Icon icon={IconPencil} />}
                      onClick={() => setEditing(record)}
                    >
                      {t(($) => $.topics.rename)}
                    </Menu.Item>
                    <Menu.Item
                      leftSection={<Icon icon={IconArchive} />}
                      onClick={() => archiveTopic.mutate({ workspaceId, topicId: record.id })}
                    >
                      {t(($) => $.actions.archive)}
                    </Menu.Item>
                  </>
                )}
              </RowActionsMenu>
            ),
          },
        ]}
      />
      {editing !== null && (
        <TopicModal key={editing.id} topic={editing} onClose={() => setEditing(null)} />
      )}
      <Outlet />
    </Stack>
  )
}
