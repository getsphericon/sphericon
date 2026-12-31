import { expect, test } from 'vitest'

import { mergeChoice } from './mergeChoice.ts'

test.each([
  ['a', 'b', true, false, true],
  ['b', 'a', false, true, false],
] as const)(
  'keeping %s makes the chosen keys relative to %s',
  (survivor, otherId, takeEmail, takePhone, takeSubjectId) => {
    const choice = mergeChoice('a', 'b', survivor, { email: 'b', phone: 'a', subjectId: 'b' })
    expect(choice).toEqual({ otherId, takeEmail, takePhone, takeSubjectId })
  },
)
