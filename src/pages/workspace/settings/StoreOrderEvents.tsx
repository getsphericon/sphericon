import { Button, EmptyState, Group, Menu } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { CursorTable } from '../../../components/CursorTable.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import {
  getSiteConnectionsListStoreOrderEventsInfiniteQueryOptions,
  useSiteConnectionsAcknowledgeStoreOrderEvent,
  useSiteConnectionsDiscardStoreOrderEvent,
  useSiteConnectionsRetryStoreOrderEvent,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { suspenseInfinite } from '../../../utils/suspenseInfinite.ts'

export function StoreOrderEvents({
  workspaceId,
  connectionId,
  canRetry,
}: {
  workspaceId: string
  connectionId: string
  canRetry: boolean
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()

  const history = suspenseInfinite(
    getSiteConnectionsListStoreOrderEventsInfiniteQueryOptions(workspaceId, connectionId),
  )
  const retry = useSiteConnectionsRetryStoreOrderEvent({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.orderEvents.retryError),
        ),
    },
  })
  const discard = useSiteConnectionsDiscardStoreOrderEvent({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.orderEvents.discardError),
        ),
    },
  })
  const acknowledge = useSiteConnectionsAcknowledgeStoreOrderEvent({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.orderEvents.acknowledgeError),
        ),
    },
  })
  const confirmDiscard = useConfirmation()
  // A discarded delivery is never applied and its order data is deleted: the person is asked first.
  const discardEvent = (eventId: string) =>
    confirmDiscard({
      title: t(($) => $.settings.orderEvents.discardTitle),
      description: t(($) => $.settings.orderEvents.discardDescription),
      confirmLabel: t(($) => $.settings.orderEvents.discard),
      onConfirm: () => discard.mutate({ workspaceId, orderEventId: eventId }),
    })
  const settling = retry.isPending || discard.isPending || acknowledge.isPending
  const errorTitle = t(($) => $.settings.orderEvents.retryHistory)

  return (
    <QueryBoundary fallback={<TableSkeleton />} errorTitle={errorTitle}>
      <CursorTable
        options={{
          queryKey: history.queryKey,
          queryFn: async (context) => {
            const page = await history.queryFn({
              ...context,
              pageParam: context.pageParam,
            })
            return { items: page.items, nextCursor: page.nextBefore ?? null }
          },
        }}
        refetchInterval={(pages) =>
          pages.some((event) => event.outcome === 'pending') ? 5000 : false
        }
        loadMoreLabel={t(($) => $.settings.orderEvents.older)}
        loadErrorTitle={errorTitle}
        getRowId={(event) => event.id}
        rowClick="none"
        search={false}
        emptyState={<EmptyState title={t(($) => $.settings.orderEvents.empty)} />}
        columns={[
          {
            accessorKey: 'receivedAt',
            header: t(($) => $.settings.orderEvents.receivedAt),
            cell: ({ row }) => <RelativeTime value={row.original.receivedAt} />,
          },
          { accessorKey: 'kind', header: t(($) => $.settings.orderEvents.kind) },
          {
            accessorKey: 'outcome',
            header: t(($) => $.settings.orderEvents.outcome),
            cell: ({ row: { original: event } }) =>
              t(($) => $.settings.orderEvents.outcomes[event.outcome]),
          },
          {
            id: 'actions',
            header: '',
            meta: { align: 'end' },
            cell: ({ row: { original: event } }) => {
              if (!canRetry) {
                return null
              }
              if (event.outcome === 'failed') {
                return (
                  <Group gap="xs" justify="flex-end" wrap="nowrap">
                    <Button
                      size="compact-xs"
                      variant="subtle"
                      loading={retry.isPending && retry.variables.orderEventId === event.id}
                      disabled={settling}
                      onClick={() => retry.mutate({ workspaceId, orderEventId: event.id })}
                    >
                      {t(($) => $.settings.orderEvents.retry)}
                    </Button>
                    <RowActionsMenu>
                      <Menu.Item
                        leftSection={<IconTrash size={16} />}
                        disabled={settling}
                        onClick={() => discardEvent(event.id)}
                      >
                        {t(($) => $.settings.orderEvents.discard)}
                      </Menu.Item>
                    </RowActionsMenu>
                  </Group>
                )
              }
              if (event.outcome === 'conflict' && !event.acknowledgedAt) {
                return (
                  <Button
                    size="compact-xs"
                    variant="subtle"
                    loading={
                      acknowledge.isPending && acknowledge.variables.orderEventId === event.id
                    }
                    disabled={settling}
                    onClick={() => acknowledge.mutate({ workspaceId, orderEventId: event.id })}
                  >
                    {t(($) => $.settings.orderEvents.acknowledge)}
                  </Button>
                )
              }
              return null
            },
          },
        ]}
      />
    </QueryBoundary>
  )
}
