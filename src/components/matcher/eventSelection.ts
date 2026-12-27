import {
  AutomationExitAction,
  AutomationGoalAction,
  AutomationStartAction,
  AutomationWaitAction,
  SystemEventAction,
  WorkspaceResultAction,
} from '../../generated/site-orval/models.ts'
import type { ChannelStateChannel } from '../../generated/site-orval/models.ts'
import { eventSelection, isSystemEvent, systemEventChannels } from '../../utils/systemEvents.ts'

export const matcherEventActions = {
  start: Object.values(AutomationStartAction),
  exit: Object.values(AutomationExitAction),
  goal: Object.values(AutomationGoalAction),
  wait: Object.values(AutomationWaitAction),
  result: Object.values(WorkspaceResultAction),
}

// The order Events (ADR 0064). A Result counts them as the shop's server reports them (ADR 0404).
export const ORDER_EVENT_ACTIONS: readonly string[] = [
  'Order Completed',
  'Order Updated',
  'Order Refunded',
  'Order Cancelled',
]

export type MatcherUse = keyof typeof matcherEventActions

type SystemAction<U extends MatcherUse> = (typeof matcherEventActions)[U][number]

export function matcherEventSelection<U extends MatcherUse>(
  use: U,
  action: string,
  channels?: ChannelStateChannel[],
) {
  const choices: readonly SystemAction<U>[] = matcherEventActions[use]
  const selection = eventSelection(choices, action)
  return selection.kind === 'system' && channels?.length ? { ...selection, channels } : selection
}

export function automationStartSelection(action: string, channels?: ChannelStateChannel[]) {
  return matcherEventSelection('start', action, channels)
}

export function matcherEventChannels(action: string, use: MatcherUse) {
  if (!isSystemEvent(action)) {
    return { required: false, channels: [] }
  }
  const applicable = systemEventChannels(action)
  const allowed = systemEventChannels(action, use)
  if (use === 'start' && action === SystemEventAction.messageundelivered) {
    return { required: true, channels: allowed }
  }
  return applicable.length > 1
    ? { required: allowed.length < applicable.length, channels: allowed }
    : { required: false, channels: [] }
}
