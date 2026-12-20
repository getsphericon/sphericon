import { expect, test } from 'vitest'

import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { DraftControls } from './DraftControls.tsx'

const NOOP = { mutationFn: async () => Promise.resolve() }

test('a draft above a live version shows the pending badge, Revert and Publish', async () => {
  const screen = await renderWithProviders(
    <DraftControls
      pathOf={(id) => ({ workspaceId: '101', ruleId: id })}
      resource={{ id: testId(1), publicationDecision: 'publish', live: {}, draft: {} }}
      publishMutation={NOOP}
      revertMutation={NOOP}
      messages={{ published: 'Published', reverted: 'Reverted', errorTitle: 'Failed' }}
      beforePublish={(publish) => publish(1)}
      reviewing={false}
    />,
  )

  await expect.element(screen.getByText('Unpublished changes')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

test('Revert asks first and drops the draft only once the confirmation is accepted', async () => {
  const reverted: unknown[] = []
  const screen = await renderWithProviders(
    <DraftControls
      pathOf={(id) => ({ workspaceId: '101', ruleId: id })}
      resource={{ id: testId(1), publicationDecision: 'publish', live: {}, draft: {} }}
      publishMutation={NOOP}
      revertMutation={{
        mutationFn: async (variables) => {
          reverted.push(variables)
          return Promise.resolve()
        },
      }}
      messages={{ published: 'Published', reverted: 'Reverted', errorTitle: 'Failed' }}
      beforePublish={(publish) => publish(1)}
      reviewing={false}
    />,
  )

  await screen.getByRole('button', { name: 'Revert' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  expect(reverted).toEqual([])
  await screen.getByRole('dialog').getByRole('button', { name: 'Revert' }).click()

  await expect.poll(() => reverted).toEqual([{ path: { workspaceId: '101', ruleId: testId(1) } }])
})

// With nothing to publish, Publish stays in view, looks disabled, does nothing on a click and says
// when it is available (docs/standards/ui.md, "Disabled actions").
test('with nothing to publish, Publish says when it is available and does nothing', async () => {
  const published: number[] = []
  const screen = await renderWithProviders(
    <DraftControls
      pathOf={(id) => ({ workspaceId: '101', ruleId: id })}
      resource={{ id: testId(1), publicationDecision: 'nothingToPublish', live: {}, draft: null }}
      publishMutation={NOOP}
      revertMutation={NOOP}
      messages={{ published: 'Published', reverted: 'Reverted', errorTitle: 'Failed' }}
      beforePublish={(publish) => {
        published.push(1)
        publish(1)
      }}
      reviewing={false}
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
