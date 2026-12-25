import { linkOptions } from '@tanstack/react-router'

import type { SegmentUse } from '../../generated/site-orval/models.ts'
import { Route as onsiteFormRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/index.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'

// Where the use is read: a Broadcast's report, an On-site form's page.
export function segmentUseLink(workspaceId: string, use: SegmentUse) {
  if (use.kind === 'broadcast') {
    return linkOptions({
      to: broadcastRoutes[use.channel ?? 'email'].report,
      params: { workspaceId, broadcastId: use.id },
    })
  }
  return linkOptions({
    to: onsiteFormRoute.to,
    params: { workspaceId, onsiteFormId: use.id },
  })
}
