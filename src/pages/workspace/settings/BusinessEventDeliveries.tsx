import { Button, Group, List, Menu, Stack, Text } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../../components/Icon.tsx'
import { PagedTable } from '../../../components/PagedTable.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import {
  getSiteConnectionsListBusinessEventDeliveriesQueryOptions,
  useSiteConnectionsAcknowledgeBusinessEventDelivery,
  useSiteConnectionsDiscardBusinessEventDelivery,
  useSiteConnectionsRetryBusinessEventDelivery,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as connectionRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/connections/$connectionId.tsx'
import { withPage } from '../../../searchSchemas.ts'
import { businessEventDeliveriesListParams } from '../../../utils/listParams.ts'

export function BusinessEventDeliveries({
  workspaceId,
  connectionId,
  canRetry,
}: {
  workspaceId: string
  connectionId: string
  canRetry: boolean
}) {
  const actionFeedback = useMutationFeedback()
  // The page of the deliveries is in the address of the Connection's dialog (ADR 0342).
  const { page } = connectionRoute.useSearch()
  const navigate = connectionRoute.useNavigate()

  const { t } = useTranslation()

  const retry = useSiteConnectionsRetryBusinessEventDelivery({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventDeliveries.retryError),
        ),
    },
  })
  const discard = useSiteConnectionsDiscardBusinessEventDelivery({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventDeliveries.discardError),
        ),
    },
  })
  const acknowledge = useSiteConnectionsAcknowledgeBusinessEventDelivery({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventDeliveries.acknowledgeError),
        ),
    },
  })
  const confirmDiscard = useConfirmation()
  // Discard removes the normalized data and ends processing for the unfinished operations.
  const discardEvent = (event: { id: string; kind: string; receivedAt: string }) =>
    confirmDiscard({
      title: t(($) => $.settings.eventDeliveries.discardTitle),
      // A delivery has no name: it is named by the kind and the time its row shows.
      name: (
        <>
          {`${event.kind} · `}
          <RelativeTime value={event.receivedAt} />
        </>
      ),
      description: t(($) => $.settings.eventDeliveries.discardDescription),
      confirmLabel: t(($) => $.settings.eventDeliveries.discard),
      onConfirm: () => discard.mutate({ workspaceId, businessEventDeliveryId: event.id }),
    })
  const settling = retry.isPending || discard.isPending || acknowledge.isPending
  const errorTitle = t(($) => $.settings.eventDeliveries.retryHistory)

  const options = getSiteConnectionsListBusinessEventDeliveriesQueryOptions(
    workspaceId,
    connectionId,
    businessEventDeliveriesListParams(page),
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
      collection={t(($) => $.settings.eventDeliveries.title)}
      empty={{ title: t(($) => $.settings.eventDeliveries.empty) }}
      rowClick="none"
      columns={[
        {
          accessorKey: 'receivedAt',
          header: t(($) => $.settings.eventDeliveries.receivedAt),
          cell: ({ row }) => <RelativeTime value={row.original.receivedAt} />,
        },
        { accessorKey: 'kind', header: t(($) => $.settings.eventDeliveries.kind) },
        {
          accessorKey: 'outcome',
          header: t(($) => $.settings.eventDeliveries.outcome),
          cell: ({ row: { original: event } }) => (
            <Stack gap="xs">
              <Text size="sm">{t(($) => $.settings.eventDeliveries.outcomes[event.outcome])}</Text>
              {event.operations !== undefined && event.operations.length > 0 && (
                <List type="ordered" size="sm">
                  {event.operations.map(
                    ({ kind, outcome, reason, propertiesAsOf, leftOut }, position) => (
                      // oxlint-disable-next-line react/no-array-index-key -- the original delivery position identifies the operation across retries
                      <List.Item key={position}>
                        {t(($) => $.settings.eventDeliveries.operation, {
                          kind: t(($) => $.settings.eventDeliveries.operationKinds[kind]),
                          outcome: t(($) => $.settings.eventDeliveries.operationOutcomes[outcome]),
                        })}
                        {leftOut && (
                          <Text size="xs">
                            {t(($) => $.settings.eventDeliveries.leftOut, {
                              names: leftOut.map((name) => t(($) => $.table[name])).join(', '),
                            })}
                          </Text>
                        )}
                        {reason === 'not_found' && (
                          <Text size="xs">
                            {t(($) => $.settings.eventDeliveries.objectNotFound)}
                          </Text>
                        )}
                        {reason === 'access_denied' && (
                          <Text size="xs">
                            {t(($) => $.settings.eventDeliveries.objectAccessDenied)}
                          </Text>
                        )}
                        {propertiesAsOf && (
                          <Text size="xs">
                            {t(($) => $.settings.eventDeliveries.propertiesAsOf)}{' '}
                            <RelativeTime value={propertiesAsOf} />
                          </Text>
                        )}
                      </List.Item>
                    ),
                  )}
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
                    loading={
                      retry.isPending && retry.variables.businessEventDeliveryId === event.id
                    }
                    disabled={settling}
                    onClick={() => retry.mutate({ workspaceId, businessEventDeliveryId: event.id })}
                  >
                    {t(($) => $.settings.eventDeliveries.retry)}
                  </Button>
                  <RowActionsMenu>
                    <Menu.Item
                      leftSection={<Icon icon={IconTrash} />}
                      disabled={settling}
                      onClick={() => discardEvent(event)}
                    >
                      {t(($) => $.settings.eventDeliveries.discard)}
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
                  loading={
                    acknowledge.isPending &&
                    acknowledge.variables.businessEventDeliveryId === event.id
                  }
                  disabled={settling}
                  onClick={() =>
                    acknowledge.mutate({ workspaceId, businessEventDeliveryId: event.id })
                  }
                >
                  {t(($) => $.settings.eventDeliveries.acknowledge)}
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
