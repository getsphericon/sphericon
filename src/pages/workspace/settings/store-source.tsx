import { Alert, Button, Code, Group, List, Modal, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsGetOptions,
  siteConnectionsSetOrderSubscriptionMutation,
  siteConnectionsStartOAuthMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { ProviderCapability, ProviderSetup } from '../../../generated/site/types.gen.ts'
import type {
  ConnectionDetails,
  ConnectionResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/data-sources/stores/$connectionId.tsx'
import { can } from '../../../utils/permissions.ts'
import { rememberStoreOAuth } from '../../../utils/storeOAuth.ts'
import { isStoreProvider } from '../../../utils/storeProvider.ts'
import { ConnectionActions } from './ConnectionActions.tsx'
import { CustomerImport } from './CustomerImport.tsx'
import { DataSourceLogo } from './DataSourceLogo.tsx'
import { OrderImport } from './OrderImport.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { StoreOrderEvents } from './StoreOrderEvents.tsx'
import { StoreOrderStatus } from './StoreOrderStatus.tsx'

export function StoreSourcePage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.connections.loadError)}
    >
      <StoreSource />
    </QueryBoundary>
  )
}

function StoreSource() {
  const { t } = useTranslation()
  const { workspaceId, connectionId } = Route.useParams()
  const kind = useResourceKind('dataSource')
  const path = { workspaceId }
  const { data: catalog } = useSuspenseQuery(siteConnectionsCatalogOptions({ path }))
  const { data: store } = useSuspenseQuery(
    siteConnectionsGetOptions({ path: { workspaceId, id: connectionId } }),
  )
  const provider = catalog.find(
    (entry) => entry.providerId === store.providerId && isStoreProvider(entry),
  )
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      kind={kind}
      logo={<DataSourceLogo entry={provider} workspaceId={workspaceId} kind="store" />}
      title={store.name}
    >
      {(workspace) => (
        <Stack gap="xl">
          {!provider ? (
            <Alert>{t(($) => $.settings.store.setupUnavailable)}</Alert>
          ) : (
            <>
              <Text>{provider.displayName}</Text>
              <StoreAuthentication
                store={store}
                provider={provider}
                oauth={provider.setup === ProviderSetup.OAUTH}
              />
              {store.paused && <Alert>{t(($) => $.settings.store.connectionPaused)}</Alert>}
              {can(workspace, 'integrations:manage') && (
                <>
                  {provider.capabilities.includes(ProviderCapability.COMMERCE_SYNC) && (
                    <StoreSync
                      workspaceId={workspaceId}
                      store={store}
                      canImportCustomers={can(workspace, 'contacts:import')}
                    />
                  )}
                  {provider.capabilities.includes(ProviderCapability.BUSINESS_EVENTS) && (
                    <StoreEvents workspaceId={workspaceId} store={store} />
                  )}
                </>
              )}
              <StoreSettings
                workspaceId={workspaceId}
                store={store}
                canManage={can(workspace, 'integrations:manage')}
                oauth={provider.setup === ProviderSetup.OAUTH}
              />
            </>
          )}
        </Stack>
      )}
    </SettingsFrame>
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
      {provider.capabilities.includes(ProviderCapability.BUSINESS_EVENTS) && (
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
}: {
  workspaceId: string
  store: ConnectionResource
  canImportCustomers: boolean
}) {
  const { t } = useTranslation()
  const [mapping, { open, close }] = useDisclosure()
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.store.dataSync)}</Title>
      <Title order={3}>{t(($) => $.settings.orderImport.title)}</Title>
      <OrderImport workspaceId={workspaceId} connectionId={store.id} paused={store.paused} />
      {canImportCustomers && (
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

function StoreEvents({ workspaceId, store }: { workspaceId: string; store: ConnectionResource }) {
  const { t } = useTranslation()
  const subscription = useResourceMutation({
    mutation: siteConnectionsSetOrderSubscriptionMutation(),
    errorTitle: t(($) => $.settings.connections.liveOrdersError),
  })
  const canStart = !store.paused && store.orderSubscriptionState !== 'active'
  const canStop = store.orderSubscriptionState !== 'inactive'
  const setActive = (active: boolean) =>
    subscription.mutate({ path: { workspaceId, id: store.id }, body: { active } })
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.connectionOAuth.businessEvents)}</Title>
      <StoreOrderStatus state={store.orderSubscriptionState} />
      {store.canSetPause && (canStart || canStop) && (
        <Group>
          {canStart && (
            <Button
              variant="default"
              disabled={subscription.isPending}
              loading={subscription.isPending && subscription.variables.body.active}
              onClick={() => setActive(true)}
            >
              {t(($) => $.settings.connections.startLiveOrders)}
            </Button>
          )}
          {canStop && (
            <Button
              variant="default"
              disabled={subscription.isPending}
              loading={subscription.isPending && !subscription.variables.body.active}
              onClick={() => setActive(false)}
            >
              {t(($) => $.settings.connections.stopLiveOrders)}
            </Button>
          )}
        </Group>
      )}
      {store.lastOrderConflictAt && (
        <Alert title={t(($) => $.settings.connections.lastOrderConflict)}>
          <RelativeTime value={store.lastOrderConflictAt} />
        </Alert>
      )}
      <Title order={3}>{t(($) => $.settings.orderEvents.title)}</Title>
      <StoreOrderEvents workspaceId={workspaceId} connectionId={store.id} />
    </Stack>
  )
}

function StoreSettings({
  workspaceId,
  store,
  canManage,
  oauth,
}: {
  workspaceId: string
  store: ConnectionResource
  canManage: boolean
  oauth: boolean
}) {
  const { t } = useTranslation()
  const navigate = Route.useNavigate()
  const start = useResourceMutation({
    mutation: siteConnectionsStartOAuthMutation(),
    errorTitle: t(($) => $.settings.connectionOAuth.error),
    onDone: ({ authorizationUrl }) => {
      rememberStoreOAuth(workspaceId, authorizationUrl, {
        providerId: store.providerId,
        connectionId: store.id,
      })
      window.location.assign(authorizationUrl)
    },
  })
  const reauthorize = () =>
    start.mutate({
      path: { workspaceId },
      body: {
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
          {...(oauth && { onReauthorize: reauthorize })}
          onDelete={() => void navigate({ to: dataSourcesRoute.to, params: { workspaceId } })}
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
