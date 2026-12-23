import {
  CountSystemEventAction,
  InstanceActivityAction,
  ReservedActionPrefix,
  SystemEventAction,
} from '../generated/site-orval/models.ts'
import type { ChannelStateChannel } from '../generated/site-orval/models.ts'
import { systemEventCatalogue } from '../generated/systemEvents.ts'
import { isOneOf } from './oneOf.ts'

const systemActions = new Set<string>(Object.values(SystemEventAction))

// isSystemEvent says whether an action is one the system records rather than a customer's own.
export const isSystemEvent = (action: string): action is SystemEventAction =>
  systemActions.has(action)

// The uses a System event's policy decides, as the generated catalogue names them.
type EventUse = keyof Extract<
  (typeof systemEventCatalogue)[SystemEventAction],
  { uses: object }
>['uses']
interface EventUsePolicy {
  uses?: Record<EventUse, boolean>
  channelUses?: readonly { channel: ChannelStateChannel; uses: Record<EventUse, boolean> }[]
}

// A selection covers all applicable Channels by default. Narrowing requires an explicit Channel.
export function permitsSystemEvent(
  action: SystemEventAction,
  use: EventUse,
  channels: readonly ChannelStateChannel[] = [],
): boolean {
  const policy: EventUsePolicy = systemEventCatalogue[action]
  if (policy.uses) {
    return channels.length === 0 && policy.uses[use]
  }
  const decisions = policy.channelUses ?? []
  return channels.length === 0
    ? decisions.every(({ uses }) => uses[use])
    : channels.every((channel) => decisions.some((p) => p.channel === channel && p.uses[use]))
}

export function systemEventsForUse(use: EventUse): SystemEventAction[] {
  return Object.values(SystemEventAction).filter((action) => permitsSystemEvent(action, use))
}

const countActions = new Set<string>(Object.values(CountSystemEventAction))
const instanceActions = new Set<string>(Object.values(InstanceActivityAction))
const reservedPrefixes = Object.values(ReservedActionPrefix)

export function isCustomerEventAction(action: string): boolean {
  const lowered = action.trim().toLowerCase()
  return !reservedPrefixes.some((prefix) => lowered.startsWith(prefix))
}

export function countableEventActions(observed: readonly string[]): string[] {
  return [
    ...countActions,
    ...observed.filter((action) => isInstanceActivity(action) || isCustomerEventAction(action)),
  ]
}

export function isInstanceActivity(action: string): action is InstanceActivityAction {
  return instanceActions.has(action)
}

// The selection of a picked action: one of the system actions offered, else an instance activity,
// else a customer's own event.
export function eventSelection<S extends string>(systemChoices: readonly S[], action: string) {
  if (isOneOf(systemChoices, action)) {
    return { kind: 'system' as const, action }
  }
  if (isInstanceActivity(action)) {
    return { kind: 'instanceActivity' as const, action }
  }
  return { kind: 'customer' as const, action }
}

export function isCountSystemEvent(action: string): action is CountSystemEventAction {
  return countActions.has(action)
}

export function systemEventChannels(
  action: SystemEventAction,
  use?: EventUse,
): ChannelStateChannel[] {
  const policy: EventUsePolicy = systemEventCatalogue[action]
  return (
    policy.channelUses
      ?.filter(({ uses }) => use === undefined || uses[use])
      .map(({ channel }) => channel) ?? []
  )
}

export function systemEventFilterKinds(
  action: string,
  channels?: readonly ChannelStateChannel[],
): Readonly<Record<string, string>> | undefined {
  if (!isSystemEvent(action)) {
    return undefined
  }
  const policy: {
    filterKinds: Readonly<Record<string, string>>
    filterChannels?: Readonly<Record<string, readonly ChannelStateChannel[]>>
  } = systemEventCatalogue[action]
  const selected = channels ?? systemEventChannels(action)
  return Object.fromEntries(
    Object.entries(policy.filterKinds).filter(([key]) => {
      const permitted = policy.filterChannels?.[key]
      return permitted === undefined || selected.every((channel) => permitted.includes(channel))
    }),
  )
}

// The first-party tracker's page view: a customer's own action the tracker names, not a System
// event, which the app still words.
export const PAGE_VIEW_ACTION = 'page.view'

// An action the app words: a System event's or the first-party page view.
export type WordedAction = SystemEventAction | typeof PAGE_VIEW_ACTION
