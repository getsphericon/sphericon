import { Anchor, Modal, Stack, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteConnectionsCatalogOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as connectStoreRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { Route as eventSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/tracking/sources.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { isStoreProvider } from '../../../utils/storeProvider.ts'

export function DataSourceCatalog({
  workspaceId,
  opened,
  onClose,
}: {
  workspaceId: string
  opened: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  const params = { workspaceId }

  return (
    <Modal opened={opened} onClose={onClose} title={t(($) => $.settings.dataSources.add)}>
      <Stack>
        <Stack gap="xs">
          <Title order={3}>{t(($) => $.settings.dataSources.websiteAndApps)}</Title>
          <AnchorLink to={websiteRoute.to} params={params} onClick={onClose}>
            {t(($) => $.settings.dataSources.website)}
          </AnchorLink>
          <Anchor href={docsLink('sdk-analytics')}>{t(($) => $.settings.browserSdkLink)}</Anchor>
        </Stack>
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.providerCatalog.loadError)}
        >
          <ProviderSources workspaceId={workspaceId} onClose={onClose} />
        </QueryBoundary>
        <Stack gap="xs">
          <Title order={3}>{t(($) => $.settings.dataSources.custom)}</Title>
          <Anchor href={docsLink('guide-api')}>{t(($) => $.settings.dataSources.httpApi)}</Anchor>
          <AnchorLink to={apiKeysRoute.to} params={params} onClick={onClose}>
            {t(($) => $.settings.nav.apiKeys)}
          </AnchorLink>
        </Stack>
      </Stack>
    </Modal>
  )
}

function ProviderSources({ workspaceId, onClose }: { workspaceId: string; onClose: () => void }) {
  const { t } = useTranslation()
  const params = { workspaceId }
  const { data } = useSuspenseQuery(siteConnectionsCatalogOptions({ path: params }))
  const platforms = data.filter((entry) => entry.capabilities.includes('eventSource'))
  const stores = data.filter((entry) => isStoreProvider(entry))

  return (
    <>
      {platforms.length > 0 && (
        <Stack gap="xs">
          <Title order={3}>{t(($) => $.settings.dataSources.customerDataPlatforms)}</Title>
          {platforms.map((entry) => (
            <AnchorLink
              key={entry.providerId}
              to={eventSourcesRoute.to}
              params={params}
              onClick={onClose}
            >
              {entry.displayName}
            </AnchorLink>
          ))}
        </Stack>
      )}
      {stores.length > 0 && (
        <Stack gap="xs">
          <Title order={3}>{t(($) => $.settings.dataSources.ecommerce)}</Title>
          {stores.map((entry) => (
            <AnchorLink
              key={entry.providerId}
              to={connectStoreRoute.to}
              params={{ ...params, providerId: entry.providerId }}
              onClick={onClose}
            >
              {entry.displayName}
            </AnchorLink>
          ))}
        </Stack>
      )}
    </>
  )
}
