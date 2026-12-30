import { Group, Text } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../components/PagedTable.tsx'
import { useMessagesTabs } from '../../components/pageTabSets.ts'
import { RowLink } from '../../components/RowLink.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { TableToolbarAction } from '../../components/TableRefresh.tsx'
import type { SiteCapturedMessageSummary } from '../../generated/site-orval/models.ts'
import {
  useSiteCapturedMessagesDeleteAll,
  getSiteCapturedMessagesListQueryOptions,
} from '../../generated/site-orval/site-captured-messages/site-captured-messages.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as capturedMessageRoute } from '../../routes/workspaces/$workspaceId/captured-messages/$messageId/index.tsx'
import { Route as capturedMessagesRoute } from '../../routes/workspaces/$workspaceId/captured-messages/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { capturedMessagesListParams } from '../../utils/listParams.ts'

export function CapturedMessagesListPage() {
  const actionFeedback = useMutationFeedback()

  const { formatDateTime } = useFormat()
  const listSearch = capturedMessagesRoute.useSearch()
  const { t } = useTranslation()
  const { workspaceId } = capturedMessagesRoute.useParams()
  const navigate = capturedMessagesRoute.useNavigate()
  const capturedMessage = (record: SiteCapturedMessageSummary) =>
    linkOptions({ to: capturedMessageRoute.to, params: { workspaceId, messageId: record.id } })
  const confirm = useConfirmation()

  const deleteAll = useSiteCapturedMessagesDeleteAll({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.capturedMessages.deletedAll)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.capturedMessages.deleteError),
        ),
    },
  })

  const tabs = useMessagesTabs()
  return (
    <PagedTable
      onPageChange={(next) => void navigate({ search: withPage(next) })}
      options={getSiteCapturedMessagesListQueryOptions(
        workspaceId,
        capturedMessagesListParams(listSearch),
      )}
      search={listSearch}
      loadErrorTitle={t(($) => $.capturedMessages.loadError)}
      collection={t(($) => $.capturedMessages.title)}
      pageHeader={{
        tabs,
        description: 'capturedMessages',
        search: <DataGrid.GlobalFilter placeholder={t(($) => $.table.searchRecipientSubject)} />,
      }}
      // Deleting every message acts on the table, so it is a button in its toolbar. It asks first.
      tableActions={
        <TableToolbarAction
          label={t(($) => $.capturedMessages.deleteAll)}
          loading={deleteAll.isPending}
          onClick={() => {
            confirm({
              title: t(($) => $.capturedMessages.deleteAllTitle),
              description: t(($) => $.capturedMessages.deleteAllDescription),
              confirmLabel: t(($) => $.capturedMessages.deleteAll),
              onConfirm: () => deleteAll.mutate({ workspaceId }),
            })
          }}
        />
      }
      empty={{ title: t(($) => $.capturedMessages.noRecords) }}
      rowClick={{ link: capturedMessage }}
      columns={[
        {
          accessorKey: 'recipient',
          header: t(($) => $.capturedMessages.recipient),
          cell: ({ row: { original: record } }) => (
            <RowLink link={capturedMessage(record)}>{record.recipient}</RowLink>
          ),
        },
        {
          accessorKey: 'subject',
          header: t(($) => $.capturedMessages.subject),
          cell: ({ row: { original: record } }) => (
            <Group gap="xs">
              <Text size="sm">{record.subject}</Text>
              {record.fromUnverified ? (
                <StatusIndicator type="warning">
                  {t(($) => $.capturedMessages.fromUnverified)}
                </StatusIndicator>
              ) : null}
            </Group>
          ),
        },
        {
          accessorKey: 'surface',
          header: t(($) => $.capturedMessages.surface),
          cell: ({ row: { original: record } }) =>
            t(($) => $.capturedMessages.surfaces[record.surface]),
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.capturedMessages.capturedAt),
          cell: ({ row: { original: record } }) => formatDateTime(record.createdAt),
        },
      ]}
    />
  )
}
