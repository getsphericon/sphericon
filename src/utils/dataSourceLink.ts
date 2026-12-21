import { ProviderCapability } from '../generated/site-orval/models.ts'
import type { SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'
import { Route as guideRoute } from '../routes/workspaces/$workspaceId/settings/data-sources/guides/$providerId.tsx'
import { Route as platformRoute } from '../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'
import { Route as connectStoreRoute } from '../routes/workspaces/$workspaceId/settings/data-sources/stores/new.tsx'

type DataSourceKind = 'platform' | 'store' | 'guide'

export function dataSourceKind(entry: SiteProviderCatalogEntry): DataSourceKind | undefined {
  if (entry.capabilities.includes(ProviderCapability.eventSource)) {
    return 'platform'
  }
  if (entry.storeProvider) {
    return 'store'
  }
  return entry.capabilities.includes(ProviderCapability.httpApiGuide) ? 'guide' : undefined
}

export function dataSourceLink(workspaceId: string, providerId: string, kind: DataSourceKind) {
  if (kind === 'platform') {
    return { to: platformRoute.to, params: { workspaceId, platform: providerId } }
  }
  if (kind === 'store') {
    return { to: connectStoreRoute.to, params: { workspaceId }, search: { providerId } }
  }
  return { to: guideRoute.to, params: { workspaceId, providerId } }
}
