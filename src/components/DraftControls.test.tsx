import { expect, test } from 'vitest'

import { testId } from '../test/payloads.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { DraftControls } from './DraftControls.tsx'

const NOOP = { mutationFn: async () => Promise.resolve() }

test('a draft above a live version shows the pending badge, Revert and Publish', async () => {
  const screen = await renderWithProviders(
    <DraftControls
      workspaceId="101"
      resource={{ id: testId(1), status: 'active', live: {}, draft: {} }}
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
