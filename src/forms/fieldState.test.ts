import { expect, test } from 'vitest'

import { numberOrNull, shownError } from './fieldState.ts'

const ISSUE = { message: 'Name is too long.', path: ['name'] }

test('a field shows the message of its first schema issue', () => {
  expect(shownError({ errors: [ISSUE, 'Taken'] })).toBe('Name is too long.')
})

test("a field shows the server's message as it came", () => {
  expect(shownError({ errors: ['Address taken'] })).toBe('Address taken')
})

test('a field without errors shows nothing', () => {
  expect(shownError({ errors: [] })).toBeUndefined()
})

test.each([
  [42, 42],
  [0, 0],
  ['', null],
  ['-', null],
])('a NumberInput change of %j is %j in the form', (input, expected) => {
  expect(numberOrNull(input)).toBe(expected)
})
