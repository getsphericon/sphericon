import type { RuleGroupType } from 'react-querybuilder'
import { expect, test } from 'vitest'

import { MessageEngagement as zMessageEngagement } from '../../generated/site-orval/forms.ts'
import { MomentOperator } from '../../generated/site-orval/models.ts'
import type {
  BranchConditionInput,
  EventFilterInput,
  EventLeaf,
  RuleConditionInput,
  SegmentCondition,
  SegmentConditionInput,
} from '../../generated/site-orval/models.ts'
import { and } from '../../test/payloads.ts'
import {
  emptyGroup,
  eventCount,
  eventPresets,
  subjectless,
  ruleAt,
  ruleTestsOpen,
  testsOpen,
  toCondition,
  toDraft,
  toQuery,
  withinLastOperator,
} from './condition.ts'
import type { ConditionDraft } from './condition.ts'

// Every leaf a Segment's Condition admits, nested and negated.
const segment: SegmentConditionInput = {
  kind: 'group',
  combinator: 'or',
  not: true,
  entries: [
    {
      kind: 'attribute',
      attribute: 'email',
      test: { kind: 'text', operator: 'contains', value: 'acme' },
    },
    { kind: 'attribute', attribute: 'city', test: { kind: 'presence', operator: 'notSet' } },
    { kind: 'birthday', test: { kind: 'withinLast', days: 7 } },
    { kind: 'tag', name: 'vip', operator: 'doesNotHave' },
    { kind: 'channelState', channel: 'telegram', operator: 'isNot', states: ['none'] },
    {
      kind: 'channelState',
      channel: 'email',
      operator: 'is',
      states: ['opted_out', 'suppressed'],
    },
    {
      kind: 'engagementTracking',
      channel: 'email',
      test: { kind: 'text', operator: 'eq', value: 'denied' },
    },
    {
      kind: 'engagementTracking',
      channel: 'telegram',
      test: { kind: 'presence', operator: 'notSet' },
    },
    {
      kind: 'group',
      combinator: 'and',
      entries: [
        { kind: 'customField', key: 'plan', test: { kind: 'text', operator: 'eq', value: 'pro' } },
        { kind: 'customField', key: 'seats', test: { kind: 'number', operator: 'gte', value: 10 } },
        { kind: 'customField', key: 'renews_at', test: { kind: 'presence', operator: 'set' } },
        {
          kind: 'event',
          selection: { kind: 'customer', action: 'purchase' },
          operator: 'atLeast',
          times: 3,
          withinDays: 7,
        },
        { kind: 'order', test: { measure: 'count', operator: 'atLeast', times: 2 } },
        { kind: 'order', test: { measure: 'count', operator: 'atMost', times: 0, withinDays: 90 } },
        { kind: 'order', test: { measure: 'last', when: { kind: 'withinLast', days: 30 } } },
        {
          kind: 'order',
          test: { measure: 'revenue', operator: 'atLeast', amount: '500.00', currency: 'EUR' },
        },
        {
          kind: 'order',
          test: {
            measure: 'revenue',
            operator: 'atMost',
            amount: '0.00',
            currency: 'USD',
            withinDays: 7,
          },
        },
      ],
    },
  ],
}

// A Rule's Condition adds the test of the triggering Event's property, its key a field of its own.
const rule: RuleConditionInput = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'property',
      of: { kind: 'trigger' },
      key: 'url',
      test: { kind: 'text', operator: 'beginsWith', value: '/pricing' },
    },
    {
      kind: 'property',
      of: { kind: 'trigger' },
      key: 'order.total',
      test: { kind: 'number', operator: 'lt', value: 2.5 },
    },
    {
      kind: 'property',
      of: { kind: 'trigger' },
      key: 'coupon',
      test: { kind: 'presence', operator: 'set' },
    },
    { kind: 'customField', key: 'email', test: { kind: 'text', operator: 'neq', value: 'x' } },
    { kind: 'attribute', attribute: 'email', test: { kind: 'text', operator: 'neq', value: 'x' } },
    {
      kind: 'engagementTracking',
      channel: 'sms',
      test: { kind: 'text', operator: 'neq', value: 'granted' },
    },
  ],
}

test("a Segment's Condition survives the walk to the query builder and back as the same tree", () => {
  const back = toDraft(toQuery(segment))

  expect(back).toEqual(segment)
  expect(toCondition(back, 'segment')).toEqual(segment)
})

test('the tests of the first and the last source survive the walk, each on its own field', () => {
  const sources: SegmentConditionInput = and(
    { kind: 'source', position: 'first', test: { kind: 'text', operator: 'neq', value: 'direct' } },
    { kind: 'source', position: 'last', test: { kind: 'presence', operator: 'notSet' } },
    {
      kind: 'sourceDetail',
      position: 'last',
      detail: 'utmSource',
      test: { kind: 'text', operator: 'contains', value: 'goo' },
    },
    {
      kind: 'sourceDetail',
      position: 'first',
      detail: 'referrer',
      test: { kind: 'presence', operator: 'set' },
    },
  )

  const back = toDraft(toQuery(sources))

  expect(back).toEqual(sources)
  expect(toCondition(back, 'segment')).toEqual(sources)
})

test("a Rule's Condition survives the walk too, a property's key and a Custom field named like an attribute kept apart", () => {
  const back = toDraft(toQuery(rule))

  expect(back).toEqual(rule)
  expect(toCondition(back, 'rule')).toEqual(rule)
})

// A Branch path's Condition adds the test of the Enrollment's own message (ADR 0122), "did not open"
// being its negation.
const branch: BranchConditionInput = {
  kind: 'group',
  combinator: 'or',
  entries: [
    { kind: 'stepMessage', step: 'f2b0c1d4-0000-4000-8000-000000000001', engagement: 'clicked' },
    {
      kind: 'group',
      combinator: 'and',
      not: true,
      entries: [
        { kind: 'stepMessage', step: 'f2b0c1d4-0000-4000-8000-000000000002', engagement: 'opened' },
      ],
    },
    { kind: 'tag', name: 'vip', operator: 'has' },
  ],
}

test("a Branch path's test of the Enrollment's own message survives the walk, and only a Branch takes it", () => {
  const back = toDraft(toQuery(branch))

  expect(back).toEqual(branch)
  expect(toCondition(back, 'branch')).toEqual(branch)
  expect(toCondition(back, 'rule')).toBeUndefined()
})

// A test of the Event an earlier Wait for event arrived on (ADR 0136, ADR 0181): the Wait for
// event's name and the property's key each in a field of their own, beside a test of the Event the
// Enrollment began with.
const awaited: BranchConditionInput = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'property',
      of: { kind: 'awaited', name: 'purchase' },
      key: 'total',
      test: { kind: 'number', operator: 'gt', value: 100 },
    },
    {
      kind: 'property',
      of: { kind: 'trigger' },
      key: 'total',
      test: { kind: 'number', operator: 'gt', value: 100 },
    },
  ],
}

test("a test of an awaited Event survives the walk as that Wait for event's, and a Rule refuses it", () => {
  const back = toDraft(toQuery(awaited))

  expect(back).toEqual(awaited)
  expect(toCondition(back, 'branch')).toEqual(awaited)
  expect(toCondition(back, 'waitForEvent')).toEqual(awaited)
  expect(toCondition(back, 'rule')).toBeUndefined()
})

// A test of the body an earlier HTTP step kept of its response (ADR 0161, ADR 0181): the step's name
// and the key each in a field of their own.
const response: BranchConditionInput = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'property',
      of: { kind: 'http', name: 'coupon' },
      key: 'code',
      test: { kind: 'text', operator: 'eq', value: 'X1' },
    },
  ],
}

test("a test of an HTTP step's response survives the walk as that step's, and only a Branch takes it", () => {
  const back = toDraft(toQuery(response))

  expect(back).toEqual(response)
  expect(toCondition(back, 'branch')).toEqual(response)
  expect(toCondition(back, 'waitForEvent')).toBeUndefined()
  expect(toCondition(back, 'rule')).toBeUndefined()
})

test('a message test with an engagement it does not know is dropped', () => {
  const draft = toDraft({
    combinator: 'and',
    rules: [
      { field: 'stepMessage:f2b0c1d4-0000-4000-8000-000000000001', operator: 'eq', value: '' },
    ],
  })

  expect(draft.entries).toEqual([])
})

test("a Segment's Condition is no Condition with a property test in it", () => {
  const back = toDraft(toQuery(rule))

  expect(toCondition(back, 'segment')).toBeUndefined()
})

test('a property without a key is no Condition yet', () => {
  const blank = toDraft({
    combinator: 'and',
    rules: [{ field: 'property', operator: 'eq', value: { key: '', value: 'x' } }],
  })

  expect(blank.entries).toEqual([
    {
      kind: 'property',
      of: { kind: 'trigger' },
      test: { kind: 'text', operator: 'eq', value: 'x' },
    },
  ])
  expect(toCondition(blank, 'rule')).toBeUndefined()
})

// A form reset to a draft still being typed (its blank key, count and day) loads it as it is.
test('a draft still being typed loads into the builder as it is', () => {
  const draft: ConditionDraft = {
    kind: 'group',
    combinator: 'and',
    entries: [
      {
        kind: 'property',
        of: { kind: 'trigger' },
        test: { kind: 'text', operator: 'eq', value: 'x' },
      },
      {
        kind: 'event',
        selection: { kind: 'customer', action: 'purchase' },
        operator: 'atLeast',
        withinDays: 7,
      },
      { kind: 'customField', key: 'renews_at', test: { kind: 'moment', operator: 'before' } },
    ],
  }

  expect(toDraft(toQuery(draft))).toEqual(draft)
})

test('a property keyed before its value is typed keeps its key', () => {
  const keyed = toDraft({
    combinator: 'and',
    rules: [{ field: 'property', operator: 'set', value: { key: 'coupon' } }],
  })

  expect(keyed.entries).toEqual([
    {
      kind: 'property',
      of: { kind: 'trigger' },
      key: 'coupon',
      test: { kind: 'presence', operator: 'set' },
    },
  ])
})

test('the empty group becomes an empty query without a negation', () => {
  const query = toQuery(emptyGroup)

  expect(query).toEqual({ id: 'root', combinator: 'and', rules: [] })
})

test('the query builder tree is cleaned: an unknown operator is dropped, a bad combinator falls back to and', () => {
  const query: RuleGroupType = {
    combinator: 'xor',
    rules: [
      { field: 'email', operator: 'regex', value: '.*' },
      { field: 'email', operator: 'gt', value: 3 },
      { field: 'email', operator: 'eq', value: { a: 1 } },
    ],
  }

  const cleaned = toDraft(query)

  expect(cleaned).toEqual({
    kind: 'group',
    combinator: 'and',
    entries: [
      { kind: 'attribute', attribute: 'email', test: { kind: 'text', operator: 'eq', value: '' } },
    ],
  })
})

test("a number typed into a number Custom field's text test is its text", () => {
  const typed = toDraft({
    combinator: 'and',
    rules: [{ field: 'customField:seats', operator: 'eq', value: 12 }],
  })

  expect(typed.entries).toEqual([
    { kind: 'customField', key: 'seats', test: { kind: 'text', operator: 'eq', value: '12' } },
  ])
})

const alone = (field: string, operator: string, value: unknown): RuleGroupType => ({
  combinator: 'and',
  rules: [{ field, operator, value }],
})

const one = (leaf: EventLeaf): SegmentCondition => and(leaf)

test('at least once and at most zero times show as the presets and come back as counts', () => {
  const performed = one({
    kind: 'event',
    selection: { kind: 'customer', action: 'purchase' },
    operator: 'atLeast',
    times: 1,
  })
  const notPerformed = one({
    kind: 'event',
    selection: { kind: 'customer', action: 'purchase' },
    operator: 'atMost',
    times: 0,
    withinDays: 30,
  })

  const performedQuery = toQuery(performed)
  const notPerformedQuery = toQuery(notPerformed)

  expect(performedQuery.rules).toEqual([
    { id: 'root.0', field: 'event:purchase', operator: eventPresets.performed, value: {} },
  ])
  expect(notPerformedQuery.rules).toEqual([
    {
      id: 'root.0',
      field: 'event:purchase',
      operator: eventPresets.notPerformed,
      value: { withinDays: 30 },
    },
  ])
  expect(toDraft(performedQuery)).toEqual(performed)
  expect(toDraft(notPerformedQuery)).toEqual(notPerformed)
})

test('a count operator picked without a count keeps it blank, and the draft is no Condition yet', () => {
  const atLeast = toDraft(alone('event:purchase', 'atLeast', { withinDays: 7 }))
  const atMost = toDraft(alone('event:purchase', 'atMost', ''))
  const typed = toDraft(alone('event:purchase', 'atLeast', { times: 1 }))

  expect(atLeast.entries).toEqual([
    {
      kind: 'event',
      selection: { kind: 'customer', action: 'purchase' },
      operator: 'atLeast',
      withinDays: 7,
    },
  ])
  expect(atMost.entries).toEqual([
    { kind: 'event', selection: { kind: 'customer', action: 'purchase' }, operator: 'atMost' },
  ])
  expect(toCondition(atLeast, 'segment')).toBeUndefined()
  expect(toCondition(atMost, 'segment')).toBeUndefined()
  expect(toCondition(typed, 'segment')).toEqual(
    one({
      kind: 'event',
      selection: { kind: 'customer', action: 'purchase' },
      operator: 'atLeast',
      times: 1,
    }),
  )
})

test('an event rule with a text operator is dropped, and a value out of range is blank', () => {
  const textOperator = toDraft(alone('event:purchase', 'eq', { times: 2 }))
  const negative = toDraft(alone('event:purchase', 'atMost', { times: -1 }))

  expect(textOperator.entries).toEqual([])
  expect(negative.entries).toEqual([
    { kind: 'event', selection: { kind: 'customer', action: 'purchase' }, operator: 'atMost' },
  ])
  expect(eventCount({ times: 2, withinDays: 0 })).toEqual({})
})

test('a number typed as text counts, and a blank one keeps the draft from being a Condition', () => {
  const typed = toDraft(alone('customField:seats', 'lt', '2.5'))
  const blank = toDraft(alone('customField:seats', 'lt', ''))

  expect(typed.entries).toEqual([
    { kind: 'customField', key: 'seats', test: { kind: 'number', operator: 'lt', value: 2.5 } },
  ])
  expect(blank.entries).toEqual([
    { kind: 'customField', key: 'seats', test: { kind: 'number', operator: 'lt' } },
  ])
  expect(toCondition(blank, 'segment')).toBeUndefined()
})

test('a value that is no finite number leaves a number test blank', () => {
  const infinite = toDraft(alone('customField:seats', 'lt', Number.POSITIVE_INFINITY))
  const words = toDraft(alone('customField:seats', 'lt', 'a few'))

  expect(infinite.entries).toEqual([
    { kind: 'customField', key: 'seats', test: { kind: 'number', operator: 'lt' } },
  ])
  expect(toCondition(words, 'segment')).toBeUndefined()
})

const dated = (operator: MomentOperator, day: string): SegmentCondition =>
  and({ kind: 'customField', key: 'renews_at', test: { kind: 'moment', operator, day } })

test.each(Object.values(MomentOperator))(
  'the day picked for %s is the day of the Condition, and loads as it is',
  (operator) => {
    const condition = toCondition(
      toDraft(alone('customField:renews_at', operator, '2026-03-01')),
      'segment',
    )
    const loaded = toQuery(dated(operator, '2026-03-01'))

    expect(condition).toEqual(dated(operator, '2026-03-01'))
    expect(loaded.rules).toEqual([
      { id: 'root.0', field: 'customField:renews_at', operator, value: '2026-03-01' },
    ])
  },
)

test('a value kept from another operator that is no day leaves the day blank', () => {
  const draft = toDraft(alone('customField:renews_at', 'before', '7'))
  const condition = toCondition(draft, 'segment')

  expect(draft.entries).toEqual([
    { kind: 'customField', key: 'renews_at', test: { kind: 'moment', operator: 'before' } },
  ])
  expect(condition).toBeUndefined()
})

test('the birthday takes a moment or a window of days, and a blank one is no Condition yet', () => {
  const within = toDraft({
    combinator: 'and',
    rules: [{ field: 'birthday', operator: withinLastOperator, value: 7 }],
  })
  const noDays = toDraft({
    combinator: 'and',
    rules: [{ field: 'birthday', operator: withinLastOperator, value: '' }],
  })
  const noDay = toDraft({
    combinator: 'and',
    rules: [{ field: 'birthday', operator: 'before', value: '' }],
  })
  const notOnABirthday = toDraft({
    combinator: 'and',
    rules: [{ field: 'birthday', operator: 'eq', value: 'x' }],
  })

  expect(within.entries).toEqual([{ kind: 'birthday', test: { kind: 'withinLast', days: 7 } }])
  expect(noDays.entries).toEqual([{ kind: 'birthday', test: { kind: 'withinLast' } }])
  expect(noDay.entries).toEqual([
    { kind: 'birthday', test: { kind: 'moment', operator: 'before' } },
  ])
  expect(toCondition(noDays, 'segment')).toBeUndefined()
  expect(toCondition(noDay, 'segment')).toBeUndefined()
  expect(notOnABirthday.entries).toEqual([])
})

test('a combinator kept between the rules of the query builder is not a rule', () => {
  const kept = { field: 'customField:seats', operator: 'gte', value: 1 }
  const independent: RuleGroupType = { combinator: 'and', rules: [kept] }
  // react-querybuilder's independent combinators keep the combinator between the rules as text.
  Reflect.set(independent, 'rules', [kept, 'and'])

  expect(toDraft(independent).entries).toEqual([
    { kind: 'customField', key: 'seats', test: { kind: 'number', operator: 'gte', value: 1 } },
  ])
})

test('a rule on a field that names no subject is dropped', () => {
  const unknownField = toDraft(alone('nickname', 'eq', 'Ada'))

  expect(unknownField.entries).toEqual([])
})

test('a Tag rule is dropped unless it is had or not had', () => {
  const tagContains = toDraft(alone('tag', 'contains', 'vip'))
  const tagHad = toDraft(alone('tag', 'has', 'vip'))

  expect(tagContains.entries).toEqual([])
  expect(tagHad.entries).toEqual([{ kind: 'tag', name: 'vip', operator: 'has' }])
})

test('a Channel state rule is dropped until a state is picked, and keeps only the states the contract names', () => {
  const nonePicked = toDraft(alone('channelState:sms', 'is', ''))
  const otherOperator = toDraft(alone('channelState:sms', 'has', ['may_receive']))
  const unknownChannel = toDraft(alone('channelState:push', 'is', ['may_receive']))
  const joined = toDraft(alone('channelState:sms', 'isNot', 'none,may_receive,reachable'))

  expect(nonePicked.entries).toEqual([])
  expect(otherOperator.entries).toEqual([])
  expect(unknownChannel.entries).toEqual([])
  expect(joined.entries).toEqual([
    { kind: 'channelState', channel: 'sms', operator: 'isNot', states: ['none', 'may_receive'] },
  ])
})

test('a property rule is dropped when its operator names no test a property takes, its key with it', () => {
  const before = toDraft(alone('property', 'before', { key: 'paid_at', value: '2026-03-01' }))
  const lastDays = toDraft(alone('property', withinLastOperator, { key: 'paid_at', value: 7 }))
  const counted = toDraft(alone('property', 'atLeast', { key: 'paid_at', value: { times: 1 } }))

  expect(before.entries).toEqual([])
  expect(lastDays.entries).toEqual([])
  expect(counted.entries).toEqual([])
})

test("a Custom field rule is dropped when its operator names no test, an event count's or a Tag's", () => {
  const performed = toDraft(alone('customField:plan', eventPresets.performed, ''))
  const has = toDraft(alone('customField:plan', 'has', 'pro'))

  expect(performed.entries).toEqual([])
  expect(has.entries).toEqual([])
})

// An event test whose filter names what sent the message and tests the link: the filter is the
// rule's value beside the count, and a sent-by test is a rule of its own field in the filter's tree.
const clickFilter: EventFilterInput = {
  kind: 'group',
  combinator: 'and',
  entries: [
    { kind: 'sentBy', sender: 'broadcast', id: '7' },
    {
      kind: 'property',
      key: 'url',
      test: { kind: 'text', operator: 'contains', value: '/pricing' },
    },
  ],
}
const filteredEvent: SegmentConditionInput = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'event',
      selection: { kind: 'system', action: 'message.clicked', channels: ['email'] },
      operator: 'atLeast',
      times: 1,
      filter: clickFilter,
    },
  ],
}

test("an event test's filter survives the walk to the query builder and back", () => {
  const back = toDraft(toQuery(filteredEvent))

  expect(back).toEqual(filteredEvent)
  expect(toCondition(back, 'segment')).toEqual(filteredEvent)
})

test("a filter's sent-by test survives the walk in the Event filter's own builder", () => {
  const back = subjectless(toDraft(toQuery(clickFilter)))

  expect(back).toEqual(clickFilter)
  expect(toCondition(back, 'eventFilter')).toEqual(clickFilter)
})

test('a sent-by test with nothing picked yet is no test', () => {
  const draft = toDraft({
    combinator: 'and',
    rules: [{ field: 'sentBy:automation', operator: 'is', value: '' }],
  })

  expect(draft.entries).toEqual([])
})

test.each([
  [{ kind: 'system', action: 'email.opened', channels: ['email'] }, true],
  [{ kind: 'system', action: 'message.clicked', channels: ['email'] }, false],
  [{ kind: 'customer', action: 'order.placed' }, false],
] satisfies [EventLeaf['selection'], boolean][])(
  'a matcher and a nested Condition test an open for %o: %s',
  (selection, open) => {
    expect(testsOpen({ action: selection.action })).toBe(open)
    expect(
      testsOpen({
        ...emptyGroup,
        entries: [
          {
            ...emptyGroup,
            not: true,
            entries: [{ kind: 'event', selection, operator: 'atMost', times: 0 }],
          },
        ],
      }),
    ).toBe(open)
  },
)

test.each(zMessageEngagement.options)('a Branch or Wait testing a message %s', (engagement) => {
  expect(testsOpen({ kind: 'stepMessage', step: 'welcome', engagement })).toBe(
    engagement === 'opened',
  )
  expect(testsOpen({ kind: 'message', engagement })).toBe(engagement === 'opened')
})

// The builder warns under the rule its leaf becomes, as the Condition warns on the leaf.
test.each([
  [
    {
      kind: 'event',
      selection: { kind: 'system', action: 'email.opened', channels: ['email'] },
      operator: 'atLeast',
      times: 1,
    },
    true,
  ],
  [
    {
      kind: 'event',
      selection: { kind: 'system', action: 'message.clicked', channels: ['email'] },
      operator: 'atLeast',
      times: 1,
    },
    false,
  ],
  [{ kind: 'stepMessage', step: 'welcome', engagement: 'opened' }, true],
  [{ kind: 'stepMessage', step: 'welcome', engagement: 'clicked' }, false],
] satisfies [ConditionDraft['entries'][number], boolean][])(
  'the rule of %j tests an open: %s',
  (leaf, open) => {
    const leaves = toQuery({ ...emptyGroup, entries: [leaf] }).rules.filter(
      (entry) => 'field' in entry,
    )
    expect(leaves.map((entry) => ruleTestsOpen(entry))).toEqual([open])
  },
)

test('the last Order placed before a day is tested by that day', () => {
  const draft = toDraft(alone('order:last', 'before', '2026-03-01'))
  const condition = toCondition(draft, 'segment')
  const loaded = toQuery(condition ?? emptyGroup)

  expect(condition?.entries).toEqual([
    {
      kind: 'order',
      test: {
        measure: 'last',
        when: { kind: 'moment', operator: 'before', day: '2026-03-01' },
      },
    },
  ])
  expect(loaded.rules).toEqual([
    { id: 'root.0', field: 'order:last', operator: 'before', value: '2026-03-01' },
  ])
})

test('an order count with no bound typed keeps the draft from being a Condition, and a text operator on the last Order is dropped', () => {
  const unbound = toDraft(alone('order:count', 'atLeast', {}))
  const textOnLast = toDraft(alone('order:last', 'contains', 'x'))

  expect(unbound.entries).toEqual([
    { kind: 'order', test: { measure: 'count', operator: 'atLeast' } },
  ])
  expect(toCondition(unbound, 'segment')).toBeUndefined()
  expect(textOnLast.entries).toEqual([])
})

// The builder's tree as edits leave it: ids of the rules' own, not of their places, and a sent-by test
// whose sender is not picked yet, which a draft does not hold.
const tag = (id: string) => ({ id, field: 'tag', operator: 'has', value: id })
const unpicked = { id: 'unpicked', field: 'sentBy:broadcast', operator: 'is', value: '' }
const tree: RuleGroupType = {
  id: 'top',
  combinator: 'and',
  rules: [
    unpicked,
    tag('first'),
    { id: 'nested', combinator: 'or', rules: [tag('inner'), unpicked, tag('deep')] },
    tag('last'),
  ],
}

test.each([
  { name: 'a top-level rule', path: 'entries[0].name', named: { id: 'first', path: 'name' } },
  { name: 'a rule after a group', path: 'entries[2]', named: { id: 'last', path: '' } },
  {
    name: 'a rule in a nested group',
    path: 'entries[1].entries[1].test.value',
    named: { id: 'deep', path: 'test.value' },
  },
  {
    name: "a filter's leaf, at the rule that holds the filter",
    path: 'entries[0].filter.entries[3].key',
    named: { id: 'first', path: 'filter.entries[3].key' },
  },
  { name: 'the Condition itself', path: '', named: undefined },
  { name: "a group's own part", path: 'entries[1].combinator', named: undefined },
  { name: 'a place past the last rule', path: 'entries[3].name', named: undefined },
])('a draft path names the rule that edits it: $name', ({ path, named }) => {
  const found = ruleAt(tree, path)

  expect(found).toEqual(named)
})

test('a path follows its rule when the rules change their order', () => {
  const reordered: RuleGroupType = { ...tree, rules: tree.rules.toReversed() }

  const found = ruleAt(reordered, 'entries[0].name')

  expect(found).toEqual({ id: 'last', path: 'name' })
})

// The library's other kind of tree writes the combinators between the rules; no draft holds one.
test('a path counts no combinator written between the rules', () => {
  const [first, second] = [tag('first'), tag('second')]
  const between: RuleGroupType = { id: 'top', combinator: 'and', rules: [first, second] }
  Reflect.set(between, 'rules', [first, 'and', second])

  const found = ruleAt(between, 'entries[1].name')

  expect(found).toEqual({ id: 'second', path: 'name' })
})
