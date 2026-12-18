import { expect, test } from 'vitest'

import { emptyGroup } from '../../components/conditions/condition.ts'
import { stepId } from '../../test/payloads.ts'
import type { BranchConditionDraft, BranchStep, SplitStep } from './definition.ts'
import { canAddPath, canRemovePath, forkError, weightSum } from './forkRules.ts'

const VIP: BranchConditionDraft = {
  kind: 'group',
  combinator: 'and',
  entries: [{ kind: 'tag', name: 'vip', operator: 'has' }],
}

// A Condition still being typed: an event test whose count is blank.
const TYPING: BranchConditionDraft = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'event',
      selection: { kind: 'customer', action: 'order.created' },
      operator: 'atLeast',
    },
  ],
}

// A Branch whose listed paths hold these Conditions as the builder leaves them, with no Steps.
function branch(...conditions: BranchConditionDraft[]): BranchStep {
  return {
    id: stepId(20),
    kind: 'branch',
    paths: conditions.map((condition, i) => ({ id: stepId(30 + i), condition, steps: [] })),
    otherwise: { id: stepId(21), steps: [] },
    unknown: null,
  }
}

// A Split whose paths have these weights as typed, with no Steps.
function split(...weights: (number | null)[]): SplitStep {
  return {
    id: stepId(20),
    kind: 'split',
    conversionWindowDays: 7,
    paths: weights.map((weight, i) => ({ id: stepId(30 + i), weight, steps: [] })),
  }
}

test("a Branch's error is its first path without a complete Condition, by its place", () => {
  expect(forkError(branch(VIP, VIP))).toBeNull()
  expect(forkError(branch(TYPING, VIP))).toEqual({ kind: 'condition', index: 0 })
  expect(forkError(branch(VIP, emptyGroup))).toEqual({ kind: 'condition', index: 1 })
})

test("a Split's error is a weight that is blank or below 1, before weights that miss 100", () => {
  expect(forkError(split(30, 70))).toBeNull()
  expect(forkError(split(100, 0))).toEqual({ kind: 'weight', index: 1 })
  expect(forkError(split(null, 50))).toEqual({ kind: 'weight', index: 0 })
  expect(forkError(split(50.5, 49.5))).toEqual({ kind: 'weight', index: 0 })
  expect(forkError(split(50, 49))).toEqual({ kind: 'sum', sum: 99 })
  expect(forkError(split(60, 41))).toEqual({ kind: 'sum', sum: 101 })
})

// A Split of two paths with the Conversion window as typed.
const withWindow = (days: number | null): SplitStep => ({
  ...split(30, 70),
  conversionWindowDays: days,
})

test("a Split's error is a Conversion window outside 1 to 30 days or blank", () => {
  expect(forkError(withWindow(1))).toBeNull()
  expect(forkError(withWindow(30))).toBeNull()
  expect(forkError(withWindow(0))).toEqual({ kind: 'window' })
  expect(forkError(withWindow(31))).toEqual({ kind: 'window' })
  expect(forkError(withWindow(null))).toEqual({ kind: 'window' })
})

test("a Split's weights sum with a blank one counting nothing", () => {
  expect(weightSum(split(null, 30, 20).paths)).toBe(50)
})

test('a path is added to a Branch up to ten with otherwise, and to a Split up to ten', () => {
  expect(canAddPath(branch(...Array.from({ length: 8 }, () => VIP)))).toBe(true)
  expect(canAddPath(branch(...Array.from({ length: 9 }, () => VIP)))).toBe(false)
  expect(canAddPath(split(...Array<number>(9).fill(10)))).toBe(true)
  expect(canAddPath(split(...Array<number>(10).fill(10)))).toBe(false)
})

test('a Branch keeps one path besides otherwise, and a Split two', () => {
  expect(canRemovePath(branch(VIP))).toBe(false)
  expect(canRemovePath(branch(VIP, VIP))).toBe(true)
  expect(canRemovePath(split(50, 50))).toBe(false)
  expect(canRemovePath(split(50, 25, 25))).toBe(true)
})
