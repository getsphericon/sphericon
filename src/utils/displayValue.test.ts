import { expect, test } from 'vitest'

import { displayValue } from './displayValue.ts'

test.each([
  ['shows a string as it is', 'Berlin', 'Berlin'],
  [
    'shows a richer value as compact JSON',
    { plan: 'pro', seats: [1, 2], active: true },
    '{"plan":"pro","seats":[1,2],"active":true}',
  ],
  ['shows a number as its digits', 42, '42'],
  ['has nothing to show for an empty string', '', undefined],
  ['has nothing to show for null', null, undefined],
])('%s', (_, value, expected) => {
  const shown = displayValue(value)

  expect(shown).toBe(expected)
})
