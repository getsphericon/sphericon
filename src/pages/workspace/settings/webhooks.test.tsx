import { expect, test } from 'vitest'

import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as webhooksRoute } from '../../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { WebhooksPage } from './webhooks.tsx'

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
  permissions: ['webhooks:manage'],
})

test('does not offer the webhooks, whose secrets are read with webhooks:manage, to anyone without it', async () => {
  worker.use(getSiteWorkspacesListMockHandler([{ ...workspace, role: 'member', permissions: [] }]))

  const { screen, queryClient } = await renderWithRouter(
    <WebhooksPage />,
    routeMount(webhooksRoute, { workspaceId: '101' }),
  )

  await expect
    .element(screen.getByRole('heading', { name: 'Webhooks', level: 1 }))
    .toBeInTheDocument()
  // The heading renders before the Workspace, whose Permissions decide what follows, is read.
  await expect.poll(() => queryClient.getQueryData(workspaceOptions('101').queryKey)).toBeDefined()
  await expectAccessible()
  await expect.element(screen.getByRole('link', { name: 'Add endpoint' })).not.toBeInTheDocument()
})
