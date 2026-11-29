import { expect, test } from 'vitest'

import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { AuditActionName } from './AuditActionName.tsx'

test('an action keeps its code on hover', async () => {
  const screen = await renderWithProviders(<AuditActionName action="workspace.suspend" />)

  await screen.getByText('Suspended the workspace').hover()

  await expect.element(screen.getByText('workspace.suspend')).toBeInTheDocument()
})

test('an action the contract does not declare is shown by its code', async () => {
  const screen = await renderWithProviders(<AuditActionName action="tag.archive" />)

  await expect.element(screen.getByText('tag.archive', { exact: true })).toBeInTheDocument()
})
