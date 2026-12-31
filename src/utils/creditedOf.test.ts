import { expect, test } from 'vitest'

import { withRevenue } from '../test/analyticsPayloads.ts'
import { creditedOf } from './creditedOf.ts'

test('a Channel is credited with its part of the split, and with nothing when the split names none', () => {
  const { current } = withRevenue({
    creditedByChannel: [{ channel: 'sms', credited: '150.50', creditedOrders: 2 }],
  })

  expect(creditedOf(current, 'sms')).toBe(150.5)
  expect(creditedOf(current, 'email')).toBe(0)
})
