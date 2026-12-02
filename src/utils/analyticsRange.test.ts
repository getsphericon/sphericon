import { expect, test } from 'vitest'

import { analyticsRangeParam, analyticsSearch, overviewRangeParam } from './analyticsRange.ts'

test('a URL that names the default window or period reads as the absent param', () => {
  expect(analyticsRangeParam.parse('7d')).toBeUndefined()
  expect(overviewRangeParam.parse('30d')).toBeUndefined()
})

test('a picked window or period stays, an unreadable one is the absent param', () => {
  expect(analyticsRangeParam.parse('90d')).toBe('90d')
  expect(overviewRangeParam.parse('7d')).toBe('7d')
  expect(analyticsRangeParam.parse('1y')).toBeUndefined()
  expect(overviewRangeParam.parse(undefined)).toBeUndefined()
})

test('a link into analytics leaves the default window out', () => {
  expect(analyticsSearch('7d')).toEqual({ range: undefined })
  expect(analyticsSearch('30d')).toEqual({ range: '30d' })
  expect(analyticsSearch(undefined)).toEqual({ range: undefined })
})
