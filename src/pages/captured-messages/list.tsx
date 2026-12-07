import { Badge, Group, Stack, Text } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../components/PagedTable.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { TableToolbarAction } from '../../components/TableRefresh.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import { siteCapturedMessagesDeleteAllMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteCapturedMessageSummary } from '../../generated/site/types.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as capturedMessageRoute } from '../../routes/workspaces/$workspaceId/captured-messages/$messageId/index.tsx'
import { Route as capturedMessagesRoute } from '../../routes/workspaces/$workspaceId/captured-messages/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { capturedMessagesListQuery } from '../../utils/listQueries.ts'

export function CapturedMessagesListPage() {
  const { formatDateTime } = useFormat()
  const listSearch = capturedMessagesRoute.useSearch()
  const { search } = listSearch
  const { t } = useTranslation()
  const { workspaceId } = capturedMessagesRoute.useParams()
  const navigate = capturedMessagesRoute.useNavigate()
  const capturedMessage = (record: SiteCapturedMessageSummary) =>
    linkOptions({ to: capturedMessageRoute.to, params: { workspaceId, messageId: record.id } })
  const textFilter = useTableSearch(
    search,
    t(($) => $.table.searchRecipientSubject),
    (value) =>
      void navigate({
        search: (prev) => ({ ...prev, search: value, page: 1 }),
        replace: true,
      }),
  )
  const confirm = useConfirmation()

  const deleteAll = useResourceMutation({
    mutation: siteCapturedMessagesDeleteAllMutation(),
    successMessage: t(($) => $.capturedMessages.deletedAll),
    errorTitle: t(($) => $.capturedMessages.deleteError),
  })

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void navigate({ search: withPage(next) })}
        options={capturedMessagesListQuery(workspaceId, listSearch)}
        loadErrorTitle={t(($) => $.capturedMessages.loadError)}
        collection={t(($) => $.capturedMessages.title)}
        pageHeader={{
          ...textFilter.header,
          // Deleting every message acts on the table, so it is an icon in its toolbar, not red:
          // a destructive action does not catch the eye. It asks first.
          tableActions: (
            <TableToolbarAction
              label={t(($) => $.capturedMessages.deleteAll)}
              icon={<IconTrash size={16} />}
              loading={deleteAll.isPending}
              onClick={() => {
                confirm({
                  title: t(($) => $.capturedMessages.deleteAllTitle),
                  description: t(($) => $.capturedMessages.deleteAllDescription),
                  confirmLabel: t(($) => $.capturedMessages.deleteAll),
                  destructive: true,
                  onConfirm: () => deleteAll.mutate({ path: { workspaceId } }),
                })
              }}
            />
          ),
          toolbar: (
            <Text c="dimmed" size="sm">
              {t(($) => $.capturedMessages.description)}
            </Text>
          ),
        }}
        empty={search ? textFilter.empty : { title: t(($) => $.capturedMessages.noRecords) }}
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
                  <Badge color="yellow" variant="light">
                    {t(($) => $.capturedMessages.fromUnverified)}
                  </Badge>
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
    </Stack>
  )
}
