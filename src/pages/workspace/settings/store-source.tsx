import { Alert, Button, Group, Modal, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCheckMutation,
  siteConnectionsGetOptions,
  siteConnectionsSetOrderSubscriptionMutation,
  siteConnectionsStartOAuthMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { ConnectionResource } from '../../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/data-sources/stores/$connectionId.tsx'
import { can } from '../../../utils/permissions.ts'
import { rememberStoreOAuth } from '../../../utils/storeOAuth.ts'
import { ConnectionCheckReport } from './ConnectionCheckReport.tsx'
import { CustomerImport } from './CustomerImport.tsx'
import { OrderImport } from './OrderImport.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { StoreOrderEvents } from './StoreOrderEvents.tsx'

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
  const { data: store } = useSuspenseQuery(
    siteConnectionsGetOptions({ path: { workspaceId, id: connectionId } }),
  )
  return (
    <SettingsFrame workspaceId={workspaceId} title={store.name}>
      {(workspace) => (
        <Stack gap="xl">
          <AnchorLink to={dataSourcesRoute.to} params={{ workspaceId }}>
            {t(($) => $.settings.dataSources.title)}
          </AnchorLink>
          {store.providerId !== 'shopify' ? (
            <Alert>{t(($) => $.settings.store.setupUnavailable)}</Alert>
          ) : (
            <>
              <Text>{t(($) => $.settings.store.shopify)}</Text>
              {store.paused && <Alert>{t(($) => $.settings.store.connectionPaused)}</Alert>}
              {can(workspace, 'integrations:manage') && (
                <>
                  <StoreSync
                    workspaceId={workspaceId}
                    store={store}
                    canImportCustomers={can(workspace, 'contacts:import')}
                  />
                  <StoreEvents workspaceId={workspaceId} store={store} />
                  <StoreSettings workspaceId={workspaceId} store={store} />
                </>
              )}
            </>
          )}
        </Stack>
      )}
    </SettingsFrame>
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
  const status = {
    active: t(($) => $.settings.store.receivingOrders),
    inactive: t(($) => $.settings.store.ordersInactive),
    registering: t(($) => $.settings.store.registrationPending),
    releasing: t(($) => $.settings.store.releasePending),
  }
  const canStart = !store.paused && store.orderSubscriptionState !== 'active'
  const canStop = store.orderSubscriptionState !== 'inactive'
  const setActive = (active: boolean) =>
    subscription.mutate({ path: { workspaceId, id: store.id }, body: { active } })
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.connectionOAuth.businessEvents)}</Title>
      <Text>{status[store.orderSubscriptionState]}</Text>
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

function StoreSettings({ workspaceId, store }: { workspaceId: string; store: ConnectionResource }) {
  const { t } = useTranslation()
  const path = { workspaceId, id: store.id }
  const check = useResourceMutation({
    mutation: siteConnectionsCheckMutation(),
    invalidate: false,
    errorTitle: t(($) => $.settings.connections.checkError),
  })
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
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.store.settings)}</Title>
      <Group>
        <Button variant="default" loading={check.isPending} onClick={() => check.mutate({ path })}>
          {t(($) => $.settings.connections.test)}
        </Button>
        {store.canChangeAuthorization && (
          <Button
            variant="default"
            loading={start.isPending}
            onClick={() =>
              start.mutate({
                path: { workspaceId },
                body: {
                  connectionId: store.id,
                  providerId: store.providerId,
                  name: '',
                  account: '',
                },
              })
            }
          >
            {t(($) => $.settings.connectionOAuth.reauthorize)}
          </Button>
        )}
      </Group>
      {check.data && <ConnectionCheckReport report={check.data} />}
      {check.data?.issue === 'permissionDenied' && (
        <Text variant="description">{t(($) => $.settings.connectionOAuth.fixedScopes)}</Text>
      )}
    </Stack>
  )
}
