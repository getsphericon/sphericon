import { expect, test } from 'vitest'

import names from '../emailblocksrender/testdata/variableNames.json' with { type: 'json' }
import { typedProperty } from './variableMenu.ts'

const PATHS = ['event.properties.', 'http.coupon.body.']

test.each([
  'event.properties.amount',
  'event.properties.plan-name',
  'event.properties.order.total',
  'http.coupon.body.code',
])('offers %s, a name under a source the message has', (typed) => {
  expect(typedProperty(PATHS, typed)).toBe(typed)
})

test.each([
  'event.properties.',
  'event.properties.card hint',
  'event.properties.a..b',
  'event.properties.1st',
  'awaited.nobody.properties.amount',
  'http.coupon.properties.code',
  'first_name',
])('offers nothing for %s', (typed) => {
  expect(typedProperty(PATHS, typed)).toBeNull()
})

// The server's check reads the same names, so the menu offers none the save refuses.
test.each(names)('takes "$name" as a variable name: $valid', ({ name, valid }) => {
  expect(typedProperty(PATHS, `event.properties.${name}`) !== null).toBe(valid)
})
