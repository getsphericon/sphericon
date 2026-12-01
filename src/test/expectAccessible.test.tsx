import { Text, TextInput } from '@mantine/core'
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

test('text readable on white but not on the dark background fails in the dark scheme', async () => {
  const faint = 'Faint in the dark'
  const screen = await renderWithProviders(<Text c="dark.9">{faint}</Text>)
  await expect.element(screen.getByText(faint)).toBeVisible()

  await expect(expectAccessible()).rejects.toThrow(/dark: color-contrast \(serious\)/)
  expect(document.documentElement.getAttribute('data-mantine-color-scheme')).toBe('light')
})
