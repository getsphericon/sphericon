import { expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsList,
  handleSiteSendingDomainsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { Route as emailRoute } from '../../../routes/workspaces/$workspaceId/settings/email.tsx'
import { Route as credentialsRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations/$integrationId/credentials.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, testId, TIMESTAMPS, workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { IntegrationCredentialsPage } from './credentials.tsx'
import { EmailSettingsPage } from './email.tsx'

const workspace = workspacePayload({
  postalAddress: null,
})

test('shows the providers and links to the sending domains on Domains', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteSendingDomainsList({
      body: page([]),
    }),
  )

  const { screen } = await renderWithRouter(
    <EmailSettingsPage />,
    routeMount(emailRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByRole('heading', { name: 'Email', level: 1 })).toBeInTheDocument()
  await expectAccessible()
  // The providers open the page under its own title: no second title above them.
  await expect.element(screen.getByRole('heading', { name: 'Providers' })).not.toBeInTheDocument()
  // The Sending domains are on Domains (ADR 0220), not here.
  await expect
    .element(screen.getByRole('heading', { name: 'Sending domains' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Domains', exact: true }))
    .toHaveAttribute('href', '/workspaces/101/settings/domains')
})

test('shows the Send cap the platform set, apart from the Provider limit', async () => {
  worker.use(
    handleSiteWorkspacesList({
      body: [{ ...workspace, sendCap: { perDay: 5000, sentLast24h: 1200 } }],
    }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteSendingDomainsList({
      body: page([]),
    }),
  )

  const { screen } = await renderWithRouter(
    <EmailSettingsPage />,
    routeMount(emailRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByRole('heading', { name: 'Send cap' })).toBeInTheDocument()
  await expect.element(screen.getByText('5,000 per 24 hours')).toBeInTheDocument()
  await expect.element(screen.getByText('Set by the platform')).toBeInTheDocument()
  await expect.element(screen.getByText('Sent in the last 24 h: 1,200 / 5,000')).toBeInTheDocument()
})

test('shows no Send cap when none applies', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, sendCap: null }] }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteSendingDomainsList({
      body: page([]),
    }),
  )

  const { screen } = await renderWithRouter(
    <EmailSettingsPage />,
    routeMount(emailRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByRole('heading', { name: 'Email', level: 1 })).toBeInTheDocument()
  await expect.element(screen.getByRole('heading', { name: 'Send cap' })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Set by the platform')).not.toBeInTheDocument()
})

const telegramBot: SiteIntegrationResource = {
  discardedAt: null,
  id: testId(8),
  name: 'News bot',
  channel: 'telegram',
  provider: 'telegram',
  enabled: true,
  isDefault: true,
  maxPerSecond: null,
  maxPerDay: null,
  providerLimit: {
    perSecond: { limit: 30, source: 'provider' },
    perDay: { limit: null, source: null },
    sentLast24h: 0,
    warnings: [],
  },
  config: { kind: 'telegram', token: '', botId: 7000000001, username: 'acme_news_bot' },
  preset: 'telegram',
  params: {},
  secretsSet: ['secret'],
  secretsRetiring: [],
  revision: 1,
  hookUrl: 'https://app.test/hooks/omik_bot',
  ...TIMESTAMPS,
}

test('a link to an Integration opens the form that saves its credentials', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, permissions: ['integrations:manage'] }] }),
    handleSiteIntegrationsList({ body: [telegramBot] }),
    // The credentials form opens on the Integration as stored.
    handleSiteIntegrationsGet({ body: telegramBot }),
    handleSiteSendingDomainsList({
      body: page([]),
    }),
    handleSiteAuditList(() => problem(402)),
  )
  const mount = routeMount(credentialsRoute, { workspaceId: '101', integrationId: testId(8) })

  const { screen, router } = await renderWithRouter(<IntegrationCredentialsPage />, mount)

  const dialog = screen.getByRole('dialog', { name: 'Credentials: News bot' })
  await expect.element(dialog.getByLabelText(/^Bot token/)).toBeInTheDocument()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()

  await expect.poll(() => router.state.location.pathname).toBe('/workspaces/101/settings/telegram')
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
})

test('credentials require permission to manage integrations', async () => {
  worker.use(handleSiteWorkspacesList({ body: [{ ...workspace, permissions: [] }] }))
  const { screen } = await renderWithRouter(
    <IntegrationCredentialsPage />,
    routeMount(credentialsRoute, { workspaceId: workspace.id, integrationId: testId(8) }),
  )
  await expect.element(screen.getByText(/You need permission to manage integrations/)).toBeVisible()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('a direct link to a deleted integration shows the missing page', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, permissions: ['integrations:manage'] }] }),
    handleSiteIntegrationsGet(() => problem(404)),
  )
  const { screen } = await renderWithRouter(
    <IntegrationCredentialsPage />,
    routeMount(credentialsRoute, { workspaceId: workspace.id, integrationId: testId(8) }),
  )
  await expect.element(screen.getByText('404', { exact: true })).toBeVisible()
})
