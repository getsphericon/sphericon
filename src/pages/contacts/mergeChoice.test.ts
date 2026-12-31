import { expect, test } from 'vitest'

import { mergeChoice } from './mergeChoice.ts'

test.each([
  {
    survivor: 'a',
    expected: { otherId: 'b', takeEmail: true, takePhone: false, takeSubjectId: true },
  },
  {
    survivor: 'b',
    expected: { otherId: 'a', takeEmail: false, takePhone: true, takeSubjectId: false },
  },
])(
  'keeping $survivor makes the chosen keys relative to the other contact',
  ({ survivor, expected }) => {
    const choice = mergeChoice(['a', 'b'], survivor, { email: 'b', phone: 'a', subjectId: 'b' })
    expect(choice).toEqual(expected)
  },
)
