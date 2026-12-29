import { useQuery } from '@tanstack/react-query'

import { getSiteEventsActionsQueryOptions } from '../generated/site-orval/site-events/site-events.ts'
import { isSystemEvent, systemEventsForUse } from '../utils/systemEvents.ts'
import { useSortedEventActions } from './useEventActionLabel.ts'

// useHistoryActions is the options of the action filter over recorded Events: Activity's and a
// Contact's. System events are available in an empty Workspace; recorded actions add customer and
// Instance activity suggestions. The URL's selection stays visible while the suggestions load.
export function useHistoryActions(workspaceId: string, selected: string | undefined) {
  const sorted = useSortedEventActions()
  const { data } = useQuery(getSiteEventsActionsQueryOptions(workspaceId))
  const recorded = (data?.actions ?? []).filter((name) => !isSystemEvent(name))
  return sorted([...(selected ? [selected] : []), ...systemEventsForUse('history'), ...recorded])
}
