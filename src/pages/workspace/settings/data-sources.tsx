import { Card, Group, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { AddButton } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
  siteConnectionsListStoreOrderEventsOptions,
  siteEventSourcesListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'
import { Route as storeSourceRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/stores/$connectionId.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { can } from '../../../utils/permissions.ts'
import { isStoreProvider } from '../../../utils/storeProvider.ts'
import { DataSourceCatalog } from './DataSourceCatalog.tsx'
import { EventSourceActivity, EventSourceStatus } from './EventSourcesSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { StoreOrderStatus } from './StoreOrderStatus.tsx'
import { WebsiteActivity } from './WebsiteTracking.tsx'

export function DataSourcesPage() {
  const { workspaceId } = dataSourcesRoute.useParams()
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure()

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.dataSources.title)}
      renderAdd={() => <AddButton label={t(($) => $.settings.dataSources.add)} onClick={open} />}
    >
      {(workspace) => (
        <>
          <DataSourceCatalog
            workspaceId={workspaceId}
            canManageEventSources={can(workspace, 'event_sources:manage')}
            opened={opened}
            onClose={close}
          />
          <Card withBorder>
            <Stack gap="xs">
              <Title order={2}>
                <AnchorLink to={websiteRoute.to} params={{ workspaceId }} inherit>
                  {t(($) => $.settings.dataSources.website)}
                </AnchorLink>
              </Title>
              <Text size="sm" c="dimmed">
                {t(($) => $.settings.dataSources.websiteType)}
              </Text>
              <WebsiteActivity workspaceId={workspaceId} />
            </Stack>
          </Card>
          {can(workspace, 'event_sources:manage') && (
            <QueryBoundary
              fallback={<BlockSkeleton />}
              errorTitle={t(($) => $.settings.eventSources.loadError)}
            >
              <PlatformSources workspaceId={workspaceId} />
            </QueryBoundary>
          )}
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.settings.connections.loadError)}
          >
            <StoreSources
              workspaceId={workspaceId}
              canManage={can(workspace, 'integrations:manage')}
            />
          </QueryBoundary>
        </>
      )}
    </SettingsFrame>
  )
}

function StoreSources({ workspaceId, canManage }: { workspaceId: string; canManage: boolean }) {
  const { t } = useTranslation()
  const path = { workspaceId }
  const { data: connections } = useSuspenseQuery(siteConnectionsListOptions({ path }))
  const { data: catalog } = useSuspenseQuery(siteConnectionsCatalogOptions({ path }))
  const providers = new Map(
    catalog.filter((entry) => isStoreProvider(entry)).map((entry) => [entry.providerId, entry]),
  )
  return connections.flatMap((store) => {
    const provider = providers.get(store.providerId)
    if (!provider) {
      return []
    }
    const tracksOrders =
      provider.providerId === 'shopify' && provider.capabilities.includes('businessEvents')
    return (
      <Card key={store.id} withBorder>
        <Stack gap="xs">
          <Title order={2}>
            <AnchorLink
              to={storeSourceRoute.to}
              params={{ workspaceId, connectionId: store.id }}
              inherit
            >
              {store.name}
            </AnchorLink>
          </Title>
          <Text size="sm" c="dimmed">
            {provider.displayName}
          </Text>
          {store.paused ? (
            <Text size="sm">{t(($) => $.settings.store.connectionPaused)}</Text>
          ) : (
            tracksOrders && <StoreOrderStatus state={store.orderSubscriptionState} />
          )}
          {tracksOrders && canManage && (
            <QueryBoundary
              fallback={<BlockSkeleton />}
              errorTitle={t(($) => $.settings.orderEvents.retryHistory)}
            >
              <StoreActivity workspaceId={workspaceId} connectionId={store.id} />
            </QueryBoundary>
          )}
        </Stack>
      </Card>
    )
  })
}

function StoreActivity({
  workspaceId,
  connectionId,
}: {
  workspaceId: string
  connectionId: string
}) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    siteConnectionsListStoreOrderEventsOptions({
      path: { workspaceId, id: connectionId },
    }),
  )
  const latest = data.items[0]
  return latest ? (
    <Group gap="xs">
      <Text size="sm" c="dimmed">
        {t(($) => $.settings.orderEvents.receivedAt)}
      </Text>
      <RelativeTime value={latest.receivedAt} />
      <Text size="sm">{t(($) => $.settings.orderEvents.outcomes[latest.outcome])}</Text>
    </Group>
  ) : null
}

function PlatformSources({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const path = { workspaceId }
  const { data: sources } = useSuspenseQuery(siteEventSourcesListOptions({ path }))
  const { data: catalog } = useSuspenseQuery(siteConnectionsCatalogOptions({ path }))
  const platforms = new Map(
    catalog
      .filter((entry) => entry.capabilities.includes('eventSource'))
      .map((entry) => [entry.providerId, entry]),
  )

  return sources.map((source) => {
    const entry = platforms.get(source.platform)
    return (
      <Card key={source.id} withBorder>
        <Stack gap="xs">
          <Group gap="xs">
            <Title order={2}>
              <AnchorLink
                to={platformRoute.to}
                params={{ workspaceId, platform: source.platform }}
                inherit
              >
                {entry?.displayName ?? source.platform}
              </AnchorLink>
            </Title>
            <EventSourceStatus
              workspaceId={workspaceId}
              source={source}
              available={entry?.eventSourceAvailable === true}
            />
          </Group>
          <Text size="sm" c="dimmed">
            {t(($) => $.settings.dataSources.customerDataPlatforms)}
          </Text>
          <EventSourceActivity source={source} />
        </Stack>
      </Card>
    )
  })
}
