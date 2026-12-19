import { expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsGet,
  handleSiteConnectionsList,
  handleSiteIntegrationsCreate,
  handleSiteIntegrationsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  ConnectionResource,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId_/senders/new.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { emailIntegration, testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { NewSendingAccountSenderPage } from './new-sending-account-sender.tsx'

const object = (required: string[], properties: Record<string, unknown>) =>
  JSON.stringify({ type: 'object', required, properties, additionalProperties: false })

// A made-up Provider the console has never heard of: only its use schemas describe its senders
// (ADR 0319). It sends SMS through the typed kind, and email and Telegram through the generic one.
const madeUp: SiteProviderCatalogEntry = {
  providerId: 'fixture-sender',
  displayName: 'Fixture Sender',
  description: 'A made-up Provider.',
  documentationUrl: '',
  categories: ['email'],
  capabilities: ['emailSend', 'smsSend', 'telegramBot'],
  setup: 'sms',
  setupKind: 'accountSchema',
  accountSchema: object(['apiKey'], { apiKey: { type: 'string', title: 'API key' } }),
  smsSendSchema: object(['from'], { from: { type: 'string', title: 'From number' } }),
  useSchemas: {
    emailSend: object(['from'], { from: { type: 'string', title: 'From address' } }),
    smsSend: object(['from'], { from: { type: 'string', title: 'From number' } }),
    telegramBot: object(['chat'], { chat: { type: 'string', title: 'Chat' } }),
  },
  sendersPerAccount: 'one',
  accountNoun: 'workspace',
  accountNounPlural: 'workspaces',
  builtIn: false,
  inboundAdapters: [],
  logoHash: '',
}

const account: ConnectionResource = {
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
}

const workspaceId = '101'

async function mount(extra: Parameters<typeof worker.use> = []) {
  worker.use(
    ...extra,
    handleSiteWorkspacesList({
      body: [workspacePayload({ permissions: ['integrations:manage'] })],
    }),
    handleSiteConnectionsCatalog({ body: [madeUp] }),
    handleSiteConnectionsList({ body: [account] }),
    handleSiteConnectionsGet({ body: account }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteAuditList(() => problem(402)),
  )
  return renderWithRouter(
    <NewSendingAccountSenderPage />,
    routeMount(newSenderRoute, { workspaceId, connectionId: account.id }),
  )
}

test('draws the sender form of a made-up Provider from its use schema and sends the values as written', async () => {
  const created: unknown[] = []
  const saved: SiteIntegrationResource = emailIntegration(testId(1), 'hello@example.com')
  const { screen } = await mount([
    handleSiteIntegrationsCreate(async ({ request }) => {
      created.push(await request.json())
      return new Response(JSON.stringify(saved), {
        status: 201,
        headers: { 'content-type': 'application/json' },
      })
    }),
  ])
  // The typed kind keeps the Channel it serves; the schemas the Provider adds are the other choices.
  await expect.element(screen.getByRole('textbox', { name: 'From number' })).toBeVisible()
  await screen.getByText('Email', { exact: true }).click()
  await expect.element(screen.getByRole('textbox', { name: 'From address' })).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'From number' })).not.toBeInTheDocument()
  await expectAccessible()

  await screen.getByRole('textbox', { name: 'From address' }).fill('hello@example.com')
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect
    .poll(() => created)
    .toEqual([
      {
        name: '',
        isDefault: false,
        maxPerSecond: null,
        maxPerDay: null,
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
    handleSiteIntegrationsCreate(() =>
      problem(400, {
        detail: 'From address is not valid.',
        errors: { 'config.values.from': 'From address is not valid.' },
      }),
    ),
  ])
  await screen.getByText('Email', { exact: true }).click()
  await screen.getByRole('textbox', { name: 'From address' }).fill('nobody')
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect.element(screen.getByText('From address is not valid.')).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'From address' })).toHaveValue('nobody')
})
