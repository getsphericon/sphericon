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
} from '../../../generated/site/types.gen.ts'
import { zProviderCapability } from '../../../generated/site/zod.gen.ts'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailIntegration,
  siteProvider,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { NewSenderModal } from './new-sending-account-sender.tsx'

const object = (required: string[], properties: Record<string, unknown>) =>
  JSON.stringify({ type: 'object', required, properties, additionalProperties: false })

// A made-up Provider the console has never heard of: only its use schemas describe its senders
// (ADR 0319). It sends SMS through the typed kind, and email and Telegram through the generic one.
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
  smsSendSchema: object(['from'], { from: { type: 'string', title: 'From number' } }),
  useSchemas,
  accountNoun: 'workspace',
  accountNounPlural: 'workspaces',
})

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
    handleSiteIntegrationsCreate(async ({ request }) => {
      created.push(await request.json())
      return new Response(JSON.stringify(saved), {
        status: 201,
        headers: { 'content-type': 'application/json' },
      })
    }),
  ])
  // The typed kind keeps the Channel it serves; the schemas the Provider adds are the other choices.
  await expect.element(screen.getByRole('dialog', { name: 'Add sender' })).toBeVisible()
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
