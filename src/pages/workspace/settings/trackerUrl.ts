import { useQuery } from '@tanstack/react-query'

import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { getSiteTrackingDomainsListQueryOptions } from '../../../generated/site-orval/site-tracking-domains/site-tracking-domains.ts'

// A sample request to a /collect endpoint, as a curl command.
export function collectCommand(
  trackerUrl: string,
  collectKey: string,
  { path, payload }: { path: 'events' | 'identify'; payload: object },
) {
  const body = JSON.stringify(payload)
  return [
    `curl -X POST "${trackerUrl}/collect/${path}" \\`,
    `  -H "content-type: application/json" \\`,
    `  -H "x-collect-key: ${collectKey}" \\`,
    `  -d '${body}'`,
  ].join('\n')
}

// Run the sample through the same /collect endpoint as the installed tracker.
export function collectEventCommand(trackerUrl: string, collectKey: string, action: string) {
  return collectCommand(trackerUrl, collectKey, {
    path: 'events',
    payload: { events: [{ visitorId: 'test', action }] },
  })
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
