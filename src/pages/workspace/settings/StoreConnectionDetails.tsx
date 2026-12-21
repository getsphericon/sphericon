import { Alert, Button, Code, Group, List, Modal, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { ProviderCapability, ProviderSetup } from '../../../generated/site-orval/models.ts'
import type {
  ConnectionDetails,
  SiteWorkspaceResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsGetSuspenseQueryOptions,
  useSiteConnectionsPutOrderSubscription,
  useSiteConnectionsDeleteOrderSubscription,
  useSiteConnectionsCreateOAuthAttempt,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { can } from '../../../utils/permissions.ts'
import { rememberStoreOAuth } from '../../../utils/storeOAuth.ts'
import { ConnectionActions } from './ConnectionActions.tsx'
import { CustomerImport } from './CustomerImport.tsx'
import { OrderImport } from './OrderImport.tsx'
import { StoreOrderEvents } from './StoreOrderEvents.tsx'
import { StoreOrderStatus } from './StoreOrderStatus.tsx'
import { capabilityUnavailable, useConnectionCheck } from './useAccountAccess.ts'

interface StoreConnectionDetailsProps {
  workspace: SiteWorkspaceResource
  connectionId: string
  provider: SiteProviderCatalogEntry
  onDelete: () => void
}

export function StoreConnectionDetails(props: StoreConnectionDetailsProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.connections.loadError)}
    >
      <StoreDetails key={props.connectionId} {...props} />
    </QueryBoundary>
  )
}

function StoreDetails({
  workspace,
  connectionId,
  provider,
  onDelete,
}: StoreConnectionDetailsProps) {
  const { t } = useTranslation()
  const workspaceId = workspace.id
  const check = useConnectionCheck(workspaceId, connectionId)
  const report = check.isError ? undefined : check.data
  const { data: store } = useSuspenseQuery(
    getSiteConnectionsGetSuspenseQueryOptions(workspaceId, connectionId),
  )
  if (store.providerId !== provider.providerId) {
    return <Alert>{t(($) => $.settings.store.connectionNotFound)}</Alert>
  }
  const oauth = provider.setup === ProviderSetup.oauth
  const canManage = can(workspace, 'integrations:manage')
  return (
    <Stack gap="xl">
      <StoreAuthentication
        store={store}
        provider={provider}
        oauth={oauth || Boolean(store.oauthMetadata)}
      />
      {store.paused && (
        <Alert>
          <Stack gap="xs">
            <Text>{t(($) => $.settings.store.connectionPaused)}</Text>
            {store.waitingOrderEvents > 0 && (
              <Text>
                {t(($) => $.settings.store.waitingOrders, { count: store.waitingOrderEvents })}
              </Text>
            )}
          </Stack>
        </Alert>
      )}
      {canManage && (
        <>
          {provider.capabilities.includes(ProviderCapability.commerceSync) && (
            <StoreSync
              workspaceId={workspaceId}
              store={store}
              canImportCustomers={can(workspace, 'contacts:import')}
              available={oauth && !capabilityUnavailable(report, ProviderCapability.commerceSync)}
            />
          )}
          {provider.capabilities.includes(ProviderCapability.businessEvents) && (
            <StoreEvents
              workspaceId={workspaceId}
              store={store}
              available={oauth}
              activationUnavailable={capabilityUnavailable(
                report,
                ProviderCapability.businessEvents,
              )}
            />
          )}
        </>
      )}
      <StoreSettings
        workspaceId={workspaceId}
        store={store}
        canManage={canManage}
        oauth={oauth}
        onDelete={onDelete}
      />
    </Stack>
  )
}

function StoreAuthentication({
  store,
  provider,
  oauth,
}: {
  store: ConnectionDetails
  provider: SiteProviderCatalogEntry
  oauth: boolean
}) {
  const { t } = useTranslation()
  const metadata = store.oauthMetadata
  return (
    <Stack gap="xs">
      <Title order={2}>{t(($) => $.settings.dataSources.authentication)}</Title>
      {oauth ? (
        <>
          <Text>{t(($) => $.settings.store.oauthMethod)}</Text>
          {metadata && (
            <Text>{t(($) => $.settings.store.oauthAccount, { account: metadata.account })}</Text>
          )}
          {metadata?.hasAuthorization ? (
            <>
              <Text>{t(($) => $.settings.store.oauthSaved)}</Text>
              {metadata.grantedScopes.length > 0 ? (
                <>
                  <Title order={3}>{t(($) => $.settings.store.grantedPermissions)}</Title>
                  <List size="sm">
                    {metadata.grantedScopes.map((scope) => (
                      <List.Item key={scope}>
                        <Code>{scope}</Code>
                      </List.Item>
                    ))}
                  </List>
                </>
              ) : (
                <Text>{t(($) => $.settings.store.noPermissionsReported)}</Text>
              )}
            </>
          ) : (
            <Text>{t(($) => $.settings.store.oauthRequired)}</Text>
          )}
        </>
      ) : (
        <Text>{t(($) => $.settings.store.accountCredentials)}</Text>
      )}
      {provider.capabilities.includes(ProviderCapability.businessEvents) && (
        <Text>
          {t(($) => $.settings.store.orderCallbackVerification, { provider: provider.displayName })}
        </Text>
      )}
    </Stack>
  )
}

function StoreSync({
  workspaceId,
  store,
  canImportCustomers,
  available,
}: {
  workspaceId: string
  store: ConnectionDetails
  canImportCustomers: boolean
  available: boolean
}) {
  const { t } = useTranslation()
  const [mapping, { open, close }] = useDisclosure()
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.store.dataSync)}</Title>
      <Title order={3}>{t(($) => $.settings.orderImport.title)}</Title>
      <OrderImport
        workspaceId={workspaceId}
        connectionId={store.id}
        paused={store.paused || !available}
      />
      {available && !store.paused && canImportCustomers && (
        <Group>
          <Button variant="default" onClick={open}>
            {t(($) => $.settings.customerImport.title)}
          </Button>
        </Group>
      )}
      <Modal opened={mapping} onClose={close} title={t(($) => $.settings.customerImport.title)}>
        <CustomerImport workspaceId={workspaceId} connectionId={store.id} />
      </Modal>
    </Stack>
  )
}

function StoreEvents({
  workspaceId,
  store,
  available,
  activationUnavailable,
}: {
  workspaceId: string
  store: ConnectionDetails
  available: boolean
  activationUnavailable: boolean
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const start = useSiteConnectionsPutOrderSubscription({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connections.liveOrdersError),
        ),
    },
  })
  const stop = useSiteConnectionsDeleteOrderSubscription({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connections.liveOrdersError),
        ),
    },
  })
  const pending = start.isPending || stop.isPending
  const canStart =
    !activationUnavailable &&
    !store.paused &&
    store.oauthMetadata?.hasAuthorization === true &&
    store.orderSubscriptionState !== 'active'
  const canStop = store.orderSubscriptionState !== 'inactive'
  const path = { workspaceId, connectionId: store.id }
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.connectionOAuth.businessEvents)}</Title>
      <StoreOrderStatus state={store.orderSubscriptionState} />
      {available && store.canSetPause && (canStart || canStop) && (
        <Group>
          {canStart && (
            <Button
              variant="default"
              disabled={pending}
              loading={start.isPending}
              onClick={() =>
                start.mutate({ workspaceId: path.workspaceId, connectionId: path.connectionId })
              }
            >
              {t(($) => $.settings.connections.startLiveOrders)}
            </Button>
          )}
          {canStop && (
            <Button
              variant="default"
              disabled={pending}
              loading={stop.isPending}
              onClick={() =>
                stop.mutate({ workspaceId: path.workspaceId, connectionId: path.connectionId })
              }
            >
              {t(($) => $.settings.connections.stopLiveOrders)}
            </Button>
          )}
        </Group>
      )}
      <Title order={3}>{t(($) => $.settings.orderEvents.title)}</Title>
      <StoreOrderEvents workspaceId={workspaceId} connectionId={store.id} canRetry={available} />
    </Stack>
  )
}

function StoreSettings({
  workspaceId,
  store,
  canManage,
  oauth,
  onDelete,
}: {
  workspaceId: string
  store: ConnectionDetails
  canManage: boolean
  oauth: boolean
  onDelete: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const start = useSiteConnectionsCreateOAuthAttempt({
    mutation: {
      onSuccess: ({ authorizationUrl }) => {
        rememberStoreOAuth(workspaceId, authorizationUrl, {
          providerId: store.providerId,
        })
        window.location.assign(authorizationUrl)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connectionOAuth.error),
        ),
    },
  })
  const reauthorize = () =>
    start.mutate({
      workspaceId,
      data: {
        connectionId: store.id,
        providerId: store.providerId,
        name: '',
        account: '',
      },
    })
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.store.settings)}</Title>
      <Group>
        <ConnectionActions
          workspaceId={workspaceId}
          connection={store}
          canManage={canManage}
          accessOnPage={!oauth}
          {...(oauth && { onReauthorize: reauthorize })}
          onDelete={onDelete}
        />
        {canManage && oauth && store.canChangeAuthorization && (
          <Button variant="default" loading={start.isPending} onClick={reauthorize}>
            {t(($) => $.settings.connectionOAuth.reauthorize)}
          </Button>
        )}
      </Group>
    </Stack>
  )
}
