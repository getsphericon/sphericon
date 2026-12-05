import type * as z from 'zod'

import {
  zFrequencyCapChannel,
  zSendingWindowDay,
  zSendingWindowWeekInput,
  zSiteReplaceSendingRulesInput,
  zWeekday,
} from '../../../generated/site/zod.gen.ts'

// The days of the week, Monday first, and the Channels a Frequency cap counts on, both in the
// contract's order.
export const WEEKDAYS = zWeekday.options
export const CAP_CHANNELS = zFrequencyCapChannel.options

const MINUTES_PER_DAY = 24 * 60
const MINUTES_PER_HOUR = 60

// A period in minutes in the largest unit that divides it: days, hours or minutes.
export function periodIn(minutes: number): { unit: 'days' | 'hours' | 'minutes'; count: number } {
  if (minutes % MINUTES_PER_DAY === 0) {
    return { unit: 'days', count: minutes / MINUTES_PER_DAY }
  }
  if (minutes % MINUTES_PER_HOUR === 0) {
    return { unit: 'hours', count: minutes / MINUTES_PER_HOUR }
  }
  return { unit: 'minutes', count: minutes }
}

// The rules as the form holds them: the replacement's input, which the read is (ADR 0206).
export type SendingRulesValues = z.input<typeof zSiteReplaceSendingRulesInput>
type CapValues = SendingRulesValues['frequencyCaps'][number]
type WindowValues = SendingRulesValues['sendingWindows'][number]

// A cap just added: on SMS for every country, with no maximum and no period until they are given.
export function newCap(): CapValues {
  return { channel: 'sms', country: null, maxMessages: null, periodMinutes: null }
}

// A window just added: on SMS, the one Channel a window holds, for every number until its country
// is chosen, and open every day for the hours of the contract's day as a new window reads it
// (ADR 0203), which a new Workspace's window opens between too. The window itself declares no
// defaults: the server's generator implements none for an object (its week) and gives an enum or a
// nullable reference with one a type of its own.
export function newWindow(): WindowValues {
  const day = zSendingWindowDay.parse({})
  return {
    channel: 'sms',
    country: null,
    days: zSendingWindowWeekInput.parse(
      Object.fromEntries(WEEKDAYS.map((weekday) => [weekday, day])),
    ),
  }
}
