import type { SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'
import { Route as platformRoute } from '../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform.tsx'

type DataSourceKind = 'adapter' | 'guide'

export function dataSourceKind(entry: SiteProviderCatalogEntry): DataSourceKind | undefined {
  const definition = entry.dataSource
  if (!definition) {
    return undefined
  }
  if (
    definition.receiveEvents ||
    definition.subscriptionTopics.length > 0 ||
    definition.importStreams.length > 0
  ) {
    return 'adapter'
  }
  return 'guide'
}

export function dataSourceLink(workspaceId: string, providerId: string) {
  return { to: platformRoute.to, params: { workspaceId, platform: providerId } }
}
