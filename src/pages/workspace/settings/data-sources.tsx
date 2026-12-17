import { Button, Card, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconPlus } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../../components/headerControl.ts'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteConnectionsListOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route as storeSourceRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/stores/$connectionId.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { DataSourceCatalog } from './DataSourceCatalog.tsx'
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
      {() => (
        <>
          <DataSourceCatalog workspaceId={workspaceId} opened={opened} onClose={close} />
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
