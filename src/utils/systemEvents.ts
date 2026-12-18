import {
  CountSystemEventAction,
  InstanceActivityAction,
  SystemEventAction,
} from '../generated/site/types.gen.ts'
import type { ChannelStateChannel } from '../generated/site/types.gen.ts'
import { systemEventCatalogue } from '../generated/systemEvents.ts'

// The System events of what happens to a Contact (#897), which pickers offer wherever an action
// can start or end something: a Trigger, an exit or goal event, a webhook's subscription.

// What happened to a Contact's Tags and Custom fields.
export const CONTACT_CHANGE_ACTIONS = [
  SystemEventAction.CONTACT_TAGGED,
  SystemEventAction.CONTACT_UNTAGGED,
  SystemEventAction.CONTACT_FIELD_CHANGED,
] as const

// An Enrollment's beginning and its ends (a failed one records none).
export const ENROLLMENT_ACTIONS = [
  SystemEventAction.AUTOMATION_ENROLLED,
  SystemEventAction.AUTOMATION_COMPLETED,
  SystemEventAction.AUTOMATION_GOAL_REACHED,
  SystemEventAction.AUTOMATION_EXITED,
] as const

// A Telegram chat bound to a Contact, one moved to another Contact, and a message a bound Contact
// sent the bot (ADR 0076), a Contact stopping Telegram marketing there (ADR 0077) and one clicking a
// link of a message (ADR 0083).
export const TELEGRAM_ACTIONS = [
  SystemEventAction.TELEGRAM_BOUND,
  SystemEventAction.TELEGRAM_CLICKED,
  SystemEventAction.TELEGRAM_RECEIVED,
  SystemEventAction.TELEGRAM_UNBOUND,
  SystemEventAction.TELEGRAM_UNSUBSCRIBED,
] as const

// A Contact clicking a link of a text (ADR 0083), giving and withdrawing its consent to SMS
// marketing (ADR 0077), a text it sent from its phone (ADR 0076), and whether a text reached its
// phone, as the provider reported it (ADR 0079).
export const SMS_ACTIONS = [
  SystemEventAction.SMS_CLICKED,
  SystemEventAction.SMS_CONFIRMED,
  SystemEventAction.SMS_DELIVERED,
  SystemEventAction.SMS_RECEIVED,
  SystemEventAction.SMS_UNDELIVERED,
  SystemEventAction.SMS_UNSUBSCRIBED,
] as const

// The email engagement a person does, as opposed to the delivery notices: what an Automation may
// start from and a webhook offers first (ADR 0053).
export const EMAIL_ENGAGEMENT_ACTIONS = [
  SystemEventAction.EMAIL_OPENED,
  SystemEventAction.EMAIL_CLICKED,
  SystemEventAction.EMAIL_UNSUBSCRIBED,
] as const

// A Destination's Engagement tracking consent granted or refused (ADR 0120), on each Channel: what
// the person decided, which an Automation may start from.
export const ENGAGEMENT_TRACKING_ACTIONS = [
  SystemEventAction.EMAIL_ENGAGEMENT_TRACKING_DENIED,
  SystemEventAction.EMAIL_ENGAGEMENT_TRACKING_GRANTED,
  SystemEventAction.SMS_ENGAGEMENT_TRACKING_DENIED,
  SystemEventAction.SMS_ENGAGEMENT_TRACKING_GRANTED,
  SystemEventAction.TELEGRAM_ENGAGEMENT_TRACKING_DENIED,
  SystemEventAction.TELEGRAM_ENGAGEMENT_TRACKING_GRANTED,
] as const

const systemActions = new Set<string>(Object.values(SystemEventAction))

// isSystemEvent says whether an action is one the system records rather than a customer's own.
export const isSystemEvent = (action: string): action is SystemEventAction =>
  systemActions.has(action)

type EventUse = 'history' | 'count' | 'rule' | 'start' | 'exit' | 'goal' | 'wait' | 'webhook'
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
const reservedAction =
  /^(email|marketing|contact|automation|telegram|sms|message|onsite_form|audit|needs_attention|suppression|instance_activity)\./i

export function isCustomerEventAction(action: string): boolean {
  return !reservedAction.test(action.trim())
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
