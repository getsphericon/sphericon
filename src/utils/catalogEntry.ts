import type { SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'

// The catalog's entry for a Provider, undefined for a catalog with none: the one place the console
// looks a Provider up by its id.
export function catalogEntry(
  catalog: SiteProviderCatalogEntry[] | undefined,
  providerId: string | undefined,
) {
  return catalog?.find((entry) => entry.providerId === providerId)
}

// The entry of a Provider that is a Data source, such as the platform of a source's page.
export function dataSourceEntry(catalog: SiteProviderCatalogEntry[], providerId: string) {
  return catalog.find((entry) => entry.providerId === providerId && entry.dataSource !== undefined)
}
