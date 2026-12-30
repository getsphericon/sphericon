import { useQuery } from '@tanstack/react-query'

import { connectionPageLink } from '../components/sending-setup/senderLink.ts'
import type { ConnectionResource } from '../generated/site-orval/models.ts'
import { getSiteConnectionsCatalogQueryOptions } from '../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListQueryOptions } from '../generated/site-orval/site-integrations/site-integrations.ts'
import { catalogEntry } from '../utils/catalogEntry.ts'

// The page a Connection is looked after on, for a link from anywhere in the Workspace. Which one it
// is depends on what the Connection's Provider does, so there is no link before that is known.
export function useConnectionPage(workspaceId: string, enabled = true) {
  const { data: catalog } = useQuery({
    ...getSiteConnectionsCatalogQueryOptions(workspaceId),
    enabled,
  })
  const { data: senders } = useQuery({
    ...getSiteIntegrationsListQueryOptions(workspaceId),
    enabled,
  })
  return (connection: Pick<ConnectionResource, 'id' | 'providerId'>) =>
    catalog &&
    senders &&
    connectionPageLink(workspaceId, connection, {
      provider: catalogEntry(catalog, connection.providerId),
      senders,
    })
}
