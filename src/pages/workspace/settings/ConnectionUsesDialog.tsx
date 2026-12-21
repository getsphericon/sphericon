import { Alert, Button, Group, List, Loader, Modal, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ProviderCapability } from '../../../generated/site-orval/models.ts'
import type {
  SiteConnectionDependencies,
  ConnectionResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsDependenciesSuspenseQueryOptions,
  useSiteConnectionsDelete,
  useSiteConnectionsPause,
  useSiteConnectionsResume,
  useSiteConnectionsDeleteAuthorization,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { useProviderEntry } from '../../../hooks/useProviderEntry.ts'

export type ConnectionUseAction = 'review' | 'pause' | 'resume' | 'revoke'

interface ConnectionUsesProps {
  workspaceId: string
  connection: ConnectionResource
  action: ConnectionUseAction
  canManage: boolean
  onClose: () => void
  onDelete?: (() => void) | undefined
}

function useActionLabel(action: ConnectionUseAction) {
  const { t } = useTranslation()
  return {
    review: t(($) => $.settings.connections.reviewUses),
    pause: t(($) => $.settings.connections.pause),
    resume: t(($) => $.settings.connections.resume),
    revoke: t(($) => $.settings.connectionOAuth.revoke),
  }[action]
}

export function ConnectionUsesDialog(props: ConnectionUsesProps) {
  const { t } = useTranslation()
  const title = useActionLabel(props.action)
  return (
    <Modal opened onClose={props.onClose} title={title}>
      <QueryBoundary errorTitle={t(($) => $.settings.connections.usesError)} fallback={<Loader />}>
        <ConnectionUses {...props} />
      </QueryBoundary>
    </Modal>
  )
}

function ConnectionUses({
  workspaceId,
  connection,
  action,
  canManage,
  onClose,
  onDelete,
}: ConnectionUsesProps) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const path = { workspaceId, connectionId: connection.id }
  const { data, isFetching, isRefetchError } = useSuspenseQuery({
    ...getSiteConnectionsDependenciesSuspenseQueryOptions(path.workspaceId, path.connectionId),
    staleTime: 0,
  })
  const label = useActionLabel(action)
  const confirm = useConfirmation()
  const remove = useSiteConnectionsDelete({
    mutation: {
      onSuccess: () => {
        onClose()
        onDelete?.()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connections.deleteError),
        ),
    },
  })
  const pause = useSiteConnectionsPause({
    mutation: {
      onSuccess: onClose,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connections.pauseError),
        ),
    },
  })
  const resume = useSiteConnectionsResume({
    mutation: {
      onSuccess: onClose,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connections.pauseError),
        ),
    },
  })
  const revoke = useSiteConnectionsDeleteAuthorization({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.connectionOAuth.revoked))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connectionOAuth.error),
        ),
    },
  })
  const canRevoke =
    action === 'revoke' && connection.canChangeAuthorization && !data.orderSubscription
  const canSetPause = (action === 'pause' || action === 'resume') && connection.canSetPause

  return (
    <Stack>
      <AffectedUses workspaceId={workspaceId} connection={connection} data={data} action={action} />
      {isRefetchError && <Alert color="red">{t(($) => $.settings.connections.usesError)}</Alert>}
      {action === 'review' && data.deleteBlockedBy === null && canManage && (
        <Button
          disabled={isFetching || isRefetchError}
          loading={remove.isPending}
          onClick={() =>
            confirm({
              description: t(($) => $.settings.connections.deleteDescription),
              onConfirm: () =>
                remove.mutate({ workspaceId: path.workspaceId, connectionId: path.connectionId }),
            })
          }
        >
          {t(($) => $.settings.connections.remove)}
        </Button>
      )}
      {canManage && (canSetPause || canRevoke) && (
        <Group justify="end">
          <Button variant="default" onClick={onClose}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button
            {...(action !== 'resume' && { color: 'red' })}
            disabled={isFetching || isRefetchError}
            loading={pause.isPending || resume.isPending || revoke.isPending}
            onClick={() => {
              if (action === 'revoke') {
                revoke.mutate({ workspaceId: path.workspaceId, connectionId: path.connectionId })
              } else if (action === 'pause') {
                pause.mutate({ workspaceId: path.workspaceId, connectionId: path.connectionId })
              } else {
                resume.mutate({ workspaceId: path.workspaceId, connectionId: path.connectionId })
              }
            }}
          >
            {label}
          </Button>
        </Group>
      )}
    </Stack>
  )
}

function AffectedUses({
  workspaceId,
  connection,
  data,
  action,
}: {
  workspaceId: string
  connection: ConnectionResource
  data: SiteConnectionDependencies
  action: ConnectionUseAction
}) {
  const { t } = useTranslation()
  const deleteBlocker = {
    managed: t(($) => $.settings.connections.deleteBlockedManaged),
    orderSubscription: t(($) => $.settings.connections.deleteBlockedOrders),
    senders: t(($) => $.settings.connections.deleteBlockedSenders),
  }
  const entry = useProviderEntry(workspaceId, connection.providerId)
  const storeSync = entry?.capabilities.includes(ProviderCapability.commerceSync) === true
  const hasDependencies = data.senders.length > 0 || data.orderSubscription
  const noUses = t(($) => $.settings.connections.unused)
  return (
    <>
      <Text fw={500}>{connection.name}</Text>
      {action === 'pause' && <Text>{t(($) => $.settings.connections.pauseDescription)}</Text>}
      {action === 'revoke' && (
        <Text>
          {t(($) => $.settings.connectionOAuth.revokeDescription, {
            provider: entry?.displayName ?? connection.providerId,
          })}
        </Text>
      )}
      {hasDependencies || storeSync ? (
        <List>
          {storeSync && <List.Item>{t(($) => $.settings.connections.useDataSync)}</List.Item>}
          {data.orderSubscription && (
            <List.Item>{t(($) => $.settings.connections.useLiveOrders)}</List.Item>
          )}
          {data.senders.map((sender) => (
            <List.Item key={sender.id}>{sender.name}</List.Item>
          ))}
        </List>
      ) : (
        <Text>{noUses}</Text>
      )}
      {action === 'review' && data.deleteBlockedBy !== null && (
        <Text>{deleteBlocker[data.deleteBlockedBy]}</Text>
      )}
      {action === 'revoke' && data.orderSubscription && (
        <Text>{t(($) => $.settings.connectionOAuth.stopOrdersBeforeRevoke)}</Text>
      )}
    </>
  )
}
