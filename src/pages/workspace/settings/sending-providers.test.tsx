import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsCreate,
  handleSiteConnectionsDependencies,
  handleSiteConnectionsList,
  handleSiteIntegrationsCreate,
  handleSiteIntegrationsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { ConnectionResource } from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { answerOf } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { emailIntegration, testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { SendingProvidersPage } from './sending-providers.tsx'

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
const unused = { ...account, id: testId(11), name: 'Backup relay', paused: true }

function sender(id: number, name: string, from: string) {
  return emailIntegration(testId(id), name, {
    config: { kind: 'connectedSmtp', connectionId: account.id, from, fromName: '' },
  })
}

const catalog = handleSiteConnectionsCatalog({
  body: [
    {
      providerId: 'smtp',
      displayName: 'SMTP',
      description: '',
      documentationUrl: '',
      maturity: '',
      categories: ['email'],
      capabilities: ['emailSend'],
      setup: 'smtp',
      accountSchema: JSON.stringify({
        type: 'object',
        required: ['host'],
        properties: { host: { type: 'string', title: 'Server host' } },
      }),
      smsSendSchema: '',
      logoHash: '',
    },
  ],
})

test('groups senders and shows an unused sending account', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account, unused] }),
    handleSiteIntegrationsList({
      body: [
        { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true },
        sender(2, 'Announcements', 'updates@example.com'),
      ],
    }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const marketing = screen.getByRole('region', { name: 'Marketing relay' })
  const newsletter = marketing.getByRole('row', { name: /Newsletter/ })
  await expect.element(newsletter.getByText('news@example.com')).toBeVisible()
  await expect.element(newsletter.getByText('Email')).toBeVisible()
  await expect.element(newsletter.getByText('Default')).toBeVisible()
  await expect.element(newsletter.getByText('Enabled')).toBeVisible()
  await expect.element(marketing.getByRole('row', { name: /Announcements/ })).toBeVisible()
  const backup = screen.getByRole('region', { name: 'Backup relay' })
  await expect.element(backup.getByText('No senders use this connection.')).toBeVisible()
  await expect.element(backup.getByText('Paused')).toBeVisible()
  await expectAccessible()
})

test('adds a sender to the selected account', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const backup = { ...unused, paused: false }
  const first = { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true }
  const added = emailIntegration(testId(2), 'sales@example.com', {
    config: {
      kind: 'connectedSmtp',
      connectionId: backup.id,
      from: 'sales@example.com',
      fromName: '',
    },
  })
  const records = [first]
  const requests: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account, backup] }),
    handleSiteIntegrationsList(() => HttpResponse.json(records)),
    handleSiteIntegrationsCreate(async ({ request }) => {
      requests.push(await request.json())
      records.push(added)
      return HttpResponse.json(added, { status: 201 })
    }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const group = screen.getByRole('region', { name: 'Backup relay' })
  await group.getByRole('button', { name: 'Add sender' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add sender to Backup relay' })
  await dialog.getByRole('textbox', { name: 'From address' }).fill('sales@example.com')
  await dialog.getByRole('button', { name: 'Add sender' }).click()
  await expect.element(group.getByRole('row', { name: /sales@example.com/ })).toBeVisible()
  expect(requests).toMatchObject([
    {
      config: { kind: 'connectedSmtp', connectionId: backup.id, from: 'sales@example.com' },
    },
  ])
})

test('a read-only Member can see channel settings and an empty account list', async () => {
  const workspace = workspacePayload({ permissions: [], requireConfirmedOptIn: true })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteIntegrationsList({ body: [] }),
    catalog,
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await expect.element(screen.getByText('No providers connected yet')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Add integration' }))
    .not.toBeInTheDocument()
  await screen.getByRole('tab', { name: 'Channel settings' }).click()
  await expect.element(screen.getByRole('heading', { name: 'Confirmed opt-in' })).toBeVisible()
  await expectAccessible()
})

test('reviews dependencies before removing an account with senders', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const newsletter = { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account] }),
    handleSiteConnectionsDependencies({
      body: { senders: [{ id: newsletter.id, name: newsletter.name }], orderSubscription: false },
    }),
    handleSiteIntegrationsList({ body: [newsletter] }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const group = screen.getByRole('region', { name: 'Marketing relay' })
  await group.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(dialog.getByText('Newsletter')).toBeVisible()
  await expect
    .element(dialog.getByRole('button', { name: 'Delete connection' }))
    .not.toBeInTheDocument()
})

test('connects SMTP and resumes the saved account after cancelling sender setup', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const connections: ConnectionResource[] = []
  const senders: ReturnType<typeof sender>[] = []
  const added = {
    ...sender(1, 'News', 'news@example.com'),
    isDefault: true,
    config: {
      kind: 'connectedSmtp' as const,
      connectionId: account.id,
      from: 'news@example.com',
      fromName: 'News',
    },
  }
  const authorizationAnswers = new Map([
    ['wrong.example.com', () => problem(403, { detail: 'The server denied access.' })],
    [
      'relay.example.com',
      () => {
        connections.push(account)
        return HttpResponse.json(account, { status: 201 })
      },
    ],
  ])
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList(() => HttpResponse.json(connections)),
    handleSiteConnectionsCreate(async ({ request }) => {
      const body = await request.json()
      return answerOf(authorizationAnswers, body.authorization.host ?? '')()
    }),
    handleSiteIntegrationsList(() => HttpResponse.json(senders)),
    handleSiteIntegrationsCreate(() => {
      senders.push(added)
      return HttpResponse.json(added, { status: 201 })
    }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'Add integration' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('button', { name: 'SMTP' }).click()
  await dialog.getByRole('textbox', { name: 'Name', exact: true }).fill(account.name)
  const host = dialog.getByRole('textbox', { name: 'Server host' })
  await host.fill('wrong.example.com')
  await dialog.getByRole('button', { name: 'Review', exact: true }).click()
  await dialog.getByRole('button', { name: 'Add connection' }).click()
  await expect.element(screen.getByText('The server denied access.')).toBeVisible()
  await host.fill('relay.example.com')
  await dialog.getByRole('button', { name: 'Review', exact: true }).click()
  await dialog.getByRole('button', { name: 'Add connection' }).click()
  await expect.element(dialog.getByRole('textbox', { name: 'From address' })).toBeVisible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()

  const saved = screen.getByRole('region', { name: account.name })
  await saved.getByRole('button', { name: 'Add sender' }).click()
  await dialog.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await dialog.getByRole('textbox', { name: 'From name' }).fill('News')
  await dialog.getByRole('button', { name: 'Add sender' }).click()
  await expect.element(saved.getByRole('row', { name: /News/ }).getByText('Default')).toBeVisible()
})

test('reuses an existing Telegram account for a sender from the provider picker', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const bot = { ...account, providerId: 'telegram', name: 'News bot account' }
  const added = emailIntegration(testId(1), 'News bot', {
    channel: 'telegram',
    provider: 'telegram',
    isDefault: true,
    config: {
      kind: 'connectedTelegram',
      connectionId: bot.id,
      botId: 7000000001,
      username: 'news_bot',
    },
  })
  const senders: ReturnType<typeof sender>[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [bot] }),
    handleSiteConnectionsCatalog({
      body: [
        {
          providerId: 'telegram',
          displayName: 'Telegram Bot',
          description: '',
          documentationUrl: '',
          maturity: '',
          categories: ['messaging'],
          capabilities: ['telegramBot'],
          setup: 'telegram',
          accountSchema: '',
          smsSendSchema: '',
          logoHash: '',
        },
      ],
    }),
    handleSiteIntegrationsList(() => HttpResponse.json(senders)),
    handleSiteIntegrationsCreate(async ({ request }) => {
      const body = await request.json()
      expect(body.config).toMatchObject({ kind: 'connectedTelegram', connectionId: bot.id })
      senders.push(added)
      return HttpResponse.json(added, { status: 201 })
    }),
    handleSiteAuditList(() => problem(402)),
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'Add integration' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('button', { name: 'Telegram Bot' }).click()
  await dialog.getByRole('button', { name: bot.name }).click()
  await dialog.getByRole('button', { name: 'Add sender' }).click()
  const group = screen.getByRole('region', { name: bot.name })
  const row = group.getByRole('row', { name: /News bot/ })
  await expect.element(row.getByText('Telegram')).toBeVisible()
  await expect.element(row.getByText('Default')).toBeVisible()
})
