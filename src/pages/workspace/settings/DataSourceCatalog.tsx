import { Modal, SimpleGrid, Stack, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ChoiceAnchor, ChoiceLink } from '../../../components/ChoiceTile.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteConnectionsCatalogOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as connectStoreRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/http-api.tsx'
import { Route as makeRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/make.tsx'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { isStoreProvider } from '../../../utils/storeProvider.ts'
import { DataSourceLogo, OwnSourceLogo } from './DataSourceLogo.tsx'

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
    <Modal size="xl" opened={opened} onClose={onClose} title={t(($) => $.settings.dataSources.add)}>
      <Stack>
        <SourceGroup title={t(($) => $.settings.dataSources.websiteAndApps)}>
          <ChoiceLink
            to={websiteRoute.to}
            params={params}
            onClick={onClose}
            logo={<OwnSourceLogo source="website" />}
            name={t(($) => $.settings.dataSources.website)}
            description={t(($) => $.settings.dataSources.websiteDescription)}
          />
          <ChoiceAnchor
            href={docsLink('sdk-analytics')}
            target="_blank"
            rel="noreferrer"
            logo={<OwnSourceLogo source="browserSdk" />}
            name={t(($) => $.settings.browserSdkLink)}
            description={t(($) => $.settings.dataSources.browserSdkDescription)}
          />
        </SourceGroup>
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
        <SourceGroup title={t(($) => $.settings.dataSources.custom)}>
          <ChoiceLink
            to={httpApiRoute.to}
            params={params}
            onClick={onClose}
            logo={<OwnSourceLogo source="httpApi" />}
            name={t(($) => $.settings.dataSources.httpApi)}
            description={t(($) => $.settings.dataSources.httpApiHint)}
          />
          <ChoiceLink
            to={makeRoute.to}
            params={params}
            onClick={onClose}
            logo={<OwnSourceLogo source="make" />}
            name={t(($) => $.settings.dataSources.make.title)}
            description={t(($) => $.settings.dataSources.make.description)}
          />
        </SourceGroup>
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
        <SourceGroup title={t(($) => $.settings.dataSources.customerDataPlatforms)}>
          {platforms.map((entry) => (
            <ChoiceLink
              key={entry.providerId}
              to={platformRoute.to}
              params={{ workspaceId, platform: entry.providerId }}
              onClick={onClose}
              logo={<DataSourceLogo entry={entry} workspaceId={workspaceId} kind="platform" />}
              name={entry.displayName}
              description={
                entry.description ||
                t(($) => $.settings.dataSources.platformDescription, {
                  platform: entry.displayName,
                })
              }
            />
          ))}
        </SourceGroup>
      )}
      {stores.length > 0 && (
        <SourceGroup title={t(($) => $.settings.dataSources.ecommerce)}>
          {stores.map((entry) => (
            <ChoiceLink
              key={entry.providerId}
              to={connectStoreRoute.to}
              params={{ ...params, providerId: entry.providerId }}
              onClick={onClose}
              logo={<DataSourceLogo entry={entry} workspaceId={workspaceId} kind="store" />}
              name={entry.displayName}
              description={entry.description}
            />
          ))}
        </SourceGroup>
      )}
    </>
  )
}

function SourceGroup({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Stack gap="xs">
      <Title order={3} size="h4">
        {title}
      </Title>
      <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="sm">
        {children}
      </SimpleGrid>
    </Stack>
  )
}
