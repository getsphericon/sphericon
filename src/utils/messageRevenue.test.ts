import { createElement } from 'react'
import { expect, test } from 'vitest'

import { RevenuePerRecipientFigure } from '../components/RevenuePerRecipientFigure.tsx'
import type { MessageRevenue, RevenuePerRecipient } from '../generated/site/types.gen.ts'
import { formatMessageRevenue, messageRevenueCells } from './messageRevenue.tsx'

const CREDITED: MessageRevenue = { reportingCurrency: 'USD', orders: 4, amount: 12_000 }
// Before the first order sets the Reporting currency every figure is zero.
const UNSET: MessageRevenue = { reportingCurrency: null, orders: 0, amount: 0 }

test('the net revenue is shown in the Reporting currency, and none while it is unset', () => {
  expect(formatMessageRevenue(CREDITED, 'en-US')).toBe('$120.00')
  expect(formatMessageRevenue({ ...CREDITED, orders: 0, amount: 0 }, 'en-US')).toBe('$0.00')
  expect(formatMessageRevenue(UNSET, 'en-US')).toBeNull()
})

const PER_RECIPIENT: RevenuePerRecipient = {
  reportingCurrency: 'USD',
  amount: 12_000,
  trackedMessages: 4,
  value: 3000,
  creditClosesAt: null,
}

test('a list row shows the orders and the revenue, and a hyphen for each while there is no figure', () => {
  expect(messageRevenueCells({ revenue: CREDITED }, 'en-US')).toMatchObject({
    orders: 4,
    revenue: '$120.00',
  })
  expect(messageRevenueCells({ revenue: UNSET }, 'en-US')).toMatchObject({
    orders: '-',
    revenue: '-',
  })
  expect(messageRevenueCells({}, 'en-US')).toMatchObject({ orders: '-', revenue: '-' })
})

test('a list row draws its revenue per recipient with the one component of the figure, with or without one', () => {
  const cells = messageRevenueCells(
    { revenue: CREDITED, revenuePerRecipient: PER_RECIPIENT },
    'en-US',
  )
  const none = messageRevenueCells({ revenue: CREDITED }, 'en-US')

  expect(cells.perRecipient).toEqual(
    createElement(RevenuePerRecipientFigure, { figure: PER_RECIPIENT }),
  )
  expect(none.perRecipient).toEqual(createElement(RevenuePerRecipientFigure, { figure: undefined }))
})
