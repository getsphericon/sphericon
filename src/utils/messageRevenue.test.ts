import { expect, test } from 'vitest'

import type { MessageRevenue } from '../generated/site/types.gen.ts'
import { formatMessageRevenue, messageRevenueCells } from './messageRevenue.ts'

const CREDITED: MessageRevenue = { reportingCurrency: 'USD', orders: 4, amount: 12_000 }
// Before the first order sets the Reporting currency every figure is zero.
const UNSET: MessageRevenue = { reportingCurrency: null, orders: 0, amount: 0 }

test('the net revenue is shown in the Reporting currency, and none while it is unset', () => {
  expect(formatMessageRevenue(CREDITED, 'en-US')).toBe('$120.00')
  expect(formatMessageRevenue({ ...CREDITED, orders: 0, amount: 0 }, 'en-US')).toBe('$0.00')
  expect(formatMessageRevenue(UNSET, 'en-US')).toBeNull()
})

test('a list row shows the orders and the revenue, and a hyphen for each while there is no figure', () => {
  expect(messageRevenueCells(CREDITED, 'en-US')).toEqual({ orders: 4, revenue: '$120.00' })
  expect(messageRevenueCells(UNSET, 'en-US')).toEqual({ orders: '-', revenue: '-' })
  expect(messageRevenueCells(undefined, 'en-US')).toEqual({ orders: '-', revenue: '-' })
})
