import type { SiteProviderCatalogEntry } from '../generated/site/types.gen.ts'

export function isStoreProvider(provider: SiteProviderCatalogEntry) {
  return (
    provider.capabilities.includes('commerceSync') ||
    provider.capabilities.includes('businessEvents')
  )
}
