import { AutomationStartAction } from '../../generated/site/types.gen.ts'
import type {
  AutomationStartSelectionInput,
  ChannelStateChannel,
} from '../../generated/site/types.gen.ts'
import { isInstanceActivity, isSystemEvent, systemEventChannels } from '../../utils/systemEvents.ts'

export function automationStartSelection(
  action: string,
  channels?: ChannelStateChannel[],
): AutomationStartSelectionInput {
  const system = Object.values(AutomationStartAction).find((known) => known === action)
  if (system !== undefined) {
    return { kind: 'system', action: system, ...(channels?.length && { channels }) }
  }
  if (isInstanceActivity(action)) {
    return { kind: 'instanceActivity', action }
  }
  return { kind: 'customer', action }
}

export function automationStartChannels(action: string) {
  if (!isSystemEvent(action)) {
    return { required: false, channels: [] }
  }
  const applicable = systemEventChannels(action)
  const allowed = systemEventChannels(action, 'start')
  return applicable.length > 1
    ? { required: allowed.length < applicable.length, channels: allowed }
    : { required: false, channels: [] }
}
