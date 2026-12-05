import { expect, test } from 'vitest'

import { numberOrNull, shownError } from './fieldState.ts'

const ISSUE = { message: 'Name is too long.', path: ['name'] }

test('a field shows nothing before it is touched or a submit was tried', () => {
  expect(shownError({ isTouched: false, errors: [ISSUE] }, false)).toBeUndefined()
})

test('a touched field shows the message of its first schema issue', () => {
  expect(shownError({ isTouched: true, errors: [ISSUE, 'Taken'] }, false)).toBe('Name is too long.')
})

test('a submit shows the error of a field not touched yet', () => {
  expect(shownError({ isTouched: false, errors: [ISSUE] }, true)).toBe('Name is too long.')
})

test("a field shows the server's message as it came", () => {
  expect(shownError({ isTouched: true, errors: ['Address taken'] }, false)).toBe('Address taken')
})

test('a touched field without errors shows nothing', () => {
  expect(shownError({ isTouched: true, errors: [] }, true)).toBeUndefined()
})

test.each([
  [42, 42],
  [0, 0],
  ['', null],
  ['-', null],
])('a NumberInput change of %j is %j in the form', (input, expected) => {
  expect(numberOrNull(input)).toBe(expected)
})
