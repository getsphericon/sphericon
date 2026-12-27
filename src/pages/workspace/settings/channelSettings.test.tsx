import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type { SiteIntegrationResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteIntegrationsListMockHandler,
  getSiteIntegrationsGetMockHandler,
} from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteIntegrationsGetUrl } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, TIMESTAMPS, workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { SenderModal } from './sending-sender.tsx'

beforeEach(() => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([]),
    getSiteConnectionsListMockHandler([]),
    getSiteIntegrationsListMockHandler([]),
  )
})

const workspace = workspacePayload({
  postalAddress: null,
})

const telegramBot: SiteIntegrationResource = {
  discardedAt: null,
  id: testId(8),
  name: 'News bot',
  channel: 'telegram',
  provider: 'telegram',
  enabled: true,
  isDefault: true,
  connectionHold: null,
  senderHold: null,
  throughputPerSecond: null,
  config: {
    kind: 'generic',
    providerId: 'telegram',
    channel: 'telegram',
    values: { username: 'acme_news_bot' },
    address: 'acme_news_bot',
  },
  editableSettings: {
    config: {
      kind: 'generic',
      providerId: 'telegram',
      channel: 'telegram',
      values: { username: 'acme_news_bot' },
    },
  },
  inbound: { adapter: 'telegram', values: {}, secretsSet: ['secret'], secretsRetiring: [] },
  lastDeliveryNoticeAt: null,
  warnings: [],
  builtIn: false,
  needsAttention: false,
  inboundAdapters: [],
  revision: 1,
  hookUrl: 'https://app.test/hooks/omik_bot',
  ...TIMESTAMPS,
}

const mountSender = (id: string) =>
  routeMount(senderRoute, {
    workspaceId: workspace.id,
    providerId: 'telegram',
    accountId: testId(60),
    senderId: id,
  })

test('a sender with no Connection offers to attach one in its modal', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([{ ...workspace, permissions: ['integrations:manage'] }]),
    getSiteIntegrationsGetMockHandler(telegramBot),
  )
  const { screen } = await renderWithRouter(<SenderModal />, mountSender(telegramBot.id))

  await expect.element(screen.getByRole('dialog', { name: 'News bot' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Save sender' })).toBeVisible()
  await expectAccessible()
})

test('a sender is edited only with permission to manage integrations', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([{ ...workspace, permissions: [] }]),
    getSiteIntegrationsGetMockHandler(telegramBot),
  )
  const { screen } = await renderWithRouter(<SenderModal />, mountSender(telegramBot.id))
  await expect.element(screen.getByRole('dialog', { name: 'News bot' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Save sender' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('a direct link to a deleted sender shows the missing page', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([{ ...workspace, permissions: ['integrations:manage'] }]),
    http.get<{ workspaceId: string; integrationId: string }>(
      getSiteIntegrationsGetUrl(':workspaceId', ':integrationId'),
      () => siteRefusal(404),
    ),
  )
  const { screen } = await renderWithRouter(<SenderModal />, mountSender(telegramBot.id))
  await expect.element(screen.getByText('404', { exact: true })).toBeVisible()
  await expectAccessible()
})
