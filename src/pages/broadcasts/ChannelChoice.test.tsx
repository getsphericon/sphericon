import { expect, test } from 'vitest'

import { handleSiteIntegrationsList } from '../../generated/site/msw.gen.ts'
import { Route as broadcastsChoiceRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { emailIntegration, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { BroadcastChannelChoicePage } from './ChannelChoice.tsx'

const mount = routeMount(broadcastsChoiceRoute, { workspaceId: 'TestWs01' })

const EMAIL = emailIntegration(testId(1), 'Primary SMTP', { isDefault: true })

// Each Channel with an enabled Integration is a link to its own create page (ADR 0080).
test('a Channel with an enabled integration links to its create page', async () => {
  worker.use(handleSiteIntegrationsList({ body: [EMAIL] }))
  const { screen } = await renderWithRouter(<BroadcastChannelChoicePage />, mount)

  await expect
    .element(screen.getByRole('link', { name: /^Email/ }))
    .toHaveAttribute('href', '/workspaces/TestWs01/broadcasts/new/email')
  await expectAccessible()
})

// A Channel without an enabled Integration is shown, not offered, with the way to set one up.
test('a Channel without an enabled integration is not a link and says how to set one up', async () => {
  worker.use(handleSiteIntegrationsList({ body: [{ ...EMAIL, enabled: false }] }))
  const { screen } = await renderWithRouter(<BroadcastChannelChoicePage />, mount)

  await expect.element(screen.getByText('SMS', { exact: true })).toBeVisible()
  expect(screen.getByRole('link', { name: /^(Email|SMS|Telegram)/ }).elements()).toEqual([])
  await expect
    .element(screen.getByRole('link', { name: 'Set up channels' }).first())
    .toBeInTheDocument()
})
