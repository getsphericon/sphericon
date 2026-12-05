import { expect, test } from 'vitest'

import { periodIn } from './sendingRules.ts'

test('a period reads in the largest unit that divides it', () => {
  expect([periodIn(10080), periodIn(120), periodIn(90)]).toEqual([
    { unit: 'days', count: 7 },
    { unit: 'hours', count: 2 },
    { unit: 'minutes', count: 90 },
  ])
})
