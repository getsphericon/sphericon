import { beforeEach, expect, test } from 'vitest'

import type { Permission } from '../generated/site-orval/models.ts'
import { getSiteWorkspacesListMockHandler } from '../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as websiteRoute } from '../routes/workspaces/$workspaceId/settings/data-sources_/website.tsx'
import { Route as integrationRoute } from '../routes/workspaces/$workspaceId/settings/integrations_/$providerId.tsx'
import { Route as connectionRoute } from '../routes/workspaces/$workspaceId/settings/integrations_/$providerId_/connections/$connectionId.tsx'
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

test('with their Permissions the Audit log and Webhooks are offered', async () => {
  const { screen } = await renderWithRouter(
    <SettingsNavbar workspaceId="1" />,
    routeMount(teamRoute, { workspaceId: '1' }),
  )

  // Audit log needs a Permission: it shows once the Workspace is read.
  await expect.element(screen.getByRole('link', { name: 'Audit log' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Webhooks', exact: true })).toBeVisible()
  await expectAccessible()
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

test.each([
  {
    page: 'the page of a service',
    mount: routeMount(integrationRoute, { workspaceId: '1', providerId: 'fixture-commerce' }),
  },
  {
    page: 'a Connection of it',
    mount: routeMount(connectionRoute, {
      workspaceId: '1',
      providerId: 'fixture-commerce',
      connectionId: '8',
    }),
  },
])('$page highlights Integrations in Settings', async ({ mount }) => {
  const { screen } = await renderWithRouter(<SettingsNavbar workspaceId="1" />, mount)

  await expect
    .element(screen.getByRole('link', { name: 'Integrations', exact: true }))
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

test('the pages are under their headings in the order of the menu', async () => {
  const { screen } = await renderWithRouter(
    <SettingsNavbar workspaceId="1" />,
    routeMount(teamRoute, { workspaceId: '1' }),
  )

  await expect.element(screen.getByRole('link', { name: 'Audit log' })).toBeVisible()
  const under = (heading: string) =>
    screen
      .getByRole('region', { name: heading })
      .getByRole('link')
      .elements()
      .map((link) => link.textContent)
  expect(under('Workspace')).toEqual([
    'General',
    'Team',
    'Security',
    'Privacy and consent',
    'Audit log',
  ])
  expect(under('Sending')).toEqual(['Sending providers', 'Domains', 'Sending rules', 'Topics'])
  expect(under('Connect')).toEqual([
    'Data sources',
    'Integrations',
    'AI agents',
    'API access',
    'Webhooks',
  ])
})
