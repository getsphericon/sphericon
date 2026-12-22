import { expect, test } from 'vitest'

import { expectAccessible } from './expectAccessible.ts'
import { renderWithProviders } from './renderWithProviders.tsx'

test('an input without a label fails the check, naming the rule, its impact and the element', async () => {
  const screen = await renderWithProviders(<input type="text" data-testid="unlabelled" />)
  await expect.element(screen.getByTestId('unlabelled')).toBeInTheDocument()

  await expect(expectAccessible()).rejects.toThrow(/light: label \(critical\): input/)
})
