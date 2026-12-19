import { useQuery } from '@tanstack/react-query'

import { siteConnectionsCatalogOptions } from '../generated/site/@tanstack/react-query.gen.ts'

// The catalog entry of a Connection's Provider, what the console branches on instead of a provider
// id: its capabilities and its setup. Undefined until the catalog loads, or when it lists no such
// Provider.
export function useProviderEntry(workspaceId: string, providerId: string) {
  const { data } = useQuery(siteConnectionsCatalogOptions({ path: { workspaceId } }))
  return data?.find((entry) => entry.providerId === providerId)
}
