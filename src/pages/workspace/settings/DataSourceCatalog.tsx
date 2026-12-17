import { Anchor, Modal, Stack, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteConnectionsCatalogOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as connectStoreRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/http-api.tsx'
import { Route as makeRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/make.tsx'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { isStoreProvider } from '../../../utils/storeProvider.ts'

export function DataSourceCatalog({
  workspaceId,
  canManageEventSources,
  opened,
  onClose,
}: {
  workspaceId: string
  canManageEventSources: boolean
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
          <ProviderSources
            workspaceId={workspaceId}
            canManageEventSources={canManageEventSources}
            onClose={onClose}
          />
        </QueryBoundary>
        <Stack gap="xs">
          <Title order={3}>{t(($) => $.settings.dataSources.custom)}</Title>
          <AnchorLink to={httpApiRoute.to} params={params} onClick={onClose}>
            {t(($) => $.settings.dataSources.httpApi)}
          </AnchorLink>
          <AnchorLink to={makeRoute.to} params={params} onClick={onClose}>
            {t(($) => $.settings.dataSources.make.title)}
          </AnchorLink>
        </Stack>
      </Stack>
    </Modal>
  )
}

function ProviderSources({
  workspaceId,
  canManageEventSources,
  onClose,
}: {
  workspaceId: string
  canManageEventSources: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  const params = { workspaceId }
  const { data } = useSuspenseQuery(siteConnectionsCatalogOptions({ path: params }))
  const platforms = data.filter((entry) => entry.capabilities.includes('eventSource'))
  const stores = data.filter((entry) => isStoreProvider(entry))

  return (
    <>
      {canManageEventSources && platforms.length > 0 && (
        <Stack gap="xs">
          <Title order={3}>{t(($) => $.settings.dataSources.customerDataPlatforms)}</Title>
          {platforms.map((entry) => (
            <AnchorLink
              key={entry.providerId}
              to={platformRoute.to}
              params={{ workspaceId, platform: entry.providerId }}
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
