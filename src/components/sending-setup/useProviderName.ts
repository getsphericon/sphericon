import { useSuspenseQuery } from '@tanstack/react-query'

import { siteConnectionsCatalogOptions } from '../../generated/site/@tanstack/react-query.gen.ts'

// The display name the Provider catalog gives a Provider, which the texts of the sender setup name
// it by. A sender resource carries only the id, so the catalog is read under the caller's
// QueryBoundary; the id stands in only for a catalog with no entry for the Provider.
export function useProviderName(workspaceId: string, providerId: string): string {
  const { data: catalog } = useSuspenseQuery(
    siteConnectionsCatalogOptions({ path: { workspaceId } }),
  )
  return catalog.find((entry) => entry.providerId === providerId)?.displayName ?? providerId
}
