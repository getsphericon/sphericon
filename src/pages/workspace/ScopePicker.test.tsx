import { useState } from 'react'
import { expect, test, vi } from 'vitest'

import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { ScopePicker } from './ScopePicker.tsx'

const OPTIONS = ['contacts:read', 'contacts:write', 'events:read']

function Harness({ onValue }: { onValue: (value: string[]) => void }) {
  const [value, setValue] = useState<string[]>([])
  return (
    <ScopePicker
      label="Scopes"
      options={OPTIONS}
      value={value}
      onChange={(next) => {
        setValue(next)
        onValue(next)
      }}
    />
  )
}

async function renderPicker() {
  const onValue = vi.fn<(value: string[]) => void>()
  const { screen } = await renderWithRouter(<Harness onValue={onValue} />)
  return { screen, onValue }
}

test('a resource checkbox selects all of its actions and clears them again', async () => {
  const { screen, onValue } = await renderPicker()

  await screen.getByRole('checkbox', { name: 'contacts', exact: true }).click()
  expect(onValue).toHaveBeenLastCalledWith(['contacts:read', 'contacts:write'])

  await screen.getByRole('checkbox', { name: 'contacts', exact: true }).click()
  expect(onValue).toHaveBeenLastCalledWith([])
})

test('one action leaves its resource partly selected', async () => {
  const { screen, onValue } = await renderPicker()

  await screen.getByRole('checkbox', { name: 'write' }).click()

  expect(onValue).toHaveBeenLastCalledWith(['contacts:write'])
  await expect
    .element(screen.getByRole('checkbox', { name: 'contacts', exact: true }))
    .toBePartiallyChecked()
})

test('the filter keeps the matching scopes, and a resource checkbox picks the ones shown', async () => {
  const { screen, onValue } = await renderPicker()

  await screen.getByRole('textbox', { name: 'Filter scopes' }).fill('read')

  await expect.element(screen.getByRole('checkbox', { name: 'write' })).not.toBeInTheDocument()
  await screen.getByRole('checkbox', { name: 'contacts', exact: true }).click()
  expect(onValue).toHaveBeenLastCalledWith(['contacts:read'])
})

test('a scope picked stays picked while the filter hides it', async () => {
  const { screen, onValue } = await renderPicker()

  await screen.getByRole('checkbox', { name: 'write' }).click()
  await screen.getByRole('textbox', { name: 'Filter scopes' }).fill('events')
  await screen.getByRole('checkbox', { name: 'events', exact: true }).click()

  expect(onValue).toHaveBeenLastCalledWith(['contacts:write', 'events:read'])
})
