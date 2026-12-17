import { Button, Card, Group, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconPlus } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../../components/headerControl.ts'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
  siteEventSourcesListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'
import { Route as storeSourceRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/stores/$connectionId.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { can } from '../../../utils/permissions.ts'
import { DataSourceCatalog } from './DataSourceCatalog.tsx'
import { EventSourceActivity, EventSourceStatus } from './EventSourcesSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { WebsiteActivity } from './WebsiteTracking.tsx'

export function DataSourcesPage() {
  const { workspaceId } = dataSourcesRoute.useParams()
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure()

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.dataSources.title)}
      renderAdd={() => (
        <Button {...headerControl} leftSection={<IconPlus size={14} aria-hidden />} onClick={open}>
          {t(($) => $.settings.dataSources.add)}
        </Button>
      )}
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
            <StoreSources workspaceId={workspaceId} />
          </QueryBoundary>
        </>
      )}
    </SettingsFrame>
  )
}

function StoreSources({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data: connections } = useSuspenseQuery(
    siteConnectionsListOptions({ path: { workspaceId } }),
  )
  return connections
    .filter((connection) => connection.providerId === 'shopify')
    .map((store) => (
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
            {t(($) => $.settings.store.shopify)}
          </Text>
        </Stack>
      </Card>
    ))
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
