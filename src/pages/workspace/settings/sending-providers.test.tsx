import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsList,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  ConnectionResource,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId.tsx'
import { Route as noticesRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/delivery-notifications.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailIntegration,
  testId,
  workspace as workspacePayload,
  siteProvider,
  SHOPIFY_SETUP_PROVIDER,
} from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount, withSearch } from '../../../test/routeMount.ts'
import {
  connection,
  genericSender,
  madeUpBotProvider,
  madeUpBuiltInProvider,
  madeUpProvider,
} from '../../../test/sendingProviders.ts'
import { worker } from '../../../test/worker.ts'
import { DeliveryNotificationsPage } from './delivery-notifications.tsx'
import { SendingProvidersPage } from './sending-providers.tsx'
import { SendingSenderPage } from './sending-sender.tsx'

const account: ConnectionResource = {
  id: testId(10),
  name: 'Marketing relay',
  providerId: 'smtp',
  settingsVersion: 1,
  paused: false,
  managed: false,
  canChangeAuthorization: true,
  canSetPause: true,
  canDelete: true,
  orderSubscriptionState: 'inactive',
}

function sender(id: number, name: string, from: string) {
  return emailIntegration(testId(id), name, {
    config: { kind: 'connectedSmtp', connectionId: account.id, from, fromName: '' },
  })
}

const catalog = handleSiteConnectionsCatalog({
  body: [
    siteProvider({
      providerId: 'smtp',
      displayName: 'SMTP',
      description: '',
      documentationUrl: '',
      categories: ['email'],
      capabilities: ['emailSend'],
      setup: 'accountSchema',
      accountSchema: JSON.stringify({
        type: 'object',
        required: ['host'],
        properties: { host: { type: 'string', title: 'Server host' } },
      }),
      smsSendSchema: '',
      setupKind: 'accountSchema',
      useSchemas: {},
      sendersPerAccount: 'many',
      accountNoun: 'account',
      accountNounPlural: 'accounts',
      builtIn: false,
      inboundAdapters: [],
      logoHash: '',
    }),
  ],
})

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
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsCatalog({ body: data.catalog ?? [] }),
    handleSiteConnectionsList({ body: data.connections ?? [] }),
    handleSiteIntegrationsList({ body: data.senders ?? [] }),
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
  const relay = connection(10, 'fixture-sender', { name: 'Main relay' })
  const backup = connection(11, 'fixture-sender', { name: 'Backup relay', paused: true })
  serve(manager, {
    catalog: [madeUpProvider, madeUpBuiltInProvider, SHOPIFY_SETUP_PROVIDER],
    connections: [relay, backup, connection(12, 'shopify', { name: 'Store' })],
    senders: [
      genericSender(
        1,
        { providerId: 'fixture-sender', connectionId: relay.id, address: 'news@example.com' },
        { authorizationRefused: true },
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
  await expect.element(row.getByText('Email, SMS')).toBeVisible()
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

test('opens settings for a bot that has no account yet', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const bot = emailIntegration(testId(7), 'Study club', {
    channel: 'telegram',
    provider: 'telegram',
    config: { kind: 'telegram', token: '', botId: 7, username: 'study_bot' },
    inbound: { adapter: 'telegram', values: {}, secretsSet: ['secret'], secretsRetiring: [] },
    warnings: [],
    inboundAdapters: [],
    attachmentSettings: { kind: 'connectedTelegram' },
  })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteIntegrationsGet({ body: bot }),
    handleSiteIntegrationsList({ body: [bot] }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )
  const { screen } = await renderWithRouter(
    <SendingSenderPage />,
    routeMount(senderRoute, { workspaceId: workspace.id, senderId: bot.id }),
  )
  await expect.element(screen.getByRole('heading', { name: bot.name })).toBeVisible()
  await expect.element(screen.getByText('@study_bot')).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'View webhook' })).toBeVisible()
  await expectAccessible()
  await expect
    .element(screen.getByRole('link', { name: 'Edit sender' }))
    .toHaveAttribute(
      'href',
      `/workspaces/${workspace.id}/settings/sending-providers/senders/${bot.id}/edit`,
    )
})

test('opens delivery notifications directly with read-only access', async () => {
  const workspace = workspacePayload({ permissions: [] })
  const record = sender(2, 'Announcements', 'updates@example.com')
  const reads: string[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteIntegrationsGet(({ params }) => {
      reads.push(params.id)
      return HttpResponse.json(record)
    }),
  )
  const { screen } = await renderWithRouter(
    <DeliveryNotificationsPage />,
    routeMount(noticesRoute, { workspaceId: workspace.id, senderId: record.id }),
  )

  await expect
    .element(screen.getByRole('heading', { name: 'Inbound callbacks: Announcements' }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Regenerate URL' }))
    .not.toBeInTheDocument()
  expect(reads).toEqual([record.id])
})

test('shows an unavailable sender at its direct address', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const reads: string[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteIntegrationsGet(({ params }) => {
      reads.push(params.id)
      return problem(404)
    }),
  )
  const { screen } = await renderWithRouter(
    <SendingSenderPage />,
    routeMount(senderRoute, { workspaceId: workspace.id, senderId: testId(99) }),
  )

  await expect.element(screen.getByText('404', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Edit sender' })).not.toBeInTheDocument()
  expect(reads).toEqual([testId(99)])
})
