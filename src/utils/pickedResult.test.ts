import { expect, test } from 'vitest'

import { pickedResult } from './pickedResult.ts'

const results = [{ id: '1' }, { id: '2' }]

test.each([
  ['the Result its link names', '2', '2'],
  ['the first Result when the one its link names is gone', '7', '1'],
])('a shared link shows %s', (_, chosen, picked) => {
  expect(pickedResult(results, chosen)?.id).toBe(picked)
})
