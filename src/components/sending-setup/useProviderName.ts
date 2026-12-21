import { useSuspenseQuery } from '@tanstack/react-query'

import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../generated/site-orval/site-connections/site-connections.ts'
import { catalogEntry } from '../../utils/catalogEntry.ts'

// The display name the Provider catalog gives a Provider, which the texts of the sender setup name
// it by. A sender resource carries only the id, so the catalog is read under the caller's
// QueryBoundary; the id stands in only for a catalog with no entry for the Provider.
export function useProviderName(workspaceId: string, providerId: string): string {
  return useProviderCatalogEntry(workspaceId, providerId)?.displayName ?? providerId
}

// The catalog's entry for a Provider, read under the caller's QueryBoundary; undefined for a
// catalog with none.
export function useProviderCatalogEntry(workspaceId: string, providerId: string) {
  const { data: catalog } = useSuspenseQuery(
    getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
  )
  return catalogEntry(catalog, providerId)
}
