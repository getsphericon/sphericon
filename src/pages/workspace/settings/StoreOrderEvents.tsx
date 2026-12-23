import { Button, Group, List, Menu, Stack, Text } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useNavigate, useSearch } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../../components/Icon.tsx'
import { PagedTable } from '../../../components/PagedTable.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import {
  getSiteConnectionsListStoreOrderEventsQueryOptions,
  useSiteConnectionsAcknowledgeStoreOrderEvent,
  useSiteConnectionsDiscardStoreOrderEvent,
  useSiteConnectionsRetryStoreOrderEvent,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { withPage } from '../../../searchSchemas.ts'
import { storeOrderEventsListParams } from '../../../utils/listParams.ts'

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
  // The page is the page of the route the connection's modal is open on (ADR 0342); both routes
  // that open it validate it, and it is 1 when absent.
  const { page = 1 } = useSearch({ strict: false })
  const navigate = useNavigate()

  const { t } = useTranslation()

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
  // Discard removes the normalized data and ends processing for the unfinished operations.
  const discardEvent = (eventId: string) =>
    confirmDiscard({
      title: t(($) => $.settings.orderEvents.discardTitle),
      description: t(($) => $.settings.orderEvents.discardDescription),
      confirmLabel: t(($) => $.settings.orderEvents.discard),
      onConfirm: () => discard.mutate({ workspaceId, orderEventId: eventId }),
    })
  const settling = retry.isPending || discard.isPending || acknowledge.isPending
  const errorTitle = t(($) => $.settings.orderEvents.retryHistory)

  const options = getSiteConnectionsListStoreOrderEventsQueryOptions(
    workspaceId,
    connectionId,
    storeOrderEventsListParams(page),
  )

  return (
    <PagedTable
      onPageChange={(next) => void navigate({ to: '.', search: withPage(next) })}
      // A delivery still waiting for processing settles on its own: the page is read again until it has.
      options={{
        ...options,
        refetchInterval: (query) =>
          query.state.data?.items.some((event) => event.outcome === 'pending') ? 5000 : false,
      }}
      loadErrorTitle={errorTitle}
      collection={t(($) => $.settings.orderEvents.title)}
      empty={{ title: t(($) => $.settings.orderEvents.empty) }}
      rowClick="none"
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
          cell: ({ row: { original: event } }) => (
            <Stack gap="xs">
              <Text size="sm">{t(($) => $.settings.orderEvents.outcomes[event.outcome])}</Text>
              {event.operations !== undefined && event.operations.length > 0 && (
                <List type="ordered" size="sm">
                  {event.operations.map(({ kind, outcome, reason, propertiesAsOf }, position) => (
                    // oxlint-disable-next-line react/no-array-index-key -- the original delivery position identifies the operation across retries
                    <List.Item key={position}>
                      {t(($) => $.settings.orderEvents.operation, {
                        kind: t(($) => $.settings.orderEvents.operationKinds[kind]),
                        outcome: t(($) => $.settings.orderEvents.operationOutcomes[outcome]),
                      })}
                      {reason === 'not_found' && (
                        <Text size="xs">{t(($) => $.settings.orderEvents.objectNotFound)}</Text>
                      )}
                      {reason === 'access_denied' && (
                        <Text size="xs">{t(($) => $.settings.orderEvents.objectAccessDenied)}</Text>
                      )}
                      {propertiesAsOf && (
                        <Text size="xs">
                          {t(($) => $.settings.orderEvents.propertiesAsOf)}{' '}
                          <RelativeTime value={propertiesAsOf} />
                        </Text>
                      )}
                    </List.Item>
                  ))}
                </List>
              )}
            </Stack>
          ),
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
                    size="compact-sm"
                    variant="subtle"
                    loading={retry.isPending && retry.variables.orderEventId === event.id}
                    disabled={settling}
                    onClick={() => retry.mutate({ workspaceId, orderEventId: event.id })}
                  >
                    {t(($) => $.settings.orderEvents.retry)}
                  </Button>
                  <RowActionsMenu>
                    <Menu.Item
                      leftSection={<Icon icon={IconTrash} />}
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
                  size="compact-sm"
                  variant="subtle"
                  loading={acknowledge.isPending && acknowledge.variables.orderEventId === event.id}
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
  )
}
