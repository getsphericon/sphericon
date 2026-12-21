import { expect, test } from 'vitest'

import type {
  ConnectionResource,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload, SHOPIFY_SETUP_PROVIDER } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount, withSearch } from '../../../test/routeMount.ts'
import {
  connection,
  genericSender,
  madeUpBotProvider,
  madeUpBuiltInProvider,
  madeUpProvider,
  refusedStanding,
} from '../../../test/sendingProviders.ts'
import { worker } from '../../../test/worker.ts'
import { SendingProvidersPage } from './sending-providers.tsx'

const manager = workspacePayload({ permissions: ['integrations:manage'] })
const reader = workspacePayload({ permissions: [] })

function serve(
  workspace: SiteWorkspaceResource,
  data: {
    catalog?: SiteProviderCatalogEntry[]
    connections?: ConnectionResource[]
    senders?: SiteIntegrationResource[]
  },
) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsCatalogMockHandler(data.catalog ?? []),
    getSiteConnectionsListMockHandler(data.connections ?? []),
    getSiteIntegrationsListMockHandler(data.senders ?? []),
  )
}

async function renderList(workspace: SiteWorkspaceResource, search?: Record<string, string>) {
  const mount = routeMount(Route, { workspaceId: workspace.id })
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    search ? withSearch(mount, search) : mount,
  )
  return screen
}

test('lists one row per Provider, a made-up one and a Built-in one', async () => {
  const relay = connection(10, 'fixture-sender', { name: 'Main relay', standing: refusedStanding })
  const backup = connection(11, 'fixture-sender', { name: 'Backup relay', paused: true })
  serve(manager, {
    catalog: [madeUpProvider, madeUpBuiltInProvider, SHOPIFY_SETUP_PROVIDER],
    connections: [relay, backup, connection(12, 'shopify', { name: 'Store' })],
    senders: [
      genericSender(
        1,
        { providerId: 'fixture-sender', connectionId: relay.id, address: 'news@example.com' },
        { connectionHold: 'provider_refused', needsAttention: true },
      ),
      genericSender(2, {
        providerId: 'fixture-sender',
        connectionId: relay.id,
        address: '+15550100',
        channel: 'sms',
      }),
      genericSender(3, { providerId: 'fixture-inbox', address: '' }),
    ],
  })
  const screen = await renderList(manager)

  const row = screen.getByRole('row', { name: /Fixture Sender/ })
  await expect.element(row.getByText('Email and SMS')).toBeVisible()
  await expect.element(row.getByText('1 paused')).toBeVisible()
  await expect.element(row.getByText('1 needs attention')).toBeVisible()
  expect(linkTarget(row.getByRole('link', { name: 'Fixture Sender' }).element())).toEqual({
    path: `/workspaces/${manager.id}/settings/sending-providers/fixture-sender`,
    search: {},
  })
  const builtIn = screen.getByRole('row', { name: /Fixture Inbox/ })
  await expect.element(builtIn.getByText('Built-in')).toBeVisible()
  await expect.element(builtIn.getByText('On')).toBeVisible()
  // A Provider that sends nothing, such as a store, is no sending provider.
  await expect.element(screen.getByRole('row', { name: /Shopify/ })).not.toBeInTheDocument()
  await expectAccessible()
})

test('a sender the server does not flag adds no attention, whatever else it says', async () => {
  const relay = connection(10, 'fixture-sender', { name: 'Main relay' })
  serve(manager, {
    catalog: [madeUpProvider],
    connections: [relay],
    senders: [
      genericSender(
        1,
        { providerId: 'fixture-sender', connectionId: relay.id, address: 'news@example.com' },
        { connectionHold: 'provider_refused', needsAttention: false },
      ),
    ],
  })
  const screen = await renderList(manager)

  const row = screen.getByRole('row', { name: /Fixture Sender/ })
  await expect.element(row.getByText('Email and SMS')).toBeVisible()
  await expect.element(row.getByText('needs attention')).not.toBeInTheDocument()
})

test('searches the providers by name', async () => {
  serve(manager, {
    catalog: [madeUpProvider, madeUpBotProvider],
    connections: [
      connection(10, 'fixture-sender', { name: 'Main relay' }),
      connection(11, 'fixture-bot', { name: 'News bot' }),
    ],
  })
  const screen = await renderList(manager)

  await screen.getByRole('textbox', { name: 'Search', exact: true }).fill('bot')
  await expect.element(screen.getByRole('row', { name: /Fixture Bot/ })).toBeVisible()
  await expect.element(screen.getByRole('row', { name: /Fixture Sender/ })).not.toBeInTheDocument()
})

test('an empty Workspace shows an empty state that adds a provider', async () => {
  serve(manager, { catalog: [madeUpProvider] })
  const screen = await renderList(manager)

  await expect.element(screen.getByText('No sending providers')).toBeVisible()
  await screen.getByRole('button', { name: 'Add provider' }).last().click()
  await expect.element(screen.getByRole('dialog', { name: 'Add provider' })).toBeVisible()
  await expectAccessible()
})

test('a Member who cannot manage integrations reads the list and adds nothing', async () => {
  serve(reader, { catalog: [madeUpProvider] })
  const screen = await renderList(reader)

  await expect.element(screen.getByText('No sending providers')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Add provider' })).not.toBeInTheDocument()
})

test('the catalog groups providers by Channel and marks the ones in use', async () => {
  serve(manager, {
    catalog: [madeUpProvider, madeUpBotProvider, madeUpBuiltInProvider],
    connections: [connection(10, 'fixture-sender', { name: 'Main relay' })],
  })
  const screen = await renderList(manager)
  await screen.getByRole('button', { name: 'Add provider' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Add provider' })
  await expect.element(dialog.getByRole('heading', { name: 'Email' })).toBeVisible()
  await expect.element(dialog.getByRole('heading', { name: 'SMS' })).toBeVisible()
  await expect.element(dialog.getByRole('heading', { name: 'Messengers' })).toBeVisible()
  const email = dialog.getByRole('link', { name: /^Fixture Sender/ }).first()
  await expect.element(email.getByText('Connected')).toBeVisible()
  expect(linkTarget(email.element()).path).toBe(
    `/workspaces/${manager.id}/settings/sending-providers/fixture-sender`,
  )
  const bot = dialog.getByRole('link', { name: /^Fixture Bot/ })
  await expect.element(bot.getByText('Connected')).not.toBeInTheDocument()
  expect(linkTarget(bot.element()).path).toBe(
    `/workspaces/${manager.id}/settings/sending-providers/fixture-bot/accounts/new`,
  )
  // A Built-in provider has no account to add: it opens its page.
  expect(linkTarget(dialog.getByRole('link', { name: /^Fixture Inbox/ }).element()).path).toBe(
    `/workspaces/${manager.id}/settings/sending-providers/fixture-inbox`,
  )
  await expectAccessible()
})

test('opened for one Channel, the catalog shows that Channel alone', async () => {
  serve(manager, { catalog: [madeUpProvider, madeUpBotProvider] })
  const screen = await renderList(manager, { setup: 'telegram' })

  const dialog = screen.getByRole('dialog', { name: 'Add provider' })
  await expect.element(dialog.getByRole('heading', { name: 'Messengers' })).toBeVisible()
  await expect.element(dialog.getByRole('heading', { name: 'Email' })).not.toBeInTheDocument()
})
