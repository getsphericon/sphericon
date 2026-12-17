import { useQuery } from '@tanstack/react-query'

import { siteLiveEventsListOptions } from '../generated/site/@tanstack/react-query.gen.ts'

// The last accepted Browser event, the same that Live Events shows. Activity is limited to its
// retention window.
export const websiteActivityOptions = (workspaceId: string) =>
  siteLiveEventsListOptions({
    path: { workspaceId },
    query: { page: 1, pageSize: 1, source: 'browser', call: 'event', outcome: 'accepted' },
  })

export const useWebsiteActivity = (workspaceId: string) =>
  useQuery({ ...websiteActivityOptions(workspaceId), refetchInterval: 5000 })
