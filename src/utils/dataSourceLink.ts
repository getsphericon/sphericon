import type { SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'
import { Route as platformRoute } from '../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform.tsx'
import { Route as connectionRoute } from '../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/connections/$connectionId.tsx'
import { takesWarehouseFeed } from './catalogEntry.ts'

type DataSourceKind = 'adapter' | 'guide'

// Where among the Data sources a Provider is looked after: as an adapter with accounts, which a
// database of a Warehouse feed is too, or as a guide.
export function dataSourceKind(entry: SiteProviderCatalogEntry): DataSourceKind | undefined {
  if (takesWarehouseFeed(entry)) {
    return 'adapter'
  }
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

// The dialog of a store Connection over its Data source's page.
export function storeConnectionLink(workspaceId: string, providerId: string, connectionId: string) {
  return { to: connectionRoute.to, params: { workspaceId, platform: providerId, connectionId } }
}
