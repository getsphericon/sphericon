import { expect, test } from 'vitest'

import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { getSiteWebhooksListMockHandler } from '../../../generated/site-orval/site-webhooks/site-webhooks.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as webhooksRoute } from '../../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { WebhooksPage } from './webhooks.tsx'

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
  permissions: ['webhooks:manage'],
})

test('shows the webhooks of the workspace', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteWebhooksListMockHandler(page([])),
  )

  const { screen } = await renderWithRouter(
    <WebhooksPage />,
    routeMount(webhooksRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByRole('button', { name: 'Add endpoint' })).toBeInTheDocument()
  await expectAccessible()
})

test('does not offer the webhooks, whose secrets are read with webhooks:manage, to anyone without it', async () => {
  worker.use(getSiteWorkspacesListMockHandler([{ ...workspace, role: 'member', permissions: [] }]))

  const { screen } = await renderWithRouter(
    <WebhooksPage />,
    routeMount(webhooksRoute, { workspaceId: '101' }),
  )

  await expect
    .element(screen.getByRole('heading', { name: 'Webhooks', level: 1 }))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Add endpoint' })).not.toBeInTheDocument()
})
