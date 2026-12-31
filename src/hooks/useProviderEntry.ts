import { useQuery } from '@tanstack/react-query'

import { getSiteConnectionsCatalogQueryOptions } from '../generated/site-orval/site-connections/site-connections.ts'
import { catalogEntry } from '../utils/catalogEntry.ts'

// The catalog entry of a Connection's Provider, what the frontend branches on instead of a provider
// id: its capabilities and its setup. Undefined until the catalog loads, or when it lists no such
// Provider.
export function useProviderEntry(workspaceId: string, providerId: string) {
  const { data } = useQuery(getSiteConnectionsCatalogQueryOptions(workspaceId))
  return catalogEntry(data, providerId)
}
