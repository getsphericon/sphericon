import type { SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'

// The catalog's entry for a Provider, undefined for a catalog with none: the one place the console
// looks a Provider up by its id.
export function catalogEntry(
  catalog: SiteProviderCatalogEntry[] | undefined,
  providerId: string | undefined,
) {
  return catalog?.find((entry) => entry.providerId === providerId)
}
