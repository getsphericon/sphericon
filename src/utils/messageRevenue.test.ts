import { expect, test } from 'vitest'

import type { MessageRevenue } from '../generated/site-orval/models.ts'
import { formatMessageRevenue } from './messageRevenue.ts'

const CREDITED: MessageRevenue = { reportingCurrency: 'USD', orders: 4, amount: '120.00' }
// Before the first order sets the Reporting currency every figure is zero.
const UNSET: MessageRevenue = { reportingCurrency: null, orders: 0, amount: '0.00' }

test('the net revenue is shown in the Reporting currency, and none while it is unset', () => {
  expect(formatMessageRevenue(CREDITED, 'en-US')).toBe('$120.00')
  expect(formatMessageRevenue({ ...CREDITED, orders: 0, amount: '0.00' }, 'en-US')).toBe('$0.00')
  expect(formatMessageRevenue(UNSET, 'en-US')).toBeNull()
})
