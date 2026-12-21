import { http } from 'msw'
import { expect, test } from 'vitest'

import { ProviderCapability as zProviderCapability } from '../../../generated/site-orval/forms.ts'
import type {
  ConnectionDetails,
  SiteIntegrationResource,
  SiteCreateIntegrationInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteAuditListUrl } from '../../../generated/site-orval/site-audit/site-audit.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsCheckMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteIntegrationsCreateUrl } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailIntegration,
  siteProvider,
  noProviderLimit,
  standing,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { NewSenderModal } from './new-sending-account-sender.tsx'

const object = (required: string[], properties: Record<string, unknown>) =>
  JSON.stringify({ type: 'object', required, properties, additionalProperties: false })

// A made-up Provider the console has never heard of: only its use schemas describe its senders
// (ADR 0319). It sends email and SMS through the generic kind, and Telegram too.
const useSchemas = {
  emailSend: object(['from'], { from: { type: 'string', title: 'From address' } }),
  smsSend: object(['from'], { from: { type: 'string', title: 'From number' } }),
  telegramBot: object(['chat'], { chat: { type: 'string', title: 'Chat' } }),
}
const madeUp = siteProvider({
  providerId: 'fixture-sender',
  displayName: 'Fixture Sender',
  description: 'A made-up Provider.',
  documentationUrl: '',
  categories: ['email'],
  capabilities: zProviderCapability.options.filter((capability) => capability in useSchemas),
  setup: 'accountSchema',
  accountSchema: object(['apiKey'], { apiKey: { type: 'string', title: 'API key' } }),
  useSchemas,
  accountNoun: 'workspace',
  accountNounPlural: 'workspaces',
})

const account: ConnectionDetails = {
  id: testId(10),
  name: 'Fixture Sender',
  providerId: 'fixture-sender',
  settingsVersion: 1,
  paused: false,
  managed: false,
  canChangeAuthorization: true,
  canSetPause: true,
  canDelete: true,
  orderSubscriptionState: 'inactive',
  ...noProviderLimit(),
  standing: standing(),
  needsAttention: false,
  waitingOrderEvents: 0,
}

const workspaceId = '101'

async function mount(extra: Parameters<typeof worker.use> = []) {
  worker.use(
    ...extra,
    getSiteWorkspacesListMockHandler([workspacePayload({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([madeUp]),
    getSiteConnectionsListMockHandler([account]),
    getSiteConnectionsGetMockHandler(account),
    getSiteConnectionsCheckMockHandler({
      access: 'available',
      permissions: [],
      features: [],
      warnings: [],
    }),
    getSiteIntegrationsListMockHandler([]),
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
  )
  return renderWithRouter(
    <NewSenderModal />,
    routeMount(newSenderRoute, {
      workspaceId,
      providerId: 'fixture-sender',
      accountId: account.id,
    }),
  )
}

test('draws the sender form of a made-up Provider from its use schema and sends the values as written', async () => {
  const created: unknown[] = []
  const saved: SiteIntegrationResource = emailIntegration(testId(1), 'hello@example.com')
  const { screen } = await mount([
    http.post<{ workspaceId: string }, SiteCreateIntegrationInput>(
      getSiteIntegrationsCreateUrl(':workspaceId'),
      async ({ request }) => {
        created.push(await request.json())
        return new Response(JSON.stringify(saved), {
          status: 201,
          headers: { 'content-type': 'application/json' },
        })
      },
    ),
  ])
  // Each schema the Provider publishes is a Channel to choose.
  await expect.element(screen.getByRole('dialog', { name: 'Add sender' })).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'From address' })).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'From number' })).not.toBeInTheDocument()
  await screen.getByText('SMS', { exact: true }).click()
  await expect.element(screen.getByRole('textbox', { name: 'From number' })).toBeVisible()
  await screen.getByText('Email', { exact: true }).click()
  await expectAccessible()

  await screen.getByRole('textbox', { name: 'From address' }).fill('hello@example.com')
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect
    .poll(() => created)
    .toEqual([
      {
        name: '',
        isDefault: false,
        config: {
          kind: 'generic',
          providerId: 'fixture-sender',
          connectionId: account.id,
          channel: 'email',
          values: { from: 'hello@example.com' },
        },
      },
    ])
})

test('shows a value the server refuses under its field', async () => {
  const { screen } = await mount([
    http.post<{ workspaceId: string }, SiteCreateIntegrationInput>(
      getSiteIntegrationsCreateUrl(':workspaceId'),
      () => siteRefusal(400, { fields: { 'config.values.from': 'From address is not valid.' } }),
    ),
  ])
  await screen.getByRole('textbox', { name: 'From address' }).fill('nobody')
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect.element(screen.getByText('From address is not valid.')).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'From address' })).toHaveValue('nobody')
})

test('draws no field the server fills (a read-only property) and sends none', async () => {
  const created: unknown[] = []
  const withBotName = {
    ...madeUp,
    useSchemas: {
      emailSend: object(['from', 'botName'], {
        from: { type: 'string', title: 'From address' },
        botName: { type: 'string', title: 'Bot name', readOnly: true },
      }),
    },
    capabilities: ['emailSend' as const],
    sendingChannels: ['email' as const],
  }
  const { screen } = await mount([
    getSiteConnectionsCatalogMockHandler([withBotName]),
    http.post<{ workspaceId: string }, SiteCreateIntegrationInput>(
      getSiteIntegrationsCreateUrl(':workspaceId'),
      async ({ request }) => {
        created.push(await request.json())
        return new Response(JSON.stringify(emailIntegration(testId(1), 'hello@example.com')), {
          status: 201,
          headers: { 'content-type': 'application/json' },
        })
      },
    ),
  ])
  await expect.element(screen.getByRole('textbox', { name: 'From address' })).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'Bot name' })).not.toBeInTheDocument()

  await screen.getByRole('textbox', { name: 'From address' }).fill('hello@example.com')
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect
    .poll(() => created)
    .toMatchObject([{ config: { values: { from: 'hello@example.com' } } }])
  expect(JSON.stringify(created)).not.toContain('botName')
})
