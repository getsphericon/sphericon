import { expect, test } from 'vitest'

import { analyticsRangeParam, overviewRangeParam } from './analyticsRange.ts'

test('a picked window or period stays, an absent or unreadable one is the default', () => {
  expect(analyticsRangeParam.parse('90d')).toBe('90d')
  expect(overviewRangeParam.parse('7d')).toBe('7d')
  expect(analyticsRangeParam.parse('1y')).toBe('7d')
  expect(overviewRangeParam.parse(undefined)).toBe('30d')
})
