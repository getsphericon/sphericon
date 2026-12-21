import {
  AutomationExitAction,
  AutomationGoalAction,
  AutomationStartAction,
  AutomationWaitAction,
  SystemEventAction,
} from '../../generated/site-orval/models.ts'
import type { ChannelStateChannel } from '../../generated/site-orval/models.ts'
import { isInstanceActivity, isSystemEvent, systemEventChannels } from '../../utils/systemEvents.ts'

export const automationEventActions = {
  start: Object.values(AutomationStartAction),
  exit: Object.values(AutomationExitAction),
  goal: Object.values(AutomationGoalAction),
  wait: Object.values(AutomationWaitAction),
}

export type AutomationEventUse = keyof typeof automationEventActions

type SystemAction<U extends AutomationEventUse> = (typeof automationEventActions)[U][number]

export function automationEventSelection<U extends AutomationEventUse>(
  use: U,
  action: string,
  channels?: ChannelStateChannel[],
) {
  const choices: readonly SystemAction<U>[] = automationEventActions[use]
  const system = choices.find((known) => known === action)
  if (system !== undefined) {
    return { kind: 'system' as const, action: system, ...(channels?.length && { channels }) }
  }
  if (isInstanceActivity(action)) {
    return { kind: 'instanceActivity' as const, action }
  }
  return { kind: 'customer' as const, action }
}

export function automationStartSelection(action: string, channels?: ChannelStateChannel[]) {
  return automationEventSelection('start', action, channels)
}

export function automationEventChannels(action: string, use: AutomationEventUse) {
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
