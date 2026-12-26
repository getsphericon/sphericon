import { useQuery } from '@tanstack/react-query'

import { getSiteConnectionsCatalogQueryOptions } from '../generated/site-orval/site-connections/site-connections.ts'
import { catalogEntry } from '../utils/catalogEntry.ts'

// The catalog entry of a Connection's Provider, what the console branches on instead of a provider
// id: its capabilities and its setup. Undefined until the catalog loads, or when it lists no such
// Provider.
export function useProviderEntry(workspaceId: string, providerId: string, enabled = true) {
  const { data } = useQuery({ ...getSiteConnectionsCatalogQueryOptions(workspaceId), enabled })
  return catalogEntry(data, providerId)
}
