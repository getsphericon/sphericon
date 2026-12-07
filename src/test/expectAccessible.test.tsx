import { TextInput } from '@mantine/core'
import { expect, test } from 'vitest'

import { expectAccessible } from './expectAccessible.ts'
import { renderWithProviders } from './renderWithProviders.tsx'

test('an input without a label fails the check, naming the rule, its impact and the element', async () => {
  const screen = await renderWithProviders(<input type="text" data-testid="unlabelled" />)
  await expect.element(screen.getByTestId('unlabelled')).toBeInTheDocument()

  await expect(expectAccessible()).rejects.toThrow(/light: label \(critical\): input/)
})

test('a labelled input passes the check', async () => {
  const screen = await renderWithProviders(<TextInput label="Name" />)
  await expect.element(screen.getByRole('textbox', { name: 'Name' })).toBeInTheDocument()

  await expectAccessible()
})

test('the check puts the light scheme back after its run in the dark one', async () => {
  const screen = await renderWithProviders(<TextInput label="Name" />)
  await expect.element(screen.getByRole('textbox', { name: 'Name' })).toBeInTheDocument()

  await expectAccessible()

  expect(document.documentElement.getAttribute('data-mantine-color-scheme')).toBe('light')
})
