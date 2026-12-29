import type * as z from 'zod'

import type { SiteReplaceSendingRulesInput as zSiteReplaceSendingRulesInput } from '../../../generated/site-orval/forms.ts'
import {
  FrequencyCapChannel as zFrequencyCapChannel,
  SendingWindowChannel as zSendingWindowChannel,
  SendingWindowDay as zSendingWindowDay,
  SendingWindowWeekInput as zSendingWindowWeekInput,
  Weekday as zWeekday,
} from '../../../generated/site-orval/forms.ts'
import type { SendingWindowWeek, Weekday } from '../../../generated/site-orval/models.ts'

// The days of the week, Monday first, and the Channels a Frequency cap counts on and a Sending
// window holds, all in the contract's order.
export const WEEKDAYS = zWeekday.options
export const CAP_CHANNELS = zFrequencyCapChannel.options
export const WINDOW_CHANNELS = zSendingWindowChannel.options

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

// A window just added: on SMS until another Channel is chosen, for every number until its country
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

// A run of consecutive open days of a window with the same hours, Monday first: `first` and `last`
// are the same day when the run is one day long.
export interface DayRun {
  first: Weekday
  last: Weekday
  opens: string
  closes: string
}

// The open days of a window's week as runs of consecutive days with the same hours, so a week that
// opens alike Monday to Friday reads as one run, not five days.
export function dayRuns(week: SendingWindowWeek): DayRun[] {
  const runs: DayRun[] = []
  // The run the day before belongs to; a closed day ends it.
  let run: DayRun | undefined
  for (const day of WEEKDAYS) {
    const { open, opens, closes } = week[day]
    if (!open) {
      run = undefined
    } else if (run?.opens === opens && run.closes === closes) {
      run.last = day
    } else {
      run = { first: day, last: day, opens, closes }
      runs.push(run)
    }
  }
  return runs
}
