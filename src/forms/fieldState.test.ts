import { expect, test } from 'vitest'

import { numberOrNull, shownError } from './fieldState.ts'

const ISSUE = { message: 'Name is too long.', path: ['name'] }

test('a field shows nothing before it is blurred', () => {
  expect(shownError({ errorMap: {}, isBlurred: false, errors: [ISSUE] }, 0)).toBeUndefined()
})

test('a blurred field shows the message of its first schema issue', () => {
  expect(shownError({ errorMap: {}, isBlurred: true, errors: [ISSUE, 'Taken'] }, 0)).toBe(
    'Name is too long.',
  )
})

test("a field shows the server's message as it came", () => {
  expect(shownError({ errorMap: {}, isBlurred: true, errors: ['Address taken'] }, 0)).toBe(
    'Address taken',
  )
})

test('a blurred field without errors shows nothing', () => {
  expect(shownError({ errorMap: {}, isBlurred: true, errors: [] }, 0)).toBeUndefined()
})

test.each([
  [42, 42],
  [0, 0],
  ['', null],
  ['-', null],
])('a NumberInput change of %j is %j in the form', (input, expected) => {
  expect(numberOrNull(input)).toBe(expected)
})
