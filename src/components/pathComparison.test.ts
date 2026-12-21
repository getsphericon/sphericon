import { omit } from 'es-toolkit'
import { expect, test } from 'vitest'

import type { PathComparison } from '../generated/site-orval/models.ts'
import type { ComparisonView } from './pathComparison.ts'
import { comparisonView, significantDirection } from './pathComparison.ts'

const SIDE = { count: 400, successes: 40, value: 0.1 }

function comparison(overrides: Partial<PathComparison>): PathComparison {
  return {
    figure: 'goal_rate',
    control: { pathId: 'control', ...SIDE },
    path: { pathId: 'variant', ...SIDE },
    difference: 0.006,
    lower: -0.02,
    upper: 0.032,
    status: 'not_significant',
    ...overrides,
  }
}

const READINGS: {
  name: string
  overrides: Partial<PathComparison>
  status: ComparisonView['status']
  direction: ComparisonView['direction']
  color: ComparisonView['color']
}[] = [
  {
    name: 'collecting',
    overrides: { status: 'collecting' },
    status: 'collecting',
    direction: undefined,
    color: 'gray',
  },
  {
    name: 'not significant',
    overrides: {},
    status: 'not_significant',
    direction: undefined,
    color: 'gray',
  },
  {
    name: 'significantly better',
    overrides: { status: 'significant', direction: 'better' },
    status: 'significant',
    direction: 'better',
    color: 'teal',
  },
  {
    name: 'significantly worse',
    overrides: { status: 'significant', direction: 'worse' },
    status: 'significant',
    direction: 'worse',
    color: 'red',
  },
]

test.each(READINGS)(
  'reads $name as its badge and colour',
  ({ overrides, status, direction, color }) => {
    expect(comparisonView(comparison(overrides))).toEqual(
      expect.objectContaining({ status, direction, color }),
    )
  },
)

test('a direction counts only once the difference is significant', () => {
  expect(significantDirection(comparison({ status: 'collecting', direction: 'better' }))).toBe(
    undefined,
  )
  expect(significantDirection(comparison({ status: 'significant', direction: 'worse' }))).toBe(
    'worse',
  )
})

test('has the estimate in points, and the interval its bounds, for a rate', () => {
  expect(comparisonView(comparison({}))).toMatchObject({
    measure: 'points',
    interval: { lower: -0.02, upper: 0.032 },
  })
})

test('has the Revenue per recipient difference as an amount', () => {
  expect(comparisonView(comparison({ figure: 'revenue_per_recipient' })).measure).toBe('amount')
})

test('has no interval while a bound is absent', () => {
  expect(comparisonView(omit(comparison({}), ['lower'])).interval).toBeNull()
  expect(comparisonView(omit(comparison({}), ['upper'])).interval).toBeNull()
})
