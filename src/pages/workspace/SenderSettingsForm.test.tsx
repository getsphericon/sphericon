import { http } from 'msw'
import { expect, test } from 'vitest'

import type {
  ConnectionDetails,
  SiteIntegrationResource,
  SiteSaveIntegrationCredentialsInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsListMockHandler,
  getSiteConnectionsCatalogMockHandler,
} from '../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteIntegrationsSaveCredentialsMockHandler,
  getSiteIntegrationsGetMockHandler,
} from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteIntegrationsSaveCredentialsUrl } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as senderRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  emailIntegration,
  genericEmailConfig,
  siteProvider,
  noProviderLimit,
  standing,
  testId,
  workspace,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { SenderModal } from './settings/sending-sender.tsx'

function connection(id: string, providerId: string, name: string): ConnectionDetails {
  return {
    id,
    providerId,
    name,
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
}

const smsAccount = connection(testId(47), 'twilio', 'SMS account')
const relayAccount = connection(testId(44), 'smtp', 'Relay account')

const sender = (over: Partial<SiteIntegrationResource>) =>
  emailIntegration(testId(1), 'Sender', { isDefault: true, ...over })

// The sender as the API reads it, with the read-only keys of each kind.
const senders = {
  smtp: sender({
    editableSettings: {
      config: {
        kind: 'generic',
        providerId: 'smtp',
        channel: 'email',
        connectionId: relayAccount.id,
        values: { from: 'a@acme.com', fromName: 'Acme' },
      },
    },
    config: genericEmailConfig(relayAccount.id, 'a@acme.com', 'Acme'),
  }),
  sms: sender({
    channel: 'sms',
    provider: 'twilio',
    editableSettings: {
      config: {
        kind: 'generic',
        providerId: 'twilio',
        connectionId: smsAccount.id,
        channel: 'sms',
        values: { from: '+15017250604' },
      },
    },
    config: {
      kind: 'generic',
      providerId: 'twilio',
      connectionId: smsAccount.id,
      channel: 'sms',
      values: { from: '+15017250604' },
      address: '+15017250604',
      callbackSetup: 'registered' as const,
    },
  }),
}

async function open(
  integration: SiteIntegrationResource,
  save = getSiteIntegrationsSaveCredentialsMockHandler(integration),
) {
  const ws = workspace({ permissions: ['integrations:manage'] })
  worker.use(
    getSiteWorkspacesListMockHandler([ws]),
    getSiteIntegrationsGetMockHandler(integration),
    getSiteConnectionsGetMockHandler(
      'connectionId' in integration.config && integration.config.connectionId === smsAccount.id
        ? smsAccount
        : relayAccount,
    ),
    save,
    getSiteConnectionsListMockHandler([relayAccount, smsAccount]),
    getSiteConnectionsCatalogMockHandler([
      siteProvider({
        providerId: 'smtp',
        displayName: 'SMTP',
        description: '',
        documentationUrl: '',
        maturity: 'stable',
        categories: ['email'],
        capabilities: ['emailSend'],
        setup: 'accountSchema',
        logoHash: '',
        accountSchema: '',
        useSchemas: {
          emailSend: JSON.stringify({
            type: 'object',
            required: ['from'],
            properties: {
              from: { type: 'string', title: 'From address', 'x-identity': true },
              fromName: { type: 'string', title: 'From name' },
            },
          }),
        },
      }),
      siteProvider({
        providerId: 'twilio',
        displayName: 'Twilio',
        description: '',
        documentationUrl: '',
        maturity: 'stable',
        categories: ['sms'],
        capabilities: ['smsSend'],
        setup: 'accountSchema',
        logoHash: '',
        accountSchema: '',
        useSchemas: {
          smsSend: JSON.stringify({
            type: 'object',
            properties: {
              from: { type: 'string', title: 'Send from' },
              region: { type: 'string', title: 'Region' },
            },
            required: ['from'],
          }),
        },
      }),
    ]),
  )
  const { screen } = await renderWithRouter(
    <SenderModal />,
    routeMount(senderRoute, {
      workspaceId: ws.id,
      providerId: 'smtp',
      accountId: 'connectionId' in integration.config ? integration.config.connectionId : 'account',
      senderId: integration.id,
    }),
  )
  return { screen, dialog: screen }
}

test("saves a generic email sender with the values of its Provider's use schema", async () => {
  const bodies: unknown[] = []
  const { dialog } = await open(
    senders.smtp,
    http.put<{ workspaceId: string; integrationId: string }, SiteSaveIntegrationCredentialsInput>(
      getSiteIntegrationsSaveCredentialsUrl(':workspaceId', ':integrationId'),
      recording(bodies, senders.smtp),
    ),
  )

  await expect.element(dialog.getByLabelText(/^From address/)).toHaveValue('a@acme.com')
  await expectAccessible()
  await dialog.getByLabelText(/^From address/).fill('b@acme.com')
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        config: {
          kind: 'generic',
          providerId: 'smtp',
          channel: 'email',
          connectionId: relayAccount.id,
          values: { from: 'b@acme.com', fromName: 'Acme' },
        },
      },
    ])
})

test('saves an SMS sender without the callbacks flag the API only reads', async () => {
  const bodies: unknown[] = []
  const { dialog } = await open(
    senders.sms,
    http.put<{ workspaceId: string; integrationId: string }, SiteSaveIntegrationCredentialsInput>(
      getSiteIntegrationsSaveCredentialsUrl(':workspaceId', ':integrationId'),
      recording(bodies, senders.sms),
    ),
  )

  await dialog.getByLabelText(/^Send from/).fill('+15017250605')
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        config: {
          kind: 'generic',
          providerId: 'twilio',
          connectionId: smsAccount.id,
          channel: 'sms',
          values: { from: '+15017250605' },
        },
      },
    ])
})

test('saves an SMS sender with the choices its number depends on', async () => {
  const bodies: unknown[] = []
  const sms = sender({
    channel: 'sms',
    provider: 'twilio',
    editableSettings: {
      config: {
        kind: 'generic',
        providerId: 'twilio',
        connectionId: smsAccount.id,
        channel: 'sms',
        values: { from: '+15017250604', region: 'us1' },
      },
    },
    config: {
      kind: 'generic',
      providerId: 'twilio',
      connectionId: smsAccount.id,
      channel: 'sms',
      values: { from: '+15017250604', region: 'us1' },
      address: '+15017250604',
      callbackSetup: 'registered' as const,
    },
  })
  const { dialog } = await open(
    sms,
    http.put<{ workspaceId: string; integrationId: string }, SiteSaveIntegrationCredentialsInput>(
      getSiteIntegrationsSaveCredentialsUrl(':workspaceId', ':integrationId'),
      recording(bodies, sms),
    ),
  )

  await dialog.getByLabelText(/^Send from/).fill('+15017250605')
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        config: {
          kind: 'generic',
          providerId: 'twilio',
          connectionId: smsAccount.id,
          channel: 'sms',
          values: { from: '+15017250605', region: 'us1' },
        },
      },
    ])
})

test('marks the exact From field when the server refuses the address', async () => {
  const { dialog } = await open(
    senders.smtp,
    http.put<{ workspaceId: string; integrationId: string }, SiteSaveIntegrationCredentialsInput>(
      getSiteIntegrationsSaveCredentialsUrl(':workspaceId', ':integrationId'),
      () =>
        siteRefusal(400, { fields: { 'config.values.from': 'Use an address from this account.' } }),
    ),
  )

  await dialog.getByLabelText(/^From address/).fill('wrong@example.com')
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect.element(dialog.getByLabelText(/^From address/)).toBeInvalid()
  await expect.element(dialog.getByText('Use an address from this account.')).toBeVisible()
})
