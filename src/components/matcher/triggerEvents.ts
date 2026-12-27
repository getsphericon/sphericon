import { useQuery } from '@tanstack/react-query'

import { AutomationStartAction } from '../../generated/site-orval/models.ts'
import { getSiteEventsActionsQueryOptions } from '../../generated/site-orval/site-events/site-events.ts'
import { codeGroups, useEventActionGroups } from '../../hooks/useEventActionLabel.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { isCustomerEventAction, isInstanceActivity } from '../../utils/systemEvents.ts'
import { matcherEventActions } from './eventSelection.ts'
import type { MatcherUse } from './eventSelection.ts'

export const DEFAULT_TRIGGER_EVENT = AutomationStartAction.contactcreated

export function useTriggerEventGroups(use: MatcherUse) {
  const { workspaceId } = workspaceRoute.useParams()
  const tracked = useQuery(getSiteEventsActionsQueryOptions(workspaceId))
  const groups = useEventActionGroups()
  const own = (tracked.data?.actions ?? []).filter(
    (action) => isCustomerEventAction(action) || isInstanceActivity(action),
  )
  const builtIn = matcherEventActions[use]
  return codeGroups(groups([...builtIn, ...own]))
}
