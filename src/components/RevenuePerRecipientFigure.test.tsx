import { expect, test } from 'vitest'

import type { RevenuePerRecipient } from '../generated/site-orval/models.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { RevenuePerRecipientFigure } from './RevenuePerRecipientFigure.tsx'

// 15.00 USD over four tracked messages, whose credit closed long ago.
const CLOSED: RevenuePerRecipient = {
  reportingCurrency: 'USD',
  amount: '15.00',
  trackedMessages: 4,
  value: 3.75,
  creditClosesAt: '2026-01-06T09:30:00Z',
}

test('says the figure is still accruing until its credit closes', async () => {
  const open = { ...CLOSED, creditClosesAt: '2999-05-04T09:30:00Z' }
  const screen = await renderWithProviders(<RevenuePerRecipientFigure figure={open} />)
  await expect.element(screen.getByText('$3.75', { exact: true })).toBeVisible()
  await expect.element(screen.getByText(/Still accruing until .*2999/)).toBeVisible()
})
