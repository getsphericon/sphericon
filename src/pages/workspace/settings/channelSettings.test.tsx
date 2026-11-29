import { expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsList,
  handleSiteSendingDomainsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { Route as channelsRoute } from '../../../routes/workspaces/$workspaceId/settings/channels.tsx'
import { page, testId, TIMESTAMPS, workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { ChannelsPage } from '../channels.tsx'

const workspace = workspacePayload({
  postalAddress: '',
})

test('shows the providers and the sending domains', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteSendingDomainsList({
      body: page([]),
    }),
  )

  const { screen } = await renderWithRouter(
    <ChannelsPage />,
    withSearch(routeMount(channelsRoute, { workspaceId: 'TestWs01' }), { channel: 'email' }),
  )

  await expect.element(screen.getByRole('heading', { name: 'Providers' })).toBeInTheDocument()
  await expect.element(screen.getByRole('heading', { name: 'Domains' })).toBeInTheDocument()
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
    <ChannelsPage />,
    routeMount(channelsRoute, { workspaceId: 'TestWs01' }),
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
    <ChannelsPage />,
    routeMount(channelsRoute, { workspaceId: 'TestWs01' }),
  )

  await expect.element(screen.getByRole('heading', { name: 'Channels' })).toBeInTheDocument()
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
  config: { kind: 'telegram', botId: 7000000001, username: 'acme_news_bot' },
  preset: 'telegram',
  params: { secret: '********' },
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
  const mount = routeMount(channelsRoute, { workspaceId: 'TestWs01' })

  const { screen, router } = await renderWithRouter(
    <ChannelsPage />,
    withSearch(mount, { integration: testId(8) }),
  )

  const dialog = screen.getByRole('dialog', { name: 'Credentials: News bot' })
  await expect.element(dialog.getByLabelText(/^Bot token/)).toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Cancel' }).click()

  await expect.poll(() => router.state.location.search).toEqual({ channel: 'telegram' })
  expect(router.state.location.pathname).toBe(mount.initialPath)
  expect(router.history.length).toBe(1)
})
