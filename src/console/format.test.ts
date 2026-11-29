import { expect, test } from 'vitest'

import { formatLongDate } from './format.ts'

// The Staff console keeps the Instance's language ("en" here) and the browser's zone.
test('the Staff console writes dates in the Instance language', () => {
  expect(formatLongDate('2026-12-31T12:00:00')).toBe('December 31, 2026')
})
