import { Outlet } from '@tanstack/react-router'
import { beforeEach, expect, test } from 'vitest'

import { handleSiteWorkspacesList } from '../generated/site/msw.gen.ts'
import type { Permission } from '../generated/site/types.gen.ts'
import { Route as domainsRoute } from '../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as credentialsRoute } from '../routes/workspaces/$workspaceId/settings/integrations/$integrationId/credentials.tsx'
import { Route as settingsRoute } from '../routes/workspaces/$workspaceId/settings/route.tsx'
import { Route as smsRoute } from '../routes/workspaces/$workspaceId/settings/sms.tsx'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { Route as trackingIdentityRoute } from '../routes/workspaces/$workspaceId/settings/tracking/identity.tsx'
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

test('a direct channel link expands Channels and keeps other settings at the top level', async () => {
  const { screen } = await renderWithRouter(
    <SettingsNavbar workspaceId="1" />,
    routeMount(smsRoute, { workspaceId: '1' }),
  )

  const channels = screen.getByRole('button', { name: 'Channels', exact: true })
  await expect.element(channels).toHaveAttribute('aria-expanded', 'true')
  await expect
    .element(screen.getByRole('link', { name: 'SMS', exact: true }))
    .toHaveAttribute('aria-current', 'page')
  await expect
    .element(screen.getByRole('link', { name: 'Privacy requests', exact: true }))
    .toBeVisible()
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
    ['Email', '/workspaces/1/settings/email'],
    ['SMS', '/workspaces/1/settings/sms'],
    ['Telegram', '/workspaces/1/settings/telegram'],
    ['Connections', '/workspaces/1/settings/connections'],
    ['Domains', '/workspaces/1/settings/domains'],
    ['AI agents', '/workspaces/1/settings/ai-agents'],
    ['API access', '/workspaces/1/settings/api-keys'],
    ['Webhooks', '/workspaces/1/settings/webhooks'],
    ['Security', '/workspaces/1/settings/security'],
    ['Audit log', '/workspaces/1/settings/audit-log'],
    ['Privacy requests', '/workspaces/1/settings/privacy'],
  ])
  await channels.click()
  await expect.element(channels).toHaveAttribute('aria-expanded', 'false')
  await expect
    .element(screen.getByRole('link', { name: 'SMS', exact: true }))
    .not.toBeInTheDocument()
})

test('Channels opens on demand and collapses again on Domains', async () => {
  const { screen } = await renderWithRouter(
    <>
      <SettingsNavbar workspaceId="1" />
      <Outlet />
    </>,
    {
      route: settingsRoute,
      initialPath: routeMount(teamRoute, { workspaceId: '1' }).initialPath,
      destinations: [teamRoute, smsRoute, domainsRoute].map((route) => ({ route, ui: <span /> })),
    },
  )
  const channels = screen.getByRole('button', { name: 'Channels', exact: true })
  const sms = screen.getByRole('link', { name: 'SMS', exact: true })
  const domains = screen.getByRole('link', { name: 'Domains', exact: true })
  await expect.element(channels).toHaveAttribute('aria-expanded', 'false')
  await expect.element(sms).not.toBeInTheDocument()
  await channels.click()
  await sms.click()
  await expect.element(sms).toHaveAttribute('aria-current', 'page')
  await domains.click()
  await expect.element(domains).toHaveAttribute('aria-current', 'page')
  await expect.element(channels).toHaveAttribute('aria-expanded', 'false')
  await expect.element(sms).not.toBeInTheDocument()
})

test('a direct link to provider credentials opens Channels', async () => {
  const { screen } = await renderWithRouter(
    <SettingsNavbar workspaceId="1" />,
    routeMount(credentialsRoute, { workspaceId: '1', integrationId: '2' }),
  )
  await expect
    .element(screen.getByRole('button', { name: 'Channels', exact: true }))
    .toHaveAttribute('aria-expanded', 'true')
})

test('a direct link to a tracking page opens Tracking and marks only that page', async () => {
  const { screen } = await renderWithRouter(
    <SettingsNavbar workspaceId="1" />,
    routeMount(trackingIdentityRoute, { workspaceId: '1' }),
  )

  await expect
    .element(screen.getByRole('button', { name: 'Tracking', exact: true }))
    .toHaveAttribute('aria-expanded', 'true')
  await expect
    .element(screen.getByRole('link', { name: 'Identity', exact: true }))
    .toHaveAttribute('aria-current', 'page')
  await expect
    .element(screen.getByRole('link', { name: 'Site tracker', exact: true }))
    .not.toHaveAttribute('aria-current')
  await expect
    .element(screen.getByRole('link', { name: 'Event sources', exact: true }))
    .toHaveAttribute('href', '/workspaces/1/settings/tracking/sources')
  await expect
    .element(screen.getByRole('button', { name: 'Channels', exact: true }))
    .toHaveAttribute('aria-expanded', 'false')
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
    .element(screen.getByRole('link', { name: 'Security', exact: true }))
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
