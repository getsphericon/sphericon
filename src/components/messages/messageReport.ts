import type { LinkOptions } from '@tanstack/react-router'

import type { SiteMessageResource } from '../../generated/site-orval/models.ts'
import { Route as automationReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'

// The report of the Broadcast or the Automation that sent the message, null for a message neither
// sent.
export function messageReport(
  workspaceId: string,
  { channel, broadcastId, automationId }: SiteMessageResource,
): LinkOptions | null {
  if (broadcastId !== null) {
    return { to: broadcastRoutes[channel].report, params: { workspaceId, broadcastId } }
  }
  if (automationId !== null) {
    return { to: automationReportRoute.to, params: { workspaceId, automationId } }
  }
  return null
}
