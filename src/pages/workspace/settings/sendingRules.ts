import type * as z from 'zod'

import {
  zFrequencyCapChannel,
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

// A window just added: open every day from 08:00 to 20:00, the hours a new Workspace starts with,
// until its country is chosen.
export function newWindow(): WindowValues {
  const day = { open: true, opens: '08:00', closes: '20:00' }
  return {
    channel: 'sms',
    country: null,
    days: {
      monday: day,
      tuesday: day,
      wednesday: day,
      thursday: day,
      friday: day,
      saturday: day,
      sunday: day,
    },
  }
}
