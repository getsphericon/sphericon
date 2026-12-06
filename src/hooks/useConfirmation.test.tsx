import { expect, test, vi } from 'vitest'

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

test('shows the consequence text and runs onConfirm when confirmed', async () => {
  const onConfirm = vi.fn<() => void>()
  const screen = await renderWithProviders(
    <Harness options={{ description: 'The tag is removed from the catalogue.', onConfirm }} />,
  )

  await screen.getByRole('button', { name: OPEN }).click()

  await expect.element(screen.getByText('Are you sure?')).toBeInTheDocument()
  await expect
    .element(screen.getByText('The tag is removed from the catalogue.'))
    .toBeInTheDocument()
  await screen.getByRole('button', { name: 'Delete' }).click()
  const calls = onConfirm.mock.calls
  expect(calls).toEqual([[]])
})

test('uses a custom title, and cancel does not confirm', async () => {
  const onConfirm = vi.fn<() => void>()
  const screen = await renderWithProviders(
    <Harness options={{ title: 'Remove contact?', description: 'Ada will be gone.', onConfirm }} />,
  )

  await screen.getByRole('button', { name: OPEN }).click()

  await expect.element(screen.getByText('Remove contact?')).toBeInTheDocument()
  await expect.element(screen.getByText('Ada will be gone.')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Cancel' }).click()
  expect(onConfirm).not.toHaveBeenCalled()
})

test('typed confirmation keeps the button disabled until the exact name is typed', async () => {
  const onConfirm = vi.fn<() => void>()
  const screen = await renderWithProviders(
    <Harness
      options={{
        description: 'Applications using this key lose access at once.',
        typedName: 'CI key',
        onConfirm,
      }}
    />,
  )

  await screen.getByRole('button', { name: OPEN }).click()

  await expect
    .element(screen.getByText('Applications using this key lose access at once.'))
    .toBeInTheDocument()
  const confirm = screen.getByRole('button', { name: 'Delete' })
  await expect.element(confirm).toBeDisabled()

  const input = screen.getByLabelText('Type CI key to confirm')
  await input.fill('CI ke')
  await expect.element(confirm).toBeDisabled()

  await input.fill('CI key')
  await expect.element(confirm).toBeEnabled()
  await confirm.click()
  const calls = onConfirm.mock.calls
  expect(calls).toEqual([[]])
})

// Mantine names a Button's color in its inline style (--button-bg).
const RED = /--button-bg: var\(--mantine-color-red-filled\)/

test('confirms in red a destructive action', async () => {
  const screen = await renderWithProviders(
    <Harness
      options={{
        description: 'The tag is removed.',
        destructive: true,
        onConfirm: vi.fn<() => void>(),
      }}
    />,
  )

  await screen.getByRole('button', { name: OPEN }).click()

  const deletion = screen.getByRole('button', { name: 'Delete' })
  await expect.element(deletion).toHaveAttribute('style', expect.stringMatching(RED))
})

test('confirms any other action in the default color', async () => {
  const screen = await renderWithProviders(
    <Harness
      options={{
        description: 'The person gets an email asking them to confirm.',
        confirmLabel: 'Send',
        onConfirm: vi.fn<() => void>(),
      }}
    />,
  )

  await screen.getByRole('button', { name: OPEN }).click()

  const send = screen.getByRole('button', { name: 'Send' })
  await expect.element(send).toBeInTheDocument()
  expect(send.element().getAttribute('style') ?? '').not.toMatch(RED)
})
