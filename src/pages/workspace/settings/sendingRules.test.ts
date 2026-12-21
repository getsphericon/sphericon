import { expect, test } from 'vitest'

import type { SendingWindowDay } from '../../../generated/site-orval/models.ts'
import { dayRuns, periodIn } from './sendingRules.ts'

test('a period reads in the largest unit that divides it', () => {
  expect([periodIn(10080), periodIn(120), periodIn(90)]).toEqual([
    { unit: 'days', count: 7 },
    { unit: 'hours', count: 2 },
    { unit: 'minutes', count: 90 },
  ])
})

const day = (opens: string, closes: string): SendingWindowDay => ({ open: true, opens, closes })
const closed: SendingWindowDay = { open: false, opens: '08:00', closes: '20:00' }

test('the open days of a window read as runs of consecutive days with the same hours', () => {
  const weekdays = day('08:00', '20:00')
  expect(
    dayRuns({
      monday: weekdays,
      tuesday: weekdays,
      wednesday: weekdays,
      thursday: closed,
      friday: weekdays,
      saturday: day('10:00', '18:00'),
      sunday: day('10:00', '18:00'),
    }),
  ).toEqual([
    { first: 'monday', last: 'wednesday', opens: '08:00', closes: '20:00' },
    { first: 'friday', last: 'friday', opens: '08:00', closes: '20:00' },
    { first: 'saturday', last: 'sunday', opens: '10:00', closes: '18:00' },
  ])
})
