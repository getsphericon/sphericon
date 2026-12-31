import { expect, test } from 'vitest'

import type { ElementFilterNode, SegmentCondition } from '../../generated/site-orval/models.ts'
import { i18n } from '../../i18n.ts'
import { and, EMPTY_CONDITION, propertyIs } from '../../test/payloads.ts'
import { conditionText } from './conditionText.ts'
import type { ConditionWords } from './conditionText.ts'

// The words a Condition is written with, the formats as plain as can be: a day as it is, a number as
// it is, an amount as the API writes it after the currency.
const WORDS: ConditionWords = {
  t: i18n.t,
  labelOf: (action) => action,
  formatDay: (day) => day,
  formatNumber: String,
  formatMoney: (amount, currency) => `${currency} ${amount}`,
}

const CASES: [string, SegmentCondition, string][] = [
  ['an empty condition', EMPTY_CONDITION, 'Every contact'],
  [
    'Boolean Event properties use their own operators without a value',
    and({
      kind: 'event',
      selection: { kind: 'system', action: 'email.opened', channels: ['email'] },
      operator: 'atLeast',
      times: 1,
      filter: and(
        { kind: 'property', key: 'machine', test: { kind: 'boolean', operator: 'isFalse' } },
        { kind: 'property', key: 'captured', test: { kind: 'boolean', operator: 'isTrue' } },
      ),
    }),
    'Did "email.opened", where machine is false and captured is true',
  ],
  [
    'the tests of the sources, an unknown kind in its own words',
    and(
      {
        kind: 'source',
        position: 'last',
        test: { kind: 'text', operator: 'eq', value: 'paid_search' },
      },
      { kind: 'source', position: 'first', test: { kind: 'presence', operator: 'notSet' } },
      {
        kind: 'sourceDetail',
        position: 'last',
        detail: 'campaignName',
        test: { kind: 'text', operator: 'neq', value: 'Spring' },
      },
    ),
    'Last source: kind is Paid search and First source: kind is unknown and Last source: campaign name is not "Spring"',
  ],
  [
    'the order tests',
    and(
      { kind: 'order', test: { measure: 'count', operator: 'atLeast', times: 2 } },
      { kind: 'order', test: { measure: 'count', operator: 'atMost', times: 0, withinDays: 90 } },
      { kind: 'order', test: { measure: 'count', operator: 'atMost', times: 1 } },
      {
        kind: 'order',
        test: {
          measure: 'last',
          when: { kind: 'moment', operator: 'before', day: '2026-03-01' },
        },
      },
      { kind: 'order', test: { measure: 'last', when: { kind: 'withinLast', days: 30 } } },
    ),
    'At least 2 Orders and No Orders in the last 90 days and At most 1 Order and Last Order placed is before 2026-03-01 and Last Order placed within the last 30 days',
  ],
  [
    'the revenue tests, in their currency',
    and(
      {
        kind: 'order',
        test: { measure: 'revenue', operator: 'atLeast', amount: '500.00', currency: 'EUR' },
      },
      {
        kind: 'order',
        test: {
          measure: 'revenue',
          operator: 'atMost',
          amount: '10.00',
          currency: 'USD',
          withinDays: 30,
        },
      },
    ),
    'Order revenue at least EUR 500.00 and Order revenue at most USD 10.00 in the last 30 days',
  ],
  [
    'the tests of every other kind, a nested group in brackets',
    and(
      { kind: 'tag', name: 'newsletter', operator: 'has' },
      {
        kind: 'group',
        combinator: 'or',
        entries: [
          {
            kind: 'customField',
            key: 'plan',
            test: { kind: 'text', operator: 'eq', value: 'pro' },
          },
          { kind: 'attribute', attribute: 'city', test: { kind: 'presence', operator: 'set' } },
        ],
      },
      { kind: 'channelState', channel: 'email', operator: 'is', states: ['may_receive'] },
      {
        kind: 'event',
        selection: { kind: 'customer', action: 'viewed_pricing' },
        operator: 'atLeast',
        times: 3,
        withinDays: 30,
      },
    ),
    'Has tag "newsletter" and (plan is "pro" or City is set) and Email state is one of Can receive and Did "viewed_pricing" at least 3 times in the last 30 days',
  ],
  [
    'the line filter of an order test, and the revenue that of Orders with',
    and(
      {
        kind: 'order',
        test: {
          measure: 'count',
          operator: 'atLeast',
          times: 1,
          line: and(propertyIs('sku', 'Y')),
        },
      },
      {
        kind: 'order',
        test: {
          measure: 'revenue',
          operator: 'atLeast',
          amount: '200.00',
          currency: 'EUR',
          line: and(propertyIs('category', 'C')),
        },
      },
    ),
    'At least 1 Order, with a line where sku is "Y" and Revenue of Orders with category is "C" at least EUR 200.00',
  ],
  [
    'the tests that share a list element, apart from those of another list',
    and({
      kind: 'event',
      selection: { kind: 'customer', action: 'purchase' },
      operator: 'atLeast',
      times: 2,
      filter: and(
        {
          kind: 'property',
          key: 'products',
          test: {
            kind: 'list',
            filter: and<ElementFilterNode>(propertyIs('sku', 'Y'), {
              kind: 'group',
              combinator: 'or',
              not: true,
              entries: [
                {
                  kind: 'property',
                  key: 'quantity',
                  test: { kind: 'number', operator: 'lte', value: 1 },
                },
                propertyIs('kind', 'sample'),
              ],
            }),
          },
        },
        {
          kind: 'property',
          key: 'categories',
          test: {
            kind: 'list',
            filter: and({
              kind: 'property',
              test: { kind: 'text', operator: 'eq', value: 'outdoors' },
            }),
          },
        },
      ),
    }),
    'Did "purchase" at least 2 times, where products has an element matching (sku is "Y" and not (quantity less than or equal to 1 or kind is "sample")) and categories has an element matching (Element value is "outdoors")',
  ],
]

test.each(CASES)('writes %s in a line', (_name, condition, line) => {
  expect(conditionText(WORDS, condition)).toBe(line)
})
