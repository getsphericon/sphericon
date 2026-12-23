import { noop } from 'es-toolkit'
import { expect, test } from 'vitest'

import { expectAccessible } from '../test/expectAccessible.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { useConfirmation } from './useConfirmation.tsx'

type Options = Parameters<ReturnType<typeof useConfirmation>>[0]

const OPEN = 'Open'

function Harness({ options }: { options: Options }) {
  const confirmDelete = useConfirmation()
  return (
    <button type="button" onClick={() => confirmDelete(options)}>
      {OPEN}
    </button>
  )
}

test('confirming removes the tag', async () => {
  const tags = new Set(['Newsletter'])
  const screen = await renderWithProviders(
    <Harness
      options={{
        title: 'Delete tag',
        name: 'Newsletter',
        description: 'The tag is removed from the catalogue.',
        onConfirm: () => {
          tags.delete('Newsletter')
        },
      }}
    />,
  )

  await screen.getByRole('button', { name: OPEN }).click()
  await screen.getByRole('button', { name: 'Delete' }).click()
  expect(tags.has('Newsletter')).toBe(false)
})

test('the dialog is titled with the action and names the record beside the consequence', async () => {
  const screen = await renderWithProviders(
    <Harness
      options={{
        title: 'Delete tag',
        name: 'Newsletter',
        description: 'The tag is removed from the catalogue.',
        onConfirm: noop,
      }}
    />,
  )

  await screen.getByRole('button', { name: OPEN }).click()
  const dialog = screen.getByRole('dialog', { name: 'Delete tag' })
  await expect.element(dialog.getByText('Newsletter', { exact: true })).toBeVisible()
  await expect.element(dialog.getByText('The tag is removed from the catalogue.')).toBeVisible()
  await expectAccessible()
})

test('cancelling keeps the tag', async () => {
  const tags = new Set(['Newsletter'])
  const screen = await renderWithProviders(
    <Harness
      options={{
        title: 'Delete tag',
        name: 'Newsletter',
        description: 'The tag is removed from the catalogue.',
        onConfirm: () => {
          tags.delete('Newsletter')
        },
      }}
    />,
  )

  await screen.getByRole('button', { name: OPEN }).click()
  await screen.getByRole('button', { name: 'Cancel' }).click()
  expect(tags.has('Newsletter')).toBe(true)
})

test('typed confirmation keeps the button disabled until the exact name is typed', async () => {
  const keys = new Set(['CI key'])
  const screen = await renderWithProviders(
    <Harness
      options={{
        title: 'Revoke API token',
        description: 'Applications using this key lose access at once.',
        typedName: 'CI key',
        onConfirm: () => {
          keys.delete('CI key')
        },
      }}
    />,
  )

  await screen.getByRole('button', { name: OPEN }).click()

  const confirm = screen.getByRole('button', { name: 'Delete' })
  await expect.element(confirm).toBeDisabled()

  const input = screen.getByLabelText('Type CI key to confirm')
  await input.fill('CI ke')
  await expect.element(confirm).toBeDisabled()

  await input.fill('CI key')
  await expect.element(confirm).toBeEnabled()
  await confirm.click()
  expect(keys.has('CI key')).toBe(false)
})
