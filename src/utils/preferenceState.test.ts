import { expect, test } from 'vitest'

import { preferenceState } from './preferenceState.ts'

const broadcasts = { kind: 'broadcasts' } as const
const everything = { kind: 'everything' } as const
const automation = { kind: 'automation', automationId: '1' } as const

test.each([
  ['a received source', broadcasts, 'receiving', false, false, 'receiving'],
  ['a source the person left', broadcasts, 'opted_out', false, false, 'opted_out'],
  ['an Automation of a left Topic', automation, 'receiving', true, false, 'covered'],
  ['a source under the full opt-out', broadcasts, 'receiving', false, true, 'coveredByMarketing'],
  ['an Automation under both', automation, 'receiving', true, true, 'coveredByMarketing'],
  ['a left source under the full opt-out', broadcasts, 'opted_out', false, true, 'opted_out'],
  ['the full opt-out itself', everything, 'opted_out', false, true, 'opted_out'],
] as const)('%s', (...row) => {
  const [, source, state, covered, fullOptOutStands, shown] = row
  expect(preferenceState({ source, state, covered }, fullOptOutStands)).toBe(shown)
})
