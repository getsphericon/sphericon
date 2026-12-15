import { useQuery } from '@tanstack/react-query'

import { siteEventsActionsOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { SystemEventAction } from '../../generated/site/types.gen.ts'
import { codeGroups, useEventActionGroups } from '../../hooks/useEventActionLabel.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import {
  CONTACT_CHANGE_ACTIONS,
  EMAIL_ENGAGEMENT_ACTIONS,
  ENGAGEMENT_TRACKING_ACTIONS,
  ENROLLMENT_ACTIONS,
  SMS_ACTIONS,
  TELEGRAM_ACTIONS,
  isSystemEvent,
} from '../../utils/systemEvents.ts'

// The built-in events a Trigger, an exit or a goal suggests, beside the Workspace's own actions;
// any other action is typed in.
export const TRIGGER_EVENTS = [
  SystemEventAction.CONTACT_CREATED,
  ...CONTACT_CHANGE_ACTIONS,
  ...EMAIL_ENGAGEMENT_ACTIONS,
  ...ENROLLMENT_ACTIONS,
  ...TELEGRAM_ACTIONS,
  ...SMS_ACTIONS,
  ...ENGAGEMENT_TRACKING_ACTIONS,
] as const
export const DEFAULT_TRIGGER_EVENT = TRIGGER_EVENTS[0]

// useTriggerEventGroups is what a Trigger, an exit or a goal suggests, grouped: the built-in events
// and the actions the Workspace has tracked of its own.
export function useTriggerEventGroups() {
  const { workspaceId } = workspaceRoute.useParams()
  const tracked = useQuery(siteEventsActionsOptions({ path: { workspaceId } }))
  const groups = useEventActionGroups()
  const own = (tracked.data?.actions ?? []).filter((action) => !isSystemEvent(action))
  return codeGroups(groups([...TRIGGER_EVENTS, ...own]))
}
