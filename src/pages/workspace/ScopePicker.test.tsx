import { noop } from 'es-toolkit'
import { useState } from 'react'
import { expect, test } from 'vitest'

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

test('a resource checkbox selects all of its actions and clears them again', async () => {
  let latest: string[] = []
  const { screen } = await renderWithRouter(
    <Harness
      onValue={(v) => {
        latest = v
      }}
    />,
  )

  await screen.getByRole('checkbox', { name: 'contacts', exact: true }).click()
  expect(latest).toEqual(['contacts:read', 'contacts:write'])

  await screen.getByRole('checkbox', { name: 'contacts', exact: true }).click()
  expect(latest).toEqual([])
})

test('one action leaves its resource partly selected', async () => {
  let latest: string[] = []
  const { screen } = await renderWithRouter(
    <Harness
      onValue={(v) => {
        latest = v
      }}
    />,
  )

  await screen.getByRole('checkbox', { name: 'write' }).click()

  expect(latest).toEqual(['contacts:write'])
  await expect
    .element(screen.getByRole('checkbox', { name: 'contacts', exact: true }))
    .toBePartiallyChecked()
})

test('the filter keeps the matching scopes, and a resource checkbox picks the ones shown', async () => {
  let latest: string[] = []
  const { screen } = await renderWithRouter(
    <Harness
      onValue={(v) => {
        latest = v
      }}
    />,
  )

  await screen.getByRole('textbox', { name: 'Filter scopes' }).fill('read')

  await expect.element(screen.getByRole('checkbox', { name: 'write' })).not.toBeInTheDocument()
  await screen.getByRole('checkbox', { name: 'contacts', exact: true }).click()
  expect(latest).toEqual(['contacts:read'])
})

test('a scope picked stays picked while the filter hides it', async () => {
  let latest: string[] = []
  const { screen } = await renderWithRouter(
    <Harness
      onValue={(v) => {
        latest = v
      }}
    />,
  )

  await screen.getByRole('checkbox', { name: 'write' }).click()
  await screen.getByRole('textbox', { name: 'Filter scopes' }).fill('events')
  await screen.getByRole('checkbox', { name: 'events', exact: true }).click()

  expect(latest).toEqual(['contacts:write', 'events:read'])
})

test('a filter that matches nothing says so', async () => {
  const { screen } = await renderWithRouter(<Harness onValue={noop} />)

  await screen.getByRole('textbox', { name: 'Filter scopes' }).fill('nothing')

  await expect.element(screen.getByText('No scopes match')).toBeVisible()
})
