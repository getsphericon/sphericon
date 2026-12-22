import { beforeEach, expect, test } from 'vitest'

import type { Permission } from '../generated/site-orval/models.ts'
import { getSiteWorkspacesListMockHandler } from '../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as websiteRoute } from '../routes/workspaces/$workspaceId/settings/data-sources_/website.tsx'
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
    getSiteWorkspacesListMockHandler([
      workspace(['audit:read', 'webhooks:manage', 'contacts:erase']),
    ]),
  )
})

test('Settings exposes the available tasks in order', async () => {
  const { screen } = await renderWithRouter(
    <SettingsNavbar workspaceId="1" />,
    routeMount(teamRoute, { workspaceId: '1' }),
  )

  // Audit log needs a Permission: it shows once the Workspace is read.
  await expect.element(screen.getByRole('link', { name: 'Audit log' })).toBeVisible()
  await expectAccessible()
  expect(
    screen
      .getByRole('link')
      .elements()
      .map((link) => [link.textContent, link.getAttribute('href')]),
  ).toEqual([
    ['Back to workspace', '/workspaces/1'],
    ['General', '/workspaces/1/settings'],
    ['Team', '/workspaces/1/settings/team'],
    ['Sending providers', '/workspaces/1/settings/sending-providers'],
    ['Domains', '/workspaces/1/settings/domains'],
    ['Data sources', '/workspaces/1/settings/data-sources'],
    ['AI agents', '/workspaces/1/settings/ai-agents'],
    ['API access', '/workspaces/1/settings/api-keys'],
    ['Webhooks', '/workspaces/1/settings/webhooks'],
    ['Security', '/workspaces/1/settings/security'],
    ['Audit log', '/workspaces/1/settings/audit-log'],
    ['Privacy and consent', '/workspaces/1/settings/privacy'],
  ])
})

test('Website highlights Data sources in Settings', async () => {
  const { screen } = await renderWithRouter(
    <SettingsNavbar workspaceId="1" />,
    routeMount(websiteRoute, { workspaceId: '1' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Data sources', exact: true }))
    .toHaveAttribute('aria-current', 'page')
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

test('without their Permissions the Audit log and Webhooks are not offered, Privacy and consent is', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspace([])]))

  const { screen } = await renderWithRouter(<SettingsNavbar workspaceId="1" />)

  await expect
    .element(screen.getByRole('link', { name: 'Security', exact: true }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Audit log', exact: true }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Webhooks', exact: true }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Privacy and consent', exact: true }))
    .toBeInTheDocument()
})
