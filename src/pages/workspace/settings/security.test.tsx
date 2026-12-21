import { expect, test } from 'vitest'

import type { Permission } from '../../../generated/site-orval/models.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as securityRoute } from '../../../routes/workspaces/$workspaceId/settings/security.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { SecurityPage } from './security.tsx'

const SECURITY_ROUTE = routeMount(securityRoute, { workspaceId: '101' })

function withPermissions(permissions: Permission[]) {
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspacePayload({
        postalAddress: null,
        permissions,
        mcpUrl: 'https://mcp.sphericon.test/',
      }),
    ]),
  )
}

test('shows the Two-factor requirement and not the Join domains', async () => {
  withPermissions(['second_factor:manage', 'join_domains:manage'])
  const { screen } = await renderWithRouter(<SecurityPage />, SECURITY_ROUTE)

  await expect
    .element(screen.getByRole('heading', { name: 'Two-factor requirement' }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('heading', { name: 'Domain access' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})
