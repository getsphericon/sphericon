import { Alert, Button, Group, List, Loader, Modal, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import {
  siteConnectionsDeleteMutation,
  siteConnectionsDependenciesOptions,
  siteConnectionsRevokeOAuthMutation,
  siteConnectionsSetPauseMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionDependencies,
  ConnectionResource,
} from '../../../generated/site/types.gen.ts'
import { useDeleteResource } from '../../../hooks/useDeleteResource.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'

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
  const { t } = useTranslation()
  const path = { workspaceId, id: connection.id }
  const { data, isFetching, isRefetchError } = useSuspenseQuery({
    ...siteConnectionsDependenciesOptions({ path }),
    staleTime: 0,
  })
  const label = useActionLabel(action)
  const remove = useDeleteResource({
    mutation: siteConnectionsDeleteMutation(),
    workspaceId,
    errorTitle: t(($) => $.settings.connections.deleteError),
    consequence: t(($) => $.settings.connections.deleteDescription),
    onDone: () => {
      onClose()
      onDelete?.()
    },
  })
  const pause = useResourceMutation({
    mutation: siteConnectionsSetPauseMutation(),
    errorTitle: t(($) => $.settings.connections.pauseError),
    onDone: onClose,
  })
  const revoke = useResourceMutation({
    mutation: siteConnectionsRevokeOAuthMutation(),
    successMessage: t(($) => $.settings.connectionOAuth.revoked),
    errorTitle: t(($) => $.settings.connectionOAuth.error),
    onDone: onClose,
  })
  const hasDependencies = data.senders.length > 0 || data.orderSubscription
  const canRevoke =
    action === 'revoke' && connection.canChangeAuthorization && !data.orderSubscription
  const canSetPause = (action === 'pause' || action === 'resume') && connection.canSetPause

  return (
    <Stack>
      <AffectedUses connection={connection} data={data} action={action} />
      {isRefetchError && <Alert color="red">{t(($) => $.settings.connections.usesError)}</Alert>}
      {action === 'review' && !hasDependencies && canManage && connection.canDelete && (
        <Button disabled={isFetching || isRefetchError} onClick={() => remove(connection.id)}>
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
            loading={pause.isPending || revoke.isPending}
            onClick={() => {
              if (action === 'revoke') {
                revoke.mutate({ path })
              } else {
                pause.mutate({ path, body: { paused: action === 'pause' } })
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
  connection,
  data,
  action,
}: {
  connection: ConnectionResource
  data: ConnectionDependencies
  action: ConnectionUseAction
}) {
  const { t } = useTranslation()
  const storeSync = connection.providerId === 'shopify'
  const hasDependencies = data.senders.length > 0 || data.orderSubscription
  return (
    <>
      <Text fw={500}>{connection.name}</Text>
      {connection.lastOrderConflictAt && (
        <Alert title={t(($) => $.settings.connections.lastOrderConflict)}>
          <RelativeTime value={connection.lastOrderConflictAt} />
        </Alert>
      )}
      {action === 'pause' && <Text>{t(($) => $.settings.connections.pauseDescription)}</Text>}
      {action === 'revoke' && <Text>{t(($) => $.settings.connectionOAuth.revokeDescription)}</Text>}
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
        <Text>{t(($) => $.settings.connections.unused)}</Text>
      )}
      {action === 'review' && hasDependencies && (
        <Text>{t(($) => $.settings.connections.removeUsesFirst)}</Text>
      )}
      {action === 'revoke' && data.orderSubscription && (
        <Text>{t(($) => $.settings.connectionOAuth.stopOrdersBeforeRevoke)}</Text>
      )}
    </>
  )
}
