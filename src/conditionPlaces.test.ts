// What each place's generated Condition type and schema admit (ADR 0181).
import { expect, test } from 'vitest'

import {
  BranchConditionInput as zBranchConditionInput,
  ElementFilterInput as zElementFilterInput,
  EventFilterInput as zEventFilterInput,
  LineFilterInput as zLineFilterInput,
  RuleConditionInput as zRuleConditionInput,
  RuleConditionNode as zRuleConditionNode,
  RuleConditionNodeInput as zRuleConditionNodeInput,
  SegmentConditionInput as zSegmentConditionInput,
  SegmentConditionNode as zSegmentConditionNode,
  SegmentConditionNodeInput as zSegmentConditionNodeInput,
  WaitForEventConditionInput as zWaitForEventConditionInput,
} from './generated/site-orval/forms.ts'
import type { RuleConditionInput, SegmentConditionInput } from './generated/site-orval/models.ts'

const propertyTest = {
  kind: 'property',
  of: { kind: 'trigger' },
  key: 'plan',
  test: { kind: 'text', operator: 'eq', value: 'pro' },
} as const

const textOperatorOnANumber = {
  kind: 'customField',
  key: 'seats',
  test: { kind: 'number', operator: 'contains', value: 2 },
} as const

test('the generated Condition nodes validate the body of a nested entry', () => {
  const group = { kind: 'group', combinator: 'and' }
  const tag = { kind: 'tag', name: 'vip', operator: 'has' }
  for (const node of [
    zSegmentConditionNode,
    zSegmentConditionNodeInput,
    zRuleConditionNode,
    zRuleConditionNodeInput,
  ]) {
    expect(node.safeParse({ ...group, entries: [tag] }).success).toBe(true)
    expect(node.safeParse({ ...group, entries: [textOperatorOnANumber] }).success).toBe(false)
  }
})

test('an Event property can test a list while its element filter takes only scalar tests', () => {
  const group = { kind: 'group', combinator: 'and' }
  const value = { kind: 'property', test: { kind: 'number', operator: 'gt', value: 1 } }
  const list = {
    kind: 'property',
    key: 'products',
    test: { kind: 'list', filter: { ...group, entries: [value] } },
  }
  const condition = { ...group, entries: [list] }
  const innerList = { ...group, entries: [{ ...group, entries: [list] }] }
  const nestedList = { ...group, entries: [{ ...list, test: { kind: 'list', filter: innerList } }] }

  expect(zEventFilterInput.safeParse(condition).success).toBe(true)
  expect(zLineFilterInput.safeParse(condition).success).toBe(false)
  expect(zEventFilterInput.safeParse(nestedList).success).toBe(false)
  expect(zElementFilterInput.safeParse({ ...group, entries: [value] }).success).toBe(true)
  expect(zElementFilterInput.safeParse(innerList).success).toBe(false)
})

test("a Segment's Condition takes neither a Rule's property test nor a text operator on a number", () => {
  const segment: SegmentConditionInput = {
    kind: 'group',
    combinator: 'and',
    entries: [
      { kind: 'customField', key: 'seats', test: { kind: 'number', operator: 'gte', value: 2 } },
      { kind: 'group', combinator: 'or', entries: [{ kind: 'tag', name: 'vip', operator: 'has' }] },
    ],
  }
  const rule: RuleConditionInput = { kind: 'group', combinator: 'and', entries: [propertyTest] }
  const misplaced: SegmentConditionInput = {
    kind: 'group',
    combinator: 'and',
    // @ts-expect-error a Segment admits no property test of the triggering Event
    entries: [propertyTest],
  }
  const nested: SegmentConditionInput = {
    kind: 'group',
    combinator: 'and',
    // @ts-expect-error not at any depth either
    entries: [{ kind: 'group', combinator: 'or', entries: [propertyTest] }],
  }
  const mistyped: SegmentConditionInput = {
    kind: 'group',
    combinator: 'and',
    // @ts-expect-error contains is a text operator, not a number test's
    entries: [textOperatorOnANumber],
  }

  expect(zSegmentConditionInput.safeParse(segment).success).toBe(true)
  expect(zRuleConditionInput.safeParse(rule).success).toBe(true)
  expect(zSegmentConditionInput.safeParse(misplaced).success).toBe(false)
  expect(zSegmentConditionInput.safeParse(nested).success).toBe(false)
  expect(zSegmentConditionInput.safeParse(mistyped).success).toBe(false)
})

test('an order test is admitted by a Segment, a Rule, a Branch path and a Wait for event, and refused by an Event filter', () => {
  const entries = [
    { kind: 'order', test: { measure: 'count', operator: 'atLeast', times: 2 } },
    { kind: 'order', test: { measure: 'last', when: { kind: 'withinLast', days: 90 } } },
  ]
  const condition = { kind: 'group', combinator: 'and', entries }

  for (const place of [
    zSegmentConditionInput,
    zRuleConditionInput,
    zBranchConditionInput,
    zWaitForEventConditionInput,
  ]) {
    expect(place.safeParse(condition).success).toBe(true)
  }
  expect(zEventFilterInput.safeParse(condition).success).toBe(false)
})
