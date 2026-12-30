import { expect, test } from 'vitest'

import { splitTestStanding } from './splitTestStanding.ts'

const AT = '2030-01-01T10:00:00Z'
const VARIANTS = ['a', 'b']

test('a test whose test share is going out has no window yet', () => {
  const going = { testEndsAt: null, winnerVariantId: null, winnerVerdict: null }

  expect(splitTestStanding(going, VARIANTS)).toEqual({ outcome: null, named: null, window: null })
})

test('a test in its window names no winner', () => {
  const running = { testEndsAt: AT, winnerVariantId: null, winnerVerdict: null }

  expect(splitTestStanding(running, VARIANTS)).toEqual({
    outcome: null,
    named: null,
    window: { ended: false, at: AT },
  })
})

// Only a significant lead or a person names a winner, and a pick by hand says nothing of the window.
test.for([
  { verdict: 'significant', named: 'b', window: { ended: true, at: AT } },
  { verdict: 'no_significant_winner', named: null, window: { ended: true, at: AT } },
  { verdict: 'picked_by_hand', named: 'b', window: null },
] as const)('a Winner picked as $verdict', ({ verdict, named, window }) => {
  const picked = { testEndsAt: AT, winnerVariantId: 'b', winnerVerdict: verdict }

  expect(splitTestStanding(picked, VARIANTS)).toEqual({
    outcome: { verdict, place: 1 },
    named,
    window,
  })
})
