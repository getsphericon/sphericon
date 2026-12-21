import { Badge, Modal, SimpleGrid, Stack, Title } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ChoiceLink } from '../../../components/ChoiceTile.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type { SiteProviderCatalogEntry } from '../../../generated/site-orval/models.ts'
import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListSuspenseQueryOptions } from '../../../generated/site-orval/site-data-sources/site-data-sources.ts'
import { Route as backendRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/backend.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/http-api.tsx'
import { Route as mobileRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/mobile.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { dataSourceKind, dataSourceLink } from '../../../utils/dataSourceLink.ts'
import { DataSourceLogo, OwnSourceLogo } from './DataSourceLogo.tsx'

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
          <ChoiceLink
            to={mobileRoute.to}
            params={params}
            onClick={onClose}
            logo={<OwnSourceLogo source="mobile" />}
            name={t(($) => $.settings.dataSources.mobileApp)}
            description={t(($) => $.settings.dataSources.mobileDescription)}
          />
        </SourceGroup>
        <SourceGroup title={t(($) => $.settings.dataSources.custom)}>
          <ChoiceLink
            to={backendRoute.to}
            params={params}
            onClick={onClose}
            logo={<OwnSourceLogo source="backend" />}
            name={t(($) => $.settings.dataSources.backend)}
            description={t(($) => $.settings.dataSources.backendHint)}
          />
          <ChoiceLink
            to={httpApiRoute.to}
            params={params}
            onClick={onClose}
            logo={<OwnSourceLogo source="httpApi" />}
            name={t(($) => $.settings.dataSources.httpApi)}
            description={t(($) => $.settings.dataSources.httpApiHint)}
          />
        </SourceGroup>
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.providerCatalog.loadError)}
        >
          <ProviderSources workspaceId={workspaceId} onClose={onClose} />
        </QueryBoundary>
      </Stack>
    </Modal>
  )
}

function ProviderSources({ workspaceId, onClose }: { workspaceId: string; onClose: () => void }) {
  const { t } = useTranslation()

  const [{ data: catalog }, { data: summaries }] = useSuspenseQueries({
    queries: [
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
      getSiteDataSourcesListSuspenseQueryOptions(workspaceId),
    ],
  })
  const connectedProviders = new Set(summaries.map(({ providerId }) => providerId))
  const groups: Record<'platform' | 'store' | 'guide', SiteProviderCatalogEntry[]> = {
    platform: [],
    store: [],
    guide: [],
  }
  for (const entry of catalog) {
    const kind = dataSourceKind(entry)
    if (kind) {
      groups[kind].push(entry)
    }
  }
  const sections = [
    { kind: 'platform', title: t(($) => $.settings.dataSources.customerDataPlatforms) },
    { kind: 'store', title: t(($) => $.settings.dataSources.ecommerce) },
    { kind: 'guide', title: t(($) => $.settings.dataSources.workflows) },
  ] as const

  return sections.map(({ kind, title }) =>
    groups[kind].length > 0 ? (
      <SourceGroup key={kind} title={title}>
        {groups[kind].map((entry) => (
          <ChoiceLink
            key={entry.providerId}
            {...dataSourceLink(workspaceId, entry.providerId, kind)}
            onClick={onClose}
            logo={<DataSourceLogo entry={entry} workspaceId={workspaceId} kind={kind} />}
            name={entry.displayName}
            description={
              entry.description ||
              (kind === 'platform'
                ? t(($) => $.settings.dataSources.platformDescription, {
                    platform: entry.displayName,
                  })
                : '')
            }
            badge={
              kind !== 'guide' && connectedProviders.has(entry.providerId) ? (
                <Badge color="teal" variant="light">
                  {t(($) => $.settings.dataSources.connected)}
                </Badge>
              ) : undefined
            }
          />
        ))}
      </SourceGroup>
    ) : null,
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
