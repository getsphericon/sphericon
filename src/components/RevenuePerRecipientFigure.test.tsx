import { expect, test } from 'vitest'

import type { RevenuePerRecipient } from '../generated/site/types.gen.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { RevenuePerRecipientFigure } from './RevenuePerRecipientFigure.tsx'

// 15.00 USD over four tracked messages, whose credit closed long ago.
const CLOSED: RevenuePerRecipient = {
  reportingCurrency: 'USD',
  amount: 1500,
  trackedMessages: 4,
  value: 375,
  creditClosesAt: '2026-01-06T09:30:00Z',
}

test('shows the value in the Reporting currency with its minor unit', async () => {
  const screen = await renderWithProviders(<RevenuePerRecipientFigure figure={CLOSED} />)
  await expect.element(screen.getByText('$3.75', { exact: true })).toBeVisible()
  await expect.element(screen.getByText(/still accruing/i)).not.toBeInTheDocument()
})

test('shows a hyphen, not a zero, for a figure with no value', async () => {
  const none = { ...CLOSED, reportingCurrency: null, amount: 0, value: null }
  const screen = await renderWithProviders(<RevenuePerRecipientFigure figure={none} />)
  await expect.element(screen.getByText('-', { exact: true })).toBeVisible()
})

test('shows a hyphen for a resource read without the figure', async () => {
  const screen = await renderWithProviders(<RevenuePerRecipientFigure figure={undefined} />)
  await expect.element(screen.getByText('-', { exact: true })).toBeVisible()
})

test('says the figure is still accruing until its credit closes', async () => {
  const open = { ...CLOSED, creditClosesAt: '2999-05-04T09:30:00Z' }
  const screen = await renderWithProviders(<RevenuePerRecipientFigure figure={open} />)
  await expect.element(screen.getByText('$3.75', { exact: true })).toBeVisible()
  await expect.element(screen.getByText(/Still accruing until .*2999/)).toBeVisible()
})
