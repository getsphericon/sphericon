import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { openFigure } from '../../test/payloads.ts'
import { renderWithProviders } from '../../test/renderWithProviders.tsx'
import { OpenFigure } from './OpenFigure.tsx'

test('marks an open rate and explains why it has low confidence', async () => {
  const screen = await renderWithProviders(<OpenFigure figure={openFigure(0.25)} percent />)
  await expect.element(screen.getByText('25%', { exact: true })).toBeVisible()
  // The mark is an icon, named by the confidence for assistive technology, and explains it on focus.
  await expect.element(screen.getByText('Low confidence', { exact: true })).toBeInTheDocument()
  await userEvent.tab()
  await expect
    .element(screen.getByText(/Privacy proxies can open an email automatically/))
    .toBeVisible()
})

test('marks a compact open figure with an icon named by its confidence', async () => {
  const screen = await renderWithProviders(<OpenFigure figure={openFigure(0.25)} percent compact />)
  await expect.element(screen.getByText('25%', { exact: true })).toBeVisible()
  // The mark is an icon, named by the confidence for assistive technology, and explains it on focus.
  await expect.element(screen.getByText('Low confidence', { exact: true })).toBeInTheDocument()
  await userEvent.tab()
  await expect
    .element(screen.getByText(/Privacy proxies can open an email automatically/))
    .toBeVisible()
})
