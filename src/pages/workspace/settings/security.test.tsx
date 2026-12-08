import { expect, test } from 'vitest'

import {
  handleSiteDomainJoinGet,
  handleSiteJoinDomainsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { Permission } from '../../../generated/site/types.gen.ts'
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
    handleSiteWorkspacesList({
      body: [
        workspacePayload({
          id: '101',
          postalAddress: null,
          permissions,
          mcpUrl: 'https://mcp.sphericon.test/',
        }),
      ],
    }),
  )
}

test('shows the Two-factor requirement and the Join domains to who manages them', async () => {
  withPermissions(['second_factor:manage', 'join_domains:manage'])
  worker.use(
    handleSiteDomainJoinGet({ body: { enabled: false, revision: 1 } }),
    handleSiteJoinDomainsList({ body: [] }),
  )
  const { screen } = await renderWithRouter(<SecurityPage />, SECURITY_ROUTE)

  await expect
    .element(screen.getByRole('heading', { name: 'Two-factor requirement' }))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('heading', { name: 'Domain access' })).toBeInTheDocument()
  await expectAccessible()
})

test('shows a Member the Two-factor requirement but not the Join domains', async () => {
  withPermissions([])
  const { screen } = await renderWithRouter(<SecurityPage />, SECURITY_ROUTE)

  await expect
    .element(screen.getByRole('heading', { name: 'Two-factor requirement' }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('heading', { name: 'Domain access' }))
    .not.toBeInTheDocument()
})
