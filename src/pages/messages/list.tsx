import { Badge, Group, Stack, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { useTranslation } from 'react-i18next'

import { ChannelIcon } from '../../components/ChannelIcon.tsx'
import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { GridPeriodFilter } from '../../components/DateFilters.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import type { StatusType } from '../../components/StatusIndicator.tsx'
import {
  ChannelStateChannel as zChannelStateChannel,
  MessageDeliveryState as zMessageDeliveryState,
  MessageKind as zMessageKind,
} from '../../generated/site-orval/forms.ts'
import type {
  MessageDeliveryState,
  SiteMessageResource,
} from '../../generated/site-orval/models.ts'
import { getSiteMessagesListQueryOptions } from '../../generated/site-orval/site-messages/site-messages.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as automationReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
import { Route as messagesRoute } from '../../routes/workspaces/$workspaceId/messages/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { messagesListParams } from '../../utils/listParams.ts'

const DELIVERY_STATE_TYPES: Record<MessageDeliveryState, StatusType> = {
  pending: 'pending',
  sent: 'success',
  delivered: 'success',
  skipped: 'stopped',
  failed: 'error',
  bounced: 'error',
  undelivered: 'error',
  unconfirmed: 'warning',
}

// What asked for a message, as the link to the report of its Broadcast or Automation when it has
// one.
function MessageKindCell({
  workspaceId,
  message: { kind, channel, broadcastId, automationId },
}: {
  workspaceId: string
  message: SiteMessageResource
}) {
  const { t } = useTranslation()
  const name = t(($) => $.messages.kind[kind])
  if (broadcastId !== null) {
    return (
      <AnchorLink to={broadcastRoutes[channel].report} params={{ workspaceId, broadcastId }}>
        {name}
      </AnchorLink>
    )
  }
  if (automationId !== null) {
    return (
      <AnchorLink to={automationReportRoute.to} params={{ workspaceId, automationId }}>
        {name}
      </AnchorLink>
    )
  }
  return name
}

// Where a message is in its delivery, with why a skipped one was skipped and the mark of a captured
// one.
function MessageStatus({
  message: { deliveryState, skippedReason, captured },
}: {
  message: SiteMessageResource
}) {
  const { t } = useTranslation()
  return (
    <Group gap="xs">
      <StatusIndicator type={DELIVERY_STATE_TYPES[deliveryState]}>
        {t(($) => $.messages.status[deliveryState])}
      </StatusIndicator>
      {skippedReason === null ? null : (
        <Text size="sm" c="dimmed">
          {t(($) => $.outcomes.skippedReason[skippedReason])}
        </Text>
      )}
      {captured ? (
        <Badge color="gray" variant="outline">
          {t(($) => $.messages.captured)}
        </Badge>
      ) : null}
    </Group>
  )
}

export function MessagesListPage() {
  const { formatDateTime } = useFormat()
  const search = messagesRoute.useSearch()
  const pageNavigate = messagesRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId } = messagesRoute.useParams()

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
          description: 'messages',
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.messages.searchPlaceholder)} />,
          toolbar: (
            <>
              <DataGrid.SelectFilter
                column="kind"
                data={zMessageKind.options.map((value) => ({
                  value,
                  label: t(($) => $.messages.kind[value]),
                }))}
              />
              <DataGrid.SelectFilter
                column="channel"
                data={zChannelStateChannel.options.map((value) => ({
                  value,
                  label: t(($) => $.broadcasts.channels[value]),
                }))}
              />
              <DataGrid.SelectFilter
                column="deliveryState"
                data={zMessageDeliveryState.options.map((value) => ({
                  value,
                  label: t(($) => $.messages.status[value]),
                }))}
              />
              <GridPeriodFilter label={t(($) => $.messages.period)} />
            </>
          ),
        }}
        empty={{ title: t(($) => $.messages.noRecords) }}
        // The period is filtered by, on the column the list shows the time in.
        columnVisibility={{ createdAfter: false, createdBefore: false }}
        columns={[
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
            cell: ({ row: { original: record } }) =>
              record.destination === null ? (
                '-'
              ) : (
                <ContactProfileLink workspaceId={workspaceId} contactId={record.contactId}>
                  {record.destination}
                </ContactProfileLink>
              ),
          },
          {
            accessorKey: 'subject',
            header: t(($) => $.messages.subjectLabel),
            cell: ({ row: { original: record } }) => record.subject ?? '',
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
            cell: ({ row: { original: record } }) => record.error ?? '',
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
        ]}
      />
    </Stack>
  )
}
