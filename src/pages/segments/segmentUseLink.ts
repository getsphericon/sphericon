import { linkOptions } from '@tanstack/react-router'

import type { SegmentUse } from '../../generated/site-orval/models.ts'
import { Route as broadcastSeriesRoute } from '../../routes/workspaces/$workspaceId/broadcast-series_/$broadcastSeriesId/index.tsx'
import { Route as onsiteFormRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/index.tsx'
import { Route as segmentRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'

// Where the use is read: a Broadcast's report, a Broadcast series' page, an On-site form's page, and for an Ad audience the
// Segment's own tab of them.
export function segmentUseLink(workspaceId: string, segmentId: string, use: SegmentUse) {
  if (use.kind === 'broadcast') {
    return linkOptions({
      to: broadcastRoutes[use.channel ?? 'email'].report,
      params: { workspaceId, broadcastId: use.id },
    })
  }
  if (use.kind === 'broadcastSeries') {
    return linkOptions({
      to: broadcastSeriesRoute.to,
      params: { workspaceId, broadcastSeriesId: use.id },
    })
  }
  if (use.kind === 'adAudience') {
    return linkOptions({
      to: segmentRoute.to,
      params: { workspaceId, segmentId },
      search: { tab: 'ads' },
    })
  }
  return linkOptions({
    to: onsiteFormRoute.to,
    params: { workspaceId, onsiteFormId: use.id },
  })
}
