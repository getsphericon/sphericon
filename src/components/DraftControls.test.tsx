import { expect, test } from 'vitest'

import { expectAccessible } from '../test/expectAccessible.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { DraftActions } from './DraftControls.tsx'

const noop = () => undefined

test('a draft above a live version shows the pending badge, Revert and Publish', async () => {
  const screen = await renderWithProviders(
    <DraftActions
      revertTitle="Revert rule"
      name="Welcome"
      pending
      decision="publish"
      publishing={false}
      reverting={false}
      onPublish={noop}
      onRevert={noop}
    />,
  )

  await expect.element(screen.getByText('Unpublished changes')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

test('Revert asks first and drops the draft only once the confirmation is accepted', async () => {
  const reverted: number[] = []
  const screen = await renderWithProviders(
    <DraftActions
      revertTitle="Revert rule"
      name="Welcome"
      pending
      decision="publish"
      publishing={false}
      reverting={false}
      onPublish={noop}
      onRevert={() => {
        reverted.push(1)
      }}
    />,
  )

  await screen.getByRole('button', { name: 'Revert' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Revert rule' })
  await expect.element(dialog.getByText('Welcome', { exact: true })).toBeVisible()
  await expectAccessible()
  expect(reverted).toEqual([])
  await screen.getByRole('dialog').getByRole('button', { name: 'Revert' }).click()

  await expect.poll(() => reverted).toEqual([1])
})

// With nothing to publish, Publish stays in view, looks disabled, does nothing on a click and says
// when it is available (docs/standards/ui.md, "Disabled actions").
test('with nothing to publish, Publish says when it is available and does nothing', async () => {
  const published: number[] = []
  const screen = await renderWithProviders(
    <DraftActions
      revertTitle="Revert rule"
      name="Welcome"
      pending={false}
      decision="nothingToPublish"
      publishing={false}
      reverting={false}
      onPublish={() => {
        published.push(1)
      }}
      onRevert={noop}
    />,
  )

  const publish = screen.getByRole('button', { name: 'Publish' })
  await expect.element(publish).toHaveAttribute('aria-disabled', 'true')
  await publish.hover()
  await expect
    .element(screen.getByRole('tooltip'))
    .toHaveTextContent('Available when there are changes to publish')
  // A click on an aria-disabled button reaches it only when forced.
  await publish.click({ force: true })
  expect(published).toEqual([])
  await expectAccessible()
})
