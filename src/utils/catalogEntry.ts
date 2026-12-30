import type { SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'

// The catalog's entry for a Provider, undefined for a catalog with none: the one place the console
// looks a Provider up by its id.
export function catalogEntry(
  catalog: SiteProviderCatalogEntry[] | undefined,
  providerId: string | undefined,
) {
  return catalog?.find((entry) => entry.providerId === providerId)
}

// The entry of a Provider with a page among the integrations: any but one that only sends, whose page
// is among the Sending providers.
export function integrationEntry(catalog: SiteProviderCatalogEntry[], providerId: string) {
  const entry = catalogEntry(catalog, providerId)
  return entry?.dataSource || entry?.sendingChannels.length === 0 ? entry : undefined
}
