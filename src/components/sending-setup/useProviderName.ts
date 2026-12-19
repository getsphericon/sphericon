import { useQuery } from '@tanstack/react-query'

import { siteConnectionsCatalogOptions } from '../../generated/site/@tanstack/react-query.gen.ts'

// The display name the Provider catalog gives a Provider, which the texts of the sender setup name
// it by. The id stands in until the catalog is read: a sender resource carries only the id.
export function useProviderName(workspaceId: string, providerId: string): string {
  const catalog = useQuery(siteConnectionsCatalogOptions({ path: { workspaceId } }))
  return catalog.data?.find((entry) => entry.providerId === providerId)?.displayName ?? providerId
}
