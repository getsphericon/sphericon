import { userEvent } from 'vitest/browser'
import type { Locator } from 'vitest/browser'

import type { Screen } from './renderWithProviders.tsx'

// The four ways a person closes a modal form (ADR 0372), as `test.each` rows.
export const WAYS_TO_CLOSE: [string, (screen: Screen, dialog: Locator) => Promise<void>][] = [
  ['Cancel', async (_, dialog) => dialog.getByRole('button', { name: 'Cancel' }).click()],
  ['the close button', async (_, dialog) => dialog.getByRole('button', { name: 'Close' }).click()],
  ['Escape', async () => userEvent.keyboard('{Escape}')],
  [
    'a click outside',
    async (screen) => {
      const outside = screen.baseElement.querySelector('.mantine-Modal-overlay')
      if (!outside) {
        throw new Error('No modal is open')
      }
      await userEvent.click(outside, { position: { x: 5, y: 5 } })
    },
  ],
]
