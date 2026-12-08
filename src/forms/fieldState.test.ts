import { expect, test, vi } from 'vitest'

import { blurOf, numberOrNull, shownError } from './fieldState.ts'

const ISSUE = { message: 'Name is too long.', path: ['name'] }

test('a field shows nothing before it is touched', () => {
  expect(shownError({ isTouched: false, errors: [ISSUE] })).toBeUndefined()
})

test('a touched field shows the message of its first schema issue', () => {
  expect(shownError({ isTouched: true, errors: [ISSUE, 'Taken'] })).toBe('Name is too long.')
})

test("a field shows the server's message as it came", () => {
  expect(shownError({ isTouched: true, errors: ['Address taken'] })).toBe('Address taken')
})

test('a touched field without errors shows nothing', () => {
  expect(shownError({ isTouched: true, errors: [] })).toBeUndefined()
})

// A blur of a field never changed would touch it, and its error would come up under the press
// that took the focus away (#2284).
test('the blur of a field never changed does not reach the form', () => {
  const handleBlur = vi.fn<() => void>()
  blurOf({ state: { meta: { isDirty: false } }, handleBlur })()
  expect(handleBlur).not.toHaveBeenCalled()
})

test('the blur of a changed field reaches the form', () => {
  const handleBlur = vi.fn<() => void>()
  blurOf({ state: { meta: { isDirty: true } }, handleBlur })()
  expect(handleBlur).toHaveBeenCalledWith()
})

test.each([
  [42, 42],
  [0, 0],
  ['', null],
  ['-', null],
])('a NumberInput change of %j is %j in the form', (input, expected) => {
  expect(numberOrNull(input)).toBe(expected)
})
