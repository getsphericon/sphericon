import { linkOptions } from '@tanstack/react-router'

import type { SegmentUse } from '../../generated/site-orval/models.ts'
import { Route as onsiteFormRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/index.tsx'
import { Route as connectionsRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'

// Where the use is read: a Broadcast's report, an On-site form's page, the
// Connections of an Ad audience, which is named after its Connection.
export function segmentUseLink(workspaceId: string, use: SegmentUse) {
  if (use.kind === 'broadcast') {
    return linkOptions({
      to: broadcastRoutes[use.channel ?? 'email'].report,
      params: { workspaceId, broadcastId: use.id },
    })
  }
  if (use.kind === 'adAudience') {
    return linkOptions({ to: connectionsRoute.to, params: { workspaceId } })
  }
  return linkOptions({
    to: onsiteFormRoute.to,
    params: { workspaceId, onsiteFormId: use.id },
  })
}
