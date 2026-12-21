import { useQuery } from '@tanstack/react-query'

import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { getSiteTrackingDomainsListQueryOptions } from '../../../generated/site-orval/site-tracking-domains/site-tracking-domains.ts'

// Run the sample through the same /collect endpoint as the installed tracker.
export function collectEventCommand(trackerUrl: string, collectKey: string, action: string) {
  const body = JSON.stringify({ events: [{ visitorId: 'test', action }] })
  return [
    `curl -X POST "${trackerUrl}/collect/events" \\`,
    `  -H "content-type: application/json" \\`,
    `  -H "x-collect-key: ${collectKey}" \\`,
    `  -d '${body}'`,
  ].join('\n')
}

// The current serving Tracking domain receives events. The Instance's tracker origin handles
// events otherwise, including while the domain list loads or fails.
export function useTrackerUrl(workspace: SiteWorkspaceResource) {
  const domainsQuery = useQuery({
    ...getSiteTrackingDomainsListQueryOptions(workspace.id),
    enabled: Boolean(workspace.trackingTarget),
  })
  const current = domainsQuery.data?.find((domain) => domain.rotationState === 'current')
  return current?.servingState === 'serving' ? `https://${current.host}` : workspace.trackerUrl
}
