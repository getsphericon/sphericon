import { Route as platformRoute } from '../routes/workspaces/$workspaceId/settings/integrations_/$providerId.tsx'
import { Route as connectionRoute } from '../routes/workspaces/$workspaceId/settings/integrations_/$providerId_/connections/$connectionId.tsx'

// The page of an outside service.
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
