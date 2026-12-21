import { useQuery } from '@tanstack/react-query'

import { getSiteLiveEventsListQueryOptions } from '../generated/site-orval/live-events/live-events.ts'

// The last accepted Browser event, the same that Live Events shows. Activity is limited to its
// retention window.
export const websiteActivityOptions = (workspaceId: string) =>
  getSiteLiveEventsListQueryOptions(workspaceId, {
    page: 1,
    pageSize: 1,
    source: 'browser',
    call: 'event',
    outcome: 'accepted',
  })

export const useWebsiteActivity = (workspaceId: string) =>
  useQuery({ ...websiteActivityOptions(workspaceId), refetchInterval: 5000 })
