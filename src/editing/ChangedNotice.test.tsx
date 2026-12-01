import { expect, test, vi } from 'vitest'

import { expectAccessible } from '../test/expectAccessible.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { ChangedNotice } from './ChangedNotice.tsx'

test('loading the saved version over unsaved edits asks first, in the leave dialog words', async () => {
  const onLoad = vi.fn<() => void>()
  const screen = await renderWithProviders(
    <ChangedNotice
      isDirty={() => true}
      busy={false}
      onLoad={onLoad}
      onOverwrite={vi.fn<() => void>()}
    />,
  )

  await screen.getByRole('button', { name: 'Load the saved version' }).click()

  await expect.element(screen.getByText('Your changes are not saved.')).toBeInTheDocument()
  await expectAccessible()
  expect(onLoad).not.toHaveBeenCalled()
  await screen.getByRole('dialog').getByRole('button', { name: 'Load the saved version' }).click()
  const calls = onLoad.mock.calls
  expect(calls).toEqual([[]])
})

test('loading the saved version with nothing unsaved asks nothing', async () => {
  const onLoad = vi.fn<() => void>()
  const screen = await renderWithProviders(
    <ChangedNotice
      isDirty={() => false}
      busy={false}
      onLoad={onLoad}
      onOverwrite={vi.fn<() => void>()}
    />,
  )

  await screen.getByRole('button', { name: 'Load the saved version' }).click()

  const calls = onLoad.mock.calls
  expect(calls).toEqual([[]])
})
