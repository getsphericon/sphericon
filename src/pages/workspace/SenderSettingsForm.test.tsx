import { expect, test } from 'vitest'

import {
  handleSiteConnectionsCatalog,
  handleSiteConnectionsList,
  handleSiteWorkspacesList,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsSaveCredentials,
} from '../../generated/site/msw.gen.ts'
import type { ConnectionResource, SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { Route as editRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { emailIntegration, testId, workspace } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { EditSenderSettingsPage } from './settings/sender-credentials.tsx'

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

const sesAccount = connection(testId(45), 'ses', 'Email account')
const botAccount = connection(testId(46), 'telegram', 'News bot account')
const otherBot = connection(testId(48), 'telegram', 'Other bot account')
const smsAccount = connection(testId(47), 'twilio', 'SMS account')
const relayAccount = connection(testId(44), 'smtp', 'Relay account')

const sender = (over: Partial<SiteIntegrationResource>) =>
  emailIntegration(testId(1), 'Sender', { isDefault: true, ...over })

// The sender as the API reads it, with the read-only keys of each kind.
const senders = {
  smtp: sender({
    provider: 'postmark',
    editableSettings: {
      config: {
        kind: 'connectedSmtp',
        connectionId: relayAccount.id,
        from: 'a@acme.com',
        fromName: 'Acme',
      },
    },
    config: {
      kind: 'connectedSmtp',
      connectionId: relayAccount.id,
      from: 'a@acme.com',
      fromName: 'Acme',
    },
  }),
  ses: sender({
    provider: 'ses',
    editableSettings: {
      config: {
        kind: 'connectedSes',
        connectionId: sesAccount.id,
        from: 'a@acme.com',
        fromName: 'Acme',
        configurationSet: 'marketing',
      },
    },
    config: {
      kind: 'connectedSes',
      connectionId: sesAccount.id,
      from: 'a@acme.com',
      fromName: 'Acme',
      configurationSet: 'marketing',
      configurationSetMissing: false,
      compatible: false,
    },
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
        kind: 'connectedSms',
        connectionId: smsAccount.id,
        settings: { from: '+15017250604' },
      },
    },
    config: {
      kind: 'connectedSms',
      connectionId: smsAccount.id,
      settings: { from: '+15017250604' },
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
      body: [relayAccount, sesAccount, botAccount, otherBot, smsAccount],
    }),
    handleSiteConnectionsCatalog({
      body: [
        {
          providerId: 'twilio',
          displayName: 'Twilio',
          description: '',
          documentationUrl: '',
          maturity: 'stable',
          categories: ['sms'],
          capabilities: ['smsSend'],
          setup: 'sms',
          logoHash: '',
          accountSchema: '',
          smsSendSchema: JSON.stringify({
            type: 'object',
            properties: {
              from: { type: 'string', title: 'Send from' },
              region: { type: 'string', title: 'Region' },
            },
            required: ['from'],
          }),
          setupKind: 'accountSchema',
          useSchemas: {},
          sendersPerAccount: 'many',
          accountNoun: 'account',
          accountNounPlural: 'accounts',
          builtIn: false,
          inboundAdapters: [],
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(
    <EditSenderSettingsPage />,
    routeMount(editRoute, { workspaceId: ws.id, senderId: integration.id }),
  )
  return { screen, dialog: screen }
}

async function chooseConnection(screen: Screen, dialog: Screen, name: string) {
  await dialog.getByRole('combobox', { name: 'Connection' }).click()
  await screen.getByRole('option', { name }).click()
}

test('saves an SMTP sender with its From settings as the input has them', async () => {
  const bodies: unknown[] = []
  const { dialog } = await open(
    senders.smtp,
    handleSiteIntegrationsSaveCredentials(recording(bodies, senders.smtp)),
  )

  await dialog.getByLabelText(/^From address/).fill('b@acme.com')
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        config: {
          kind: 'connectedSmtp',
          connectionId: relayAccount.id,
          from: 'b@acme.com',
          fromName: 'Acme',
        },
      },
    ])
})

test('saves an SES sender without the keys the API only reads', async () => {
  const bodies: unknown[] = []
  const { dialog } = await open(
    senders.ses,
    handleSiteIntegrationsSaveCredentials(recording(bodies, senders.ses)),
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
          kind: 'connectedSes',
          connectionId: sesAccount.id,
          from: 'b@acme.com',
          fromName: 'Acme',
          configurationSet: 'marketing',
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
          kind: 'connectedSms',
          connectionId: smsAccount.id,
          settings: { from: '+15017250605' },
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
        kind: 'connectedSms',
        connectionId: smsAccount.id,
        settings: { from: '+15017250604', region: 'us1' },
      },
    },
    config: {
      kind: 'connectedSms',
      connectionId: smsAccount.id,
      settings: { from: '+15017250604', region: 'us1' },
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
          kind: 'connectedSms',
          connectionId: smsAccount.id,
          settings: { from: '+15017250605', region: 'us1' },
        },
      },
    ])
})

test('marks the exact From field when the server refuses the address', async () => {
  const { dialog } = await open(
    senders.smtp,
    handleSiteIntegrationsSaveCredentials(() =>
      problem(400, { errors: { 'config.from': 'Use an address from this account.' } }),
    ),
  )

  await dialog.getByLabelText(/^From address/).fill('wrong@example.com')
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect.element(dialog.getByLabelText(/^From address/)).toBeInvalid()
  await expect.element(dialog.getByText('Use an address from this account.')).toBeVisible()
})
