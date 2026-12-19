import { expect, test } from 'vitest'

import { isOneOf } from './oneOf.ts'

const tabs = ['accounts', 'channel'] as const

test('isOneOf accepts a member of the set', () => {
  expect(isOneOf(tabs, 'channel')).toBe(true)
})

test('isOneOf refuses what the set does not hold, null and undefined', () => {
  expect(isOneOf(tabs, 'other')).toBe(false)
  expect(isOneOf(tabs, null)).toBe(false)
  expect(isOneOf(tabs, undefined)).toBe(false)
})
