import { expect, test } from 'vitest'

import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { AuditActionName } from './AuditActionName.tsx'

test('an action the contract does not declare is shown by its code', async () => {
  const screen = await renderWithProviders(<AuditActionName action="tag.archive" />)

  await expect.element(screen.getByText('tag.archive', { exact: true })).toBeInTheDocument()
})
