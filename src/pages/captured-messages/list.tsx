import { Badge, Group, Stack, Text } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../components/PagedTable.tsx'
import { TableToolbarAction } from '../../components/TableRefresh.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import {
  siteCapturedMessagesDeleteAllMutation,
  siteCapturedMessagesListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteCapturedMessageSummary } from '../../generated/site/types.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as capturedMessageRoute } from '../../routes/workspaces/$workspaceId/captured-messages/$messageId/index.tsx'
import { Route as capturedMessagesRoute } from '../../routes/workspaces/$workspaceId/captured-messages/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import type { FieldColumn } from '../../utils/tableColumns.ts'

export function CapturedMessagesListPage() {
  const { formatDateTime } = useFormat()
  const listSearch = capturedMessagesRoute.useSearch()
  const { search } = listSearch
  const { t } = useTranslation()
  const { workspaceId } = capturedMessagesRoute.useParams()
  const navigate = capturedMessagesRoute.useNavigate()
  const textFilter = useTableSearch(
    search,
    t(($) => $.table.searchRecipientSubject),
    (value) =>
      void navigate({
        search: (prev) => ({ ...prev, search: value, page: undefined }),
        replace: true,
        viewTransition: false,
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
        search={listSearch}
        onPageChange={(next) => void navigate({ search: withPage(next), viewTransition: false })}
        pageSize={20}
        options={(shown, query) =>
          siteCapturedMessagesListOptions({
            path: { workspaceId },
            query: { ...query, ...(shown.search && { search: shown.search }) },
          })
        }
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
        empty={(shown) =>
          shown.search ? textFilter.empty : { title: t(($) => $.capturedMessages.noRecords) }
        }
        onRowClick={(record) =>
          void navigate({
            to: capturedMessageRoute.to,
            params: { workspaceId, messageId: record.id },
          })
        }
        columns={[
          {
            accessor: 'recipient',
            title: t(($) => $.capturedMessages.recipient),
          } satisfies FieldColumn<SiteCapturedMessageSummary>,
          {
            accessor: 'subject',
            title: t(($) => $.capturedMessages.subject),
            render: (record) => (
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
            accessor: 'surface',
            title: t(($) => $.capturedMessages.surface),
            render: (record) => t(($) => $.capturedMessages.surfaces[record.surface]),
          },
          {
            accessor: 'createdAt',
            title: t(($) => $.capturedMessages.capturedAt),
            render: (record) => formatDateTime(record.createdAt),
          },
        ]}
      />
    </Stack>
  )
}
