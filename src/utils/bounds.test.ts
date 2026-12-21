import { expect, test } from 'vitest'
import * as z from 'zod'

import { MaxPerSecond as zMaxPerSecond } from '../generated/site-orval/forms.ts'
import { boundsOf, maxItemsOf, maxLengthOf, maxPageSize, minItemsOf } from './bounds.ts'

test("a contract number's range is its declared bounds", () => {
  expect(boundsOf(z.number().min(3).max(11))).toEqual({ min: 3, max: 11 })
  expect(boundsOf(zMaxPerSecond)).toEqual({
    min: zMaxPerSecond.minValue,
    max: zMaxPerSecond.maxValue,
  })
})

test('a number without a declared bound is refused', () => {
  expect(() => boundsOf(z.number().min(1))).toThrow('the contract declares no range')
  expect(() => boundsOf(z.number().max(1))).toThrow('the contract declares no range')
})

test("a contract list's most items is its declared bound, and a list without one is refused", () => {
  expect(maxItemsOf(z.array(z.string()).max(5))).toBe(5)
  expect(() => maxItemsOf(z.array(z.string()))).toThrow('the contract declares no most items')
})

test("a contract list's fewest items is its declared bound, and a list without one is refused", () => {
  expect(minItemsOf(z.array(z.string()).min(2))).toBe(2)
  expect(() => minItemsOf(z.array(z.string()))).toThrow('the contract declares no fewest items')
})

test("a contract string's longest length is its declared bound, and one without is refused", () => {
  expect(maxLengthOf(z.string().max(64))).toBe(64)
  expect(() => maxLengthOf(z.string())).toThrow('the contract declares no longest length')
})

test("a list query's largest page is the bound its pageSize declares", () => {
  const query = z.object({ pageSize: z.int().gte(1).lte(100).optional().default(25) })
  expect(maxPageSize(query)).toBe(100)
})
