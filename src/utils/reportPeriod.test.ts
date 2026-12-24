import { expect, test } from 'vitest'

import { periodDays, reportPeriodOf, reportPeriodSearch } from './reportPeriod.ts'

const periodIn = (search: Record<string, string>) =>
  reportPeriodOf(reportPeriodSearch('7d').parse(search))

test('a picked range stays, an absent or unreadable one is the default', () => {
  expect(periodIn({ range: '90d' })).toEqual({ range: '90d' })
  expect(periodIn({ range: '1y' })).toEqual({ range: '7d' })
  expect(periodIn({})).toEqual({ range: '7d' })
})

test('two dates are the period, and one alone or an unreadable one is none', () => {
  expect(periodIn({ from: '2026-11-01', to: '2026-11-30' })).toEqual({
    from: '2026-11-01',
    to: '2026-11-30',
  })
  expect(periodIn({ range: '30d', from: '2026-11-01' })).toEqual({ range: '30d' })
  expect(periodIn({ from: '2026-11-31', to: '2026-12-01' })).toEqual({ range: '7d' })
})

test('a period counts both its first and its last day', () => {
  expect(periodDays({ range: '30d' })).toBe(30)
  expect(periodDays({ from: '2026-11-01', to: '2026-11-30' })).toBe(30)
  expect(periodDays({ from: '2026-11-01', to: '2026-11-01' })).toBe(1)
})
