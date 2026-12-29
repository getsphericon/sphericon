import { http } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  ConnectionResource,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
  SiteWorkspaceResource,
  SiteCreateIntegrationInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteAuditListUrl } from '../../../generated/site-orval/site-audit/site-audit.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteIntegrationsCreateUrl } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
import {
  connection,
  genericSender,
  madeUpBotProvider,
  madeUpBuiltInProvider,
  madeUpProvider,
  refusedStanding,
} from '../../../test/sendingProviders.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { SendingProviderPage } from './sending-provider.tsx'

const manager = workspacePayload({ permissions: ['integrations:manage'] })
const reader = workspacePayload({ permissions: [] })
const catalog = [madeUpProvider, madeUpBotProvider, madeUpBuiltInProvider]

async function renderProvider(
  providerId: string,
  data: {
    workspace?: SiteWorkspaceResource
    catalog?: SiteProviderCatalogEntry[]
    connections?: ConnectionResource[]
    senders?: SiteIntegrationResource[]
  } = {},
) {
  const workspace = data.workspace ?? manager
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsCatalogMockHandler(data.catalog ?? catalog),
    getSiteConnectionsListMockHandler(data.connections ?? []),
    getSiteIntegrationsListMockHandler(data.senders ?? []),
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
  )
  const { screen } = await renderWithRouter(
    <SendingProviderPage />,
    routeMount(Route, { workspaceId: workspace.id, providerId }),
  )
  return { screen, workspaceId: workspace.id }
}

test('shows the accounts of a made-up Provider by its noun, each with its senders', async () => {
  const main = connection(10, 'fixture-sender', {
    name: 'Main workspace',
    status: 'provider_refused',
    standing: refusedStanding,
  })
  const paused = connection(11, 'fixture-sender', {
    name: 'Old workspace',
    paused: true,
    status: 'paused',
  })
  const stopped = connection(13, 'fixture-sender', {
    name: 'Halted workspace',
    status: 'provider_stopped',
    standing: {
      ...refusedStanding,
      refusedAt: null,
      enforcement: 'shutdown',
      hold: 'provider_stopped',
    },
  })
  const { screen, workspaceId } = await renderProvider('fixture-sender', {
    connections: [main, paused, stopped, connection(12, 'fixture-bot', { name: 'News bot' })],
    senders: [
      genericSender(1, {
        providerId: 'fixture-sender',
        connectionId: main.id,
        address: 'news@example.com',
      }),
      genericSender(
        2,
        {
          providerId: 'fixture-sender',
          connectionId: main.id,
          address: '+15550100',
          channel: 'sms',
        },
        { connectionHold: 'provider_refused' },
      ),
    ],
  })

  await expect
    .element(screen.getByRole('heading', { level: 1, name: 'Fixture Sender' }))
    .toBeVisible()
  await expect.element(screen.getByText('Workspace', { exact: true })).toBeVisible()
  const row = screen.getByRole('row', { name: /Main workspace/ })
  await expect.element(row.getByText('news@example.com')).toBeVisible()
  await expect.element(row.getByText('+15550100')).toBeVisible()
  await expect.element(row.getByText('Access refused')).toBeVisible()
  expect(linkTarget(row.getByRole('link', { name: 'Main workspace' }).element())).toEqual({
    path: `/workspaces/${workspaceId}/settings/sending-providers/fixture-sender/accounts/${main.id}`,
    search: {},
  })
  const old = screen.getByRole('row', { name: /Old workspace/ })
  await expect.element(old.getByText('No senders')).toBeVisible()
  await expect.element(old.getByText('Paused')).toBeVisible()
  const halted = screen.getByRole('row', { name: /Halted workspace/ })
  await expect.element(halted.getByText('Stopped by the provider')).toBeVisible()
  // The accounts of another Provider are not listed.
  await expect.element(screen.getByRole('row', { name: /News bot/ })).not.toBeInTheDocument()
  const add = screen.getByRole('link', { name: 'Add workspace' })
  expect(linkTarget(add.element()).path).toBe(
    `/workspaces/${workspaceId}/settings/sending-providers/fixture-sender/accounts/new`,
  )
  await expect
    .element(screen.getByRole('heading', { name: 'How to connect Fixture Sender' }))
    .toBeVisible()
  await expectAccessible()
})

test('a sender that needs a look says so beside its address, and its account stays fine', async () => {
  const main = connection(10, 'fixture-sender', { name: 'Main workspace' })
  const { screen } = await renderProvider('fixture-sender', {
    connections: [main],
    senders: [
      genericSender(
        1,
        { providerId: 'fixture-sender', connectionId: main.id, address: 'news@example.com' },
        { needsAttention: true },
      ),
    ],
  })

  const row = screen.getByRole('row', { name: /Main workspace/ })
  await expect.element(row.getByText('Needs attention')).toBeVisible()
  await expect.element(row.getByText('OK')).toBeVisible()
})

test('an account the server flags says so in its status', async () => {
  const main = connection(10, 'fixture-sender', {
    name: 'Main workspace',
    status: 'needs_attention',
  })
  const { screen } = await renderProvider('fixture-sender', { connections: [main] })

  const row = screen.getByRole('row', { name: /Main workspace/ })
  await expect.element(row.getByText('Needs attention')).toBeVisible()
  await expect.element(row.getByText('OK')).not.toBeInTheDocument()
})

test('a Provider that takes one sender per account shows the sender in the account row', async () => {
  const bot = connection(12, 'fixture-bot', { name: 'News bot' })
  const { screen } = await renderProvider('fixture-bot', {
    connections: [bot],
    senders: [
      genericSender(1, {
        providerId: 'fixture-bot',
        connectionId: bot.id,
        address: '@news_bot',
        channel: 'telegram',
      }),
    ],
  })

  await expect.element(screen.getByText('Bot', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Sender', { exact: true })).toBeVisible()
  const row = screen.getByRole('row', { name: /News bot/ })
  await expect.element(row.getByText('@news_bot')).toBeVisible()
  // The sender stands alone: no Channel beside it and no nested table of senders.
  await expect.element(row.getByText('Telegram')).not.toBeInTheDocument()
  await expect.element(row.getByRole('table')).not.toBeInTheDocument()
})

test('a Member who cannot manage integrations reads the page without add controls', async () => {
  const { screen } = await renderProvider('fixture-bot', { workspace: reader })

  await expect.element(screen.getByText('No bots')).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Add bot' })).not.toBeInTheDocument()
})

test("a Built-in provider's page lists its senders and adds one", async () => {
  const created: unknown[] = []
  const inbox = genericSender(3, { providerId: 'fixture-inbox', address: '' }, { isDefault: true })
  const { screen, workspaceId } = await renderProvider('fixture-inbox', { senders: [inbox] })

  await expect
    .element(screen.getByRole('heading', { level: 1, name: 'Fixture Inbox' }))
    .toBeVisible()
  const row = screen.getByRole('row', { name: /fixture-inbox/ })
  await expect.element(row.getByText('Email')).toBeVisible()
  await expect.element(row.getByText('Default')).toBeVisible()
  // A Built-in provider's sender has no account to open: its actions are in its row's menu.
  await row.getByRole('button', { name: /actions/i }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Disable sender' })).toBeVisible()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Make default' }))
    .not.toBeInTheDocument()
  await userEvent.keyboard('{Escape}')
  await expect.element(screen.getByText('Workspace', { exact: true })).not.toBeInTheDocument()
  expect(linkTarget(screen.getByRole('link', { name: 'Captured messages' }).element()).path).toBe(
    `/workspaces/${workspaceId}/captured-messages`,
  )

  worker.use(
    http.post<{ workspaceId: string }, SiteCreateIntegrationInput>(
      getSiteIntegrationsCreateUrl(':workspaceId'),
      recording(created, inbox, 201),
    ),
  )
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect
    .poll(() => created)
    .toEqual([
      { config: { kind: 'generic', providerId: 'fixture-inbox', channel: 'email', values: {} } },
    ])
  await expectAccessible()
})

test('an unknown Provider is not found', async () => {
  const { screen } = await renderProvider('nobody')

  await expect.element(screen.getByText('404', { exact: true })).toBeVisible()
})
