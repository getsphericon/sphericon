import { expect, test } from 'vitest'

import {
  handleSiteConnectionsCatalog,
  handleSiteConnectionsList,
  handleSiteWorkspacesList,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsSaveCredentials,
} from '../../generated/site/msw.gen.ts'
import type { ConnectionResource, SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { Route as senderRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  emailIntegration,
  genericEmailConfig,
  testId,
  workspace,
  siteProvider,
} from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { SenderModal } from './settings/sending-sender.tsx'

function connection(id: string, providerId: string, name: string): ConnectionResource {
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
  }
}

const botAccount = connection(testId(46), 'telegram', 'News bot account')
const otherBot = connection(testId(48), 'telegram', 'Other bot account')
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
  telegram: sender({
    channel: 'telegram',
    provider: 'telegram',
    editableSettings: { config: { kind: 'connectedTelegram', connectionId: botAccount.id } },
    config: {
      kind: 'connectedTelegram',
      connectionId: botAccount.id,
      botId: 7000000001,
      username: 'acme_news_bot',
    },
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
  save = handleSiteIntegrationsSaveCredentials({ body: integration }),
) {
  const ws = workspace({ permissions: ['integrations:manage'] })
  worker.use(
    handleSiteWorkspacesList({ body: [ws] }),
    handleSiteIntegrationsGet({ body: integration }),
    save,
    handleSiteConnectionsList({
      body: [relayAccount, botAccount, otherBot, smsAccount],
    }),
    handleSiteConnectionsCatalog({
      body: [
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
      ],
    }),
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

async function chooseConnection(screen: Screen, dialog: Screen, name: string) {
  await dialog.getByRole('combobox', { name: 'Connection' }).click()
  await screen.getByRole('option', { name }).click()
}

test("saves a generic email sender with the values of its Provider's use schema", async () => {
  const bodies: unknown[] = []
  const { dialog } = await open(
    senders.smtp,
    handleSiteIntegrationsSaveCredentials(recording(bodies, senders.smtp)),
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

test('saves a Telegram sender on another bot Connection without the bot profile', async () => {
  const bodies: unknown[] = []
  const { screen, dialog } = await open(
    senders.telegram,
    handleSiteIntegrationsSaveCredentials(recording(bodies, senders.telegram)),
  )

  await chooseConnection(screen, dialog, otherBot.name)
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ config: { kind: 'connectedTelegram', connectionId: otherBot.id } }])
})

test('saves an SMS sender without the callbacks flag the API only reads', async () => {
  const bodies: unknown[] = []
  const { dialog } = await open(
    senders.sms,
    handleSiteIntegrationsSaveCredentials(recording(bodies, senders.sms)),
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
  const { dialog } = await open(sms, handleSiteIntegrationsSaveCredentials(recording(bodies, sms)))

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
    handleSiteIntegrationsSaveCredentials(() =>
      problem(400, { errors: { 'config.values.from': 'Use an address from this account.' } }),
    ),
  )

  await dialog.getByLabelText(/^From address/).fill('wrong@example.com')
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect.element(dialog.getByLabelText(/^From address/)).toBeInvalid()
  await expect.element(dialog.getByText('Use an address from this account.')).toBeVisible()
})
