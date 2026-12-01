import { expect, test } from 'vitest'

import { openFigure } from '../../test/payloads.ts'
import { renderWithProviders } from '../../test/renderWithProviders.tsx'
import { OpenFigure } from './OpenFigure.tsx'

test('marks an open rate and explains why it has low confidence', async () => {
  const screen = await renderWithProviders(<OpenFigure figure={openFigure(0.25)} percent />)
  await expect.element(screen.getByText('25%', { exact: true })).toBeVisible()
  await screen.getByText('Low confidence', { exact: true }).hover()
  await expect
    .element(screen.getByText(/Privacy proxies can open an email automatically/))
    .toBeVisible()
})
