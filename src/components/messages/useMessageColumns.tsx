import { selectFilterFn } from '@mantine/data-grid'
import type { DataGridColumnDef } from '@mantine/data-grid'
import { useTranslation } from 'react-i18next'

import type { SiteMessageResource } from '../../generated/site-orval/models.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { ChannelIcon } from '../ChannelIcon.tsx'
import { ContactProfileLink } from '../ContactProfileLink.tsx'
import { MessageKindCell, MessageStatus } from './MessageCells.tsx'

// The period is filtered by, on the column the list shows the time in.
export const HIDDEN_MESSAGE_COLUMNS = { createdAfter: false, createdBefore: false }

// The columns of a list of messages: the Messages page's and a Contact's.
export function useMessageColumns(workspaceId: string): DataGridColumnDef<SiteMessageResource>[] {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  return [
    {
      accessorKey: 'kind',
      header: t(($) => $.messages.kindLabel),
      filterFn: selectFilterFn,
      cell: ({ row: { original: record } }) => (
        <MessageKindCell workspaceId={workspaceId} message={record} />
      ),
    },
    {
      accessorKey: 'destination',
      header: t(($) => $.messages.destinationLabel),
      cell: ({ row: { original: record } }) => (
        <ContactProfileLink workspaceId={workspaceId} contactId={record.contactId}>
          {record.destination ?? '-'}
        </ContactProfileLink>
      ),
    },
    {
      accessorKey: 'subject',
      header: t(($) => $.messages.subjectLabel),
      cell: ({ row: { original: record } }) => record.subject ?? '-',
    },
    {
      accessorKey: 'channel',
      header: t(($) => $.messages.channelLabel),
      size: 100,
      filterFn: selectFilterFn,
      cell: ({ row: { original: record } }) => <ChannelIcon channel={record.channel} />,
    },
    {
      accessorKey: 'deliveryState',
      header: t(($) => $.messages.statusLabel),
      filterFn: selectFilterFn,
      cell: ({ row: { original: record } }) => <MessageStatus message={record} />,
    },
    {
      accessorKey: 'error',
      header: t(($) => $.messages.errorLabel),
      cell: ({ row: { original: record } }) => record.error ?? '-',
    },
    {
      accessorKey: 'createdAt',
      header: t(($) => $.messages.sentAtLabel),
      cell: ({ row: { original: record } }) => formatDateTime(record.createdAt),
    },
    {
      id: 'createdAfter',
      accessorFn: () => undefined,
      header: t(($) => $.messages.period),
      filterFn: selectFilterFn,
    },
    {
      id: 'createdBefore',
      accessorFn: () => undefined,
      header: t(($) => $.messages.period),
      filterFn: selectFilterFn,
    },
  ]
}
