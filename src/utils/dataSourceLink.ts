import type { SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'
import { Route as platformRoute } from '../routes/workspaces/$workspaceId/settings/integrations_/$providerId.tsx'
import { Route as connectionRoute } from '../routes/workspaces/$workspaceId/settings/integrations_/$providerId_/connections/$connectionId.tsx'

type DataSourceKind = 'adapter' | 'guide'

export function dataSourceKind(entry: SiteProviderCatalogEntry): DataSourceKind | undefined {
  const definition = entry.dataSource
  if (!definition) {
    return undefined
  }
  if (
    definition.receiveEvents ||
    definition.subscriptionTopics.length > 0 ||
    definition.importStreams.length > 0
  ) {
    return 'adapter'
  }
  return 'guide'
}

export function dataSourceLink(workspaceId: string, providerId: string) {
  return { to: platformRoute.to, params: { workspaceId, providerId } }
}

// The page of a Connection among the integrations. Where a Connection may send as well, its page is
// picked by connectionPageLink (src/components/sending-setup/senderLink.ts).
export function integrationConnectionLink(
  workspaceId: string,
  providerId: string,
  connectionId: string,
) {
  return { to: connectionRoute.to, params: { workspaceId, providerId, connectionId } }
}
