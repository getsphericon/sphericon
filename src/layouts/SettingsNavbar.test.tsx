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
    id: '1',
    postalAddress: null,
    permissions,
    mcpUrl: 'https://mcp.sphericon.test/',
    role: 'member',
  })

beforeEach(() => {
  worker.use(
    handleSiteWorkspacesList({
      body: [workspace(['audit:read', 'webhooks:manage', 'contacts:erase'])],
    }),
  )
})

test('the entries are flat, in the order of first setup, each at its own path', async () => {
  const { screen } = await renderWithRouter(<SettingsNavbar workspaceId="1" />)

  await expect
    .element(screen.getByRole('link', { name: 'Privacy requests', exact: true }))
    .toBeInTheDocument()
  await expectAccessible()
  const links = screen.getByRole('link').elements()
  expect(links.map((link) => [link.textContent, link.getAttribute('href')])).toEqual([
    ['Back to workspace', '/workspaces/1'],
    ['General', '/workspaces/1/settings'],
    ['Team', '/workspaces/1/settings/team'],
    ['Email', '/workspaces/1/settings/email'],
    ['Domains', '/workspaces/1/settings/domains'],
    ['SMS', '/workspaces/1/settings/sms'],
    ['Telegram', '/workspaces/1/settings/telegram'],
    ['Tracking', '/workspaces/1/settings/tracking'],
    ['AI agents', '/workspaces/1/settings/ai-agents'],
    ['API access', '/workspaces/1/settings/api-keys'],
    ['Webhooks', '/workspaces/1/settings/webhooks'],
    ['Security', '/workspaces/1/settings/security'],
    ['Audit log', '/workspaces/1/settings/audit-log'],
    ['Privacy requests', '/workspaces/1/settings/privacy'],
  ])
  expect(screen.getByRole('heading').elements()).toEqual([])
})

test('General is not current on a page under settings', async () => {
  const { screen } = await renderWithRouter(
    <SettingsNavbar workspaceId="1" />,
    routeMount(teamRoute, { workspaceId: '1' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Team', exact: true }))
    .toHaveAttribute('aria-current', 'page')
  await expect
    .element(screen.getByRole('link', { name: 'General', exact: true }))
    .not.toHaveAttribute('aria-current')
})

test('without their Permissions the Audit log, Webhooks and Privacy requests are not offered', async () => {
  worker.use(handleSiteWorkspacesList({ body: [workspace([])] }))

  const { screen } = await renderWithRouter(<SettingsNavbar workspaceId="1" />)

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
