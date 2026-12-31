import type { SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'

// The catalog's entry for a Provider, undefined for a catalog with none: the one place the frontend
// looks a Provider up by its id.
export function catalogEntry(
  catalog: SiteProviderCatalogEntry[] | undefined,
  providerId: string | undefined,
) {
  return catalog?.find((entry) => entry.providerId === providerId)
}

// Whether the Provider's accounts are databases a Warehouse feed writes into (ADR 0417).
export function takesWarehouseFeed(entry: SiteProviderCatalogEntry) {
  return entry.capabilities.includes('warehouseFeed')
}
