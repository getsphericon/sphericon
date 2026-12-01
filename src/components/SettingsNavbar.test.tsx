import { beforeEach, expect, test } from 'vitest'

import { handleSiteWorkspacesList } from '../generated/site/msw.gen.ts'
import type { Permission } from '../generated/site/types.gen.ts'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../test/payloads.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { SettingsNavbar } from './SettingsNavbar.tsx'

const workspace = (permissions: Permission[]) =>
  workspacePayload({
    id: 'AcmeWs01',
    postalAddress: null,
    permissions,
    mcpUrl: 'https://mcp.sphericon.test/',
    role: 'member' as const,
  })

beforeEach(() => {
  worker.use(
    handleSiteWorkspacesList({
      body: [workspace(['audit:read', 'webhooks:manage', 'contacts:erase'])],
    }),
  )
})

test('General is not current on a page under settings', async () => {
  const { screen } = await renderWithRouter(
    <SettingsNavbar workspaceId="AcmeWs01" />,
    routeMount(teamRoute, { workspaceId: 'AcmeWs01' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Channels', exact: true }))
    .toHaveAttribute('href', '/workspaces/AcmeWs01/settings/channels')
  await expectAccessible()
  await expect
    .element(screen.getByRole('link', { name: 'Team and security', exact: true }))
    .toHaveAttribute('aria-current', 'page')
  await expect
    .element(screen.getByRole('link', { name: 'General', exact: true }))
    .not.toHaveAttribute('aria-current')
})

test('without their Permissions the Audit log, Webhooks and Privacy requests are not offered', async () => {
  worker.use(handleSiteWorkspacesList({ body: [workspace([])] }))

  const { screen } = await renderWithRouter(<SettingsNavbar workspaceId="AcmeWs01" />)

  await expect
    .element(screen.getByRole('link', { name: 'General', exact: true }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Audit log', exact: true }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Webhooks', exact: true }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Privacy requests', exact: true }))
    .not.toBeInTheDocument()
})
