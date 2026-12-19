import { ProviderCapability } from '../generated/site/types.gen.ts'
import type { SiteProviderCatalogEntry } from '../generated/site/types.gen.ts'
import { Route as connectStoreRoute } from '../routes/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId.tsx'
import { Route as guideRoute } from '../routes/workspaces/$workspaceId/settings/data-sources/guides/$providerId.tsx'
import { Route as platformRoute } from '../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'

type DataSourceKind = 'platform' | 'store' | 'guide'

export function dataSourceKind(entry: SiteProviderCatalogEntry): DataSourceKind | undefined {
  if (entry.capabilities.includes(ProviderCapability.EVENT_SOURCE)) {
    return 'platform'
  }
  if (entry.storeProvider) {
    return 'store'
  }
  return entry.capabilities.includes(ProviderCapability.HTTP_API_GUIDE) ? 'guide' : undefined
}

export function dataSourceLink(workspaceId: string, providerId: string, kind: DataSourceKind) {
  if (kind === 'platform') {
    return { to: platformRoute.to, params: { workspaceId, platform: providerId } }
  }
  if (kind === 'store') {
    return { to: connectStoreRoute.to, params: { workspaceId, providerId } }
  }
  return { to: guideRoute.to, params: { workspaceId, providerId } }
}
