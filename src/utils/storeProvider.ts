import { linkOptions } from '@tanstack/react-router'

import type { SiteProviderCatalogEntry } from '../generated/site/types.gen.ts'
import { Route as connectStoreRoute } from '../routes/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId.tsx'
import { Route as platformRoute } from '../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'

export function isStoreProvider(provider: SiteProviderCatalogEntry) {
  return (
    provider.capabilities.includes('commerceSync') ||
    provider.capabilities.includes('businessEvents')
  )
}

export function storeServiceLink(
  workspaceId: string,
  providerId: string,
  provider?: SiteProviderCatalogEntry,
) {
  return provider?.capabilities.includes('eventSource')
    ? linkOptions({ to: platformRoute.to, params: { workspaceId, platform: providerId } })
    : linkOptions({ to: connectStoreRoute.to, params: { workspaceId, providerId } })
}
