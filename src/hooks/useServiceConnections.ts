import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'

import { connectionPageLink, connectionSends } from '../components/sending-setup/senderLink.ts'
import type {
  ConnectionResource,
  SiteProviderCatalogEntry,
} from '../generated/site-orval/models.ts'
import { getSiteConnectionsListSuspenseQueryOptions } from '../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../generated/site-orval/site-integrations/site-integrations.ts'

// The senders that say whether a Connection of a Provider the catalog does not list sends. They decide
// nothing for a listed one, so they are not read for it.
export function useUnlistedSenders(
  workspaceId: string,
  provider: SiteProviderCatalogEntry | undefined,
) {
  const reads = useSuspenseQueries({
    queries: [getSiteIntegrationsListSuspenseQueryOptions(workspaceId)].filter(() => !provider),
  })
  return reads.flatMap(({ data }) => data)
}

// The Connections of a service that are looked after among the integrations, and the page of each, by
// the one rule of connectionPageLink. `provider` is undefined for one the catalog does not list.
export function useServiceConnections(
  workspaceId: string,
  providerId: string,
  provider: SiteProviderCatalogEntry | undefined,
) {
  const { data } = useSuspenseQuery(getSiteConnectionsListSuspenseQueryOptions(workspaceId))
  const known = { provider, senders: useUnlistedSenders(workspaceId, provider) }
  return {
    connections: data.filter(
      (connection) => connection.providerId === providerId && !connectionSends(connection, known),
    ),
    pageOf: (connection: ConnectionResource) => connectionPageLink(workspaceId, connection, known),
  }
}
