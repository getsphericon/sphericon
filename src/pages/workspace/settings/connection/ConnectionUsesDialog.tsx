import { Alert, Button, Group, List, Loader, Modal, Stack, Text } from '@mantine/core'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../../components/QueryBoundary.tsx'
import type {
  SiteConnectionDependencies,
  ConnectionResource,
} from '../../../../generated/site-orval/models.ts'
import { getSiteAdSpendReadingsGetQueryOptions } from '../../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import {
  getSiteConnectionsCatalogSuspenseQueryOptions,
  getSiteConnectionsDependenciesSuspenseQueryOptions,
  useSiteConnectionsDelete,
  useSiteConnectionsPause,
  useSiteConnectionsResume,
  useSiteConnectionsDeleteAuthorization,
} from '../../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteWarehouseFeedsGetQueryOptions } from '../../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.ts'
import { useConfirmation } from '../../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../../hooks/useMutationFeedback.ts'
import { useProviderEntry } from '../../../../hooks/useProviderEntry.ts'
import { catalogEntry, takesWarehouseFeed } from '../../../../utils/catalogEntry.ts'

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
  const standing = useStandingUses(workspaceId, connection)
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
    action === 'revoke' &&
    connection.canChangeAuthorization &&
    !data.topicSubscriptions &&
    !data.adAudiences
  const canSetPause = (action === 'pause' || action === 'resume') && connection.canSetPause
  const write = { review: revoke, pause, resume, revoke }[action]
  if (!standing) {
    return <Loader />
  }

  return (
    <Stack>
      <AffectedUses
        workspaceId={workspaceId}
        connection={connection}
        data={data}
        standing={standing}
        action={action}
      />
      {isRefetchError && <Alert color="red">{t(($) => $.settings.connections.usesError)}</Alert>}
      {action === 'review' && data.deleteBlockedBy === null && canManage && (
        <Button
          disabled={isFetching || isRefetchError}
          loading={remove.isPending}
          onClick={() =>
            confirm({
              title: t(($) => $.settings.connections.remove),
              name: connection.name,
              description:
                data.discardedDeliveries > 0 ? (
                  <>
                    {t(($) => $.settings.connections.deleteDescription)}{' '}
                    {t(($) => $.settings.connections.deleteDiscards, {
                      count: data.discardedDeliveries,
                    })}
                  </>
                ) : (
                  t(($) => $.settings.connections.deleteDescription)
                ),
              onConfirm: () => remove.mutate(path),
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
            disabled={isFetching || isRefetchError}
            loading={write.isPending}
            onClick={() => write.mutate(path)}
          >
            {label}
          </Button>
        </Group>
      )}
    </Stack>
  )
}

// The names of what the app does with the account by itself: a Warehouse feed, a paused one too, and the reading of
// its ad spend. Undefined until they are known, and a failed
// load goes to the QueryBoundary. A Provider the catalog no longer lists may have a reading left.
function useStandingUses(workspaceId: string, connection: ConnectionResource) {
  const { t } = useTranslation()
  const { data: catalog } = useSuspenseQuery(
    getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
  )
  const entry = catalogEntry(catalog, connection.providerId)
  const { data: feed, isLoading: feedLoads } = useQuery({
    ...getSiteWarehouseFeedsGetQueryOptions(workspaceId, connection.id),
    enabled: entry !== undefined && takesWarehouseFeed(entry),
    throwOnError: (_error, query) => query.state.data === undefined,
  })
  const { data: adSpend, isLoading: adSpendLoads } = useQuery({
    ...getSiteAdSpendReadingsGetQueryOptions(workspaceId, connection.id),
    enabled: !entry || Boolean(entry.adSpend),
    throwOnError: (_error, query) => query.state.data === undefined,
  })
  if (feedLoads || adSpendLoads) {
    return undefined
  }
  return [
    feed?.feed && t(($) => $.settings.warehouseFeed.title),
    adSpend?.reading && t(($) => $.settings.adSpendReading.title),
  ].filter((name) => typeof name === 'string')
}

// Every use of the Connection, and what keeps it from being deleted.
function AffectedUses({
  workspaceId,
  connection,
  data,
  standing,
  action,
}: {
  workspaceId: string
  connection: ConnectionResource
  data: SiteConnectionDependencies
  standing: string[]
  action: ConnectionUseAction
}) {
  const { t } = useTranslation()
  const deleteBlocker = {
    managed: t(($) => $.settings.connections.deleteBlockedManaged),
    topicSubscriptions: t(($) => $.settings.connections.deleteBlockedOrders),
    senders: t(($) => $.settings.connections.deleteBlockedSenders),
    adAudiences: t(($) => $.settings.connections.deleteBlockedAdAudiences),
  }
  const entry = useProviderEntry(workspaceId, connection.providerId)
  const storeSync = (entry?.dataSource?.importStreams.length ?? 0) > 0
  const hasDependencies =
    data.senders.length > 0 || data.topicSubscriptions || data.adAudiences || standing.length > 0
  const noUses = t(($) => $.settings.connections.unused)
  return (
    <>
      <Text variant="strong">{connection.name}</Text>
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
          {data.topicSubscriptions && (
            <List.Item>{t(($) => $.settings.connections.useLiveOrders)}</List.Item>
          )}
          {data.adAudiences && (
            <List.Item>{t(($) => $.settings.connections.useAdAudiences)}</List.Item>
          )}
          {standing.map((name) => (
            <List.Item key={name}>{name}</List.Item>
          ))}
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
      {action === 'revoke' && <RevokeBlockers data={data} />}
    </>
  )
}

// What holds the authorization, to be removed before it is revoked.
function RevokeBlockers({ data }: { data: SiteConnectionDependencies }) {
  const { t } = useTranslation()
  return (
    <>
      {data.topicSubscriptions && (
        <Text>{t(($) => $.settings.connectionOAuth.stopOrdersBeforeRevoke)}</Text>
      )}
      {data.adAudiences && (
        <Text>{t(($) => $.settings.connectionOAuth.stopAdAudiencesBeforeRevoke)}</Text>
      )}
    </>
  )
}
