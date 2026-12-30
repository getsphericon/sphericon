import { Stack } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { useTranslation } from 'react-i18next'

import { MessageFilters } from '../../components/messages/MessageFilters.tsx'
import {
  HIDDEN_MESSAGE_COLUMNS,
  useMessageColumns,
} from '../../components/messages/useMessageColumns.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { useMessagesTabs } from '../../components/pageTabSets.ts'
import { getSiteMessagesListQueryOptions } from '../../generated/site-orval/site-messages/site-messages.ts'
import { Route as messagesRoute } from '../../routes/workspaces/$workspaceId/messages/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { messagesListParams } from '../../utils/listParams.ts'

export function MessagesListPage() {
  const search = messagesRoute.useSearch()
  const pageNavigate = messagesRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId } = messagesRoute.useParams()
  const columns = useMessageColumns(workspaceId)

  const tabs = useMessagesTabs()
  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={getSiteMessagesListQueryOptions(workspaceId, messagesListParams(search))}
        rowClick={{ link: (record) => contactProfile(workspaceId, record.contactId) }}
        search={search}
        loadErrorTitle={t(($) => $.alerts.messagesLoadErrorTitle)}
        collection={t(($) => $.messages.title)}
        pageHeader={{
          tabs,
          description: 'messages',
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.messages.searchPlaceholder)} />,
          toolbar: <MessageFilters />,
        }}
        empty={{ title: t(($) => $.messages.noRecords) }}
        columnVisibility={HIDDEN_MESSAGE_COLUMNS}
        columns={columns}
      />
    </Stack>
  )
}
