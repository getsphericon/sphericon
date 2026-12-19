import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsList,
  handleSiteConnectionsSenderOptions,
  handleSiteWorkspacesList,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsRegenerateKey,
  handleSiteIntegrationsList,
  handleSiteIntegrationsSaveCredentials,
  handleSiteIntegrationsUpdate,
  handleSiteSendingDomainsList,
  handleSiteSetupChecklistGet,
} from '../../../generated/site/msw.gen.ts'
import type {
  ConnectionResource,
  Permission,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
  SiteTelegramConfig,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { Route as noticesRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/delivery-notifications.tsx'
import { Route as editSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/edit.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailIntegration,
  page,
  testId,
  workspace as workspacePayload,
  siteProvider,
} from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { recording } from '../../../test/recording.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { DeliveryNotificationsPage } from './delivery-notifications.tsx'
import { EditSenderSettingsPage } from './sender-credentials.tsx'

const smtp = emailIntegration(testId(1), 'Primary SMTP', {
  isDefault: true,
  hookUrl: 'https://app.test/hooks/omik_one',
})

// The Workspace as the signed-in User sees it: writing Integrations needs integrations:manage.
const workspaceWith = (permissions: Permission[]): SiteWorkspaceResource =>
  workspacePayload({
    postalAddress: null,
    permissions,
    role: 'member',
  })
const manager = workspaceWith(['integrations:manage'])

// The sender a test lists is the one whose page it opens: its inbound settings or its credentials.
let listed: SiteIntegrationResource | undefined
let lastRouter: Awaited<ReturnType<typeof renderWithRouter>>['router'] | undefined

async function render(workspace = manager, kind: 'notices' | 'edit' = 'notices') {
  worker.use(handleSiteWorkspacesList({ body: [workspace] }))
  const senderId = listed?.id ?? smtp.id
  const { screen, router } =
    kind === 'notices'
      ? await renderWithRouter(
          <DeliveryNotificationsPage />,
          routeMount(noticesRoute, { workspaceId: workspace.id, senderId }),
        )
      : await renderWithRouter(
          <EditSenderSettingsPage />,
          routeMount(editSenderRoute, { workspaceId: workspace.id, senderId }),
        )
  lastRouter = router
  return screen
}

const relayConnection = senderConnection(testId(44), 'smtp', 'Relay account')
const sesConnection = senderConnection(testId(45), 'ses', 'Email account')
const botConnection = senderConnection(testId(46), 'telegram', 'News bot account')
const twilioConnection = senderConnection(testId(47), 'twilio', 'SMS account')

// How the catalog describes the Provider of each Connection.
const PROVIDER_SETUPS: Pick<
  SiteProviderCatalogEntry,
  'providerId' | 'setup' | 'capabilities' | 'smsSendSchema'
>[] = [
  { providerId: 'smtp', setup: 'smtp', capabilities: ['emailSend'], smsSendSchema: '' },
  { providerId: 'ses', setup: 'ses', capabilities: ['emailSend'], smsSendSchema: '' },
  { providerId: 'telegram', setup: 'telegram', capabilities: ['telegramBot'], smsSendSchema: '' },
  {
    providerId: 'twilio',
    setup: 'sms',
    capabilities: ['smsSend'],
    smsSendSchema: JSON.stringify({
      type: 'object',
      properties: { from: { type: 'string' } },
      required: ['from'],
    }),
  },
]

function senderConnection(id: string, providerId: string, name: string): ConnectionResource {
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

async function chooseConnection(screen: Screen, dialog: Screen, name: string) {
  await dialog.getByRole('combobox', { name: 'Connection' }).click()
  await screen.getByRole('option', { name }).click()
}

// The list, and each Integration on its own: what an Integration's edit window opens with.
const list = (items: SiteIntegrationResource[]) => [
  ((listed = items[0]), handleSiteIntegrationsList({ body: items })),
  handleSiteIntegrationsGet(({ params }) => {
    const found = items.find((item) => item.id === params.id)
    return found ? HttpResponse.json(found) : problem(404)
  }),
]

// Without a license the history row action probes the Audit log and is not offered.
beforeEach(() => {
  worker.use(
    handleSiteAuditList(() => problem(402)),
    handleSiteConnectionsCatalog({
      body: PROVIDER_SETUPS.map((setup) =>
        siteProvider({
          ...setup,
          displayName: setup.providerId.toUpperCase(),
          description: '',
          documentationUrl: '',
          maturity: 'stable',
          categories: [],
          accountSchema: '',
          logoHash: '',
        }),
      ),
    }),
    handleSiteConnectionsList({
      body: [relayConnection, sesConnection, botConnection, twilioConnection],
    }),
    // A sender of email goes on to its domain once it is saved.
    handleSiteSendingDomainsList({ body: page([]) }),
    handleSiteSetupChecklistGet({ body: { dismissed: false, completedAt: null, senders: [] } }),
  )
})

const limited: SiteIntegrationResource = {
  ...smtp,
  maxPerSecond: 14,
  maxPerDay: 50000,
  providerLimit: {
    perSecond: { limit: 14, source: 'manual' },
    perDay: { limit: 50000, source: 'manual' },
    sentLast24h: 1200,
    warnings: [],
  },
}

const saveCredentials = (bodies: unknown[]) =>
  handleSiteIntegrationsSaveCredentials(recording(bodies, limited))

const amazonConfig = {
  kind: 'ses',
  region: 'ru-central1',
  accessKeyId: '',
  secretAccessKey: '',
  accessKeyIdLast4: 'WXYZ',
  from: 'hi@acme.com',
  fromName: '',
  configurationSet: '',
} as const

// An SMTP provider that reads its callbacks with Postmark, its secret rotating.
const withPostmark: SiteIntegrationResource = {
  ...smtp,
  inbound: {
    adapter: 'postmark',
    user: 'hook',
    secret: '',
    secretsSet: ['secret'],
    secretsRetiring: ['secret'],
  },
}

test('moves an existing SMTP sender to a Connection and preserves its From settings', async () => {
  const bodies: unknown[] = []
  const sender: SiteIntegrationResource = {
    ...smtp,
    attachmentSettings: { kind: 'connectedSmtp', from: 'a@acme.com', fromName: 'Acme' },
    config: {
      kind: 'smtp',
      host: 'smtp.example.com',
      port: 587,
      username: 'mailer',
      password: '',
      from: 'a@acme.com',
      fromName: 'Acme',
    },
  }
  worker.use(...list([sender]), saveCredentials(bodies))
  const screen = await render(manager, 'edit')
  const dialog = screen

  await expect.element(dialog.getByLabelText(/^From address/)).toHaveValue('a@acme.com')
  await expect.element(dialog.getByLabelText(/^SMTP host/)).not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Save sender' }).click()
  await expect.element(dialog.getByRole('combobox', { name: 'Connection' })).toBeInvalid()
  expect(bodies).toEqual([])

  await chooseConnection(screen, dialog, relayConnection.name)
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        config: {
          kind: 'connectedSmtp',
          connectionId: relayConnection.id,
          from: 'a@acme.com',
          fromName: 'Acme',
        },
      },
    ])
})

test('moves an existing SES sender to an SES Connection', async () => {
  const bodies: unknown[] = []
  worker.use(
    ...list([
      {
        ...smtp,
        provider: 'ses',
        config: { ...amazonConfig, configurationSet: 'news' },
        attachmentSettings: {
          kind: 'connectedSes',
          from: 'hi@acme.com',
          fromName: '',
          configurationSet: 'news',
        },
      },
    ]),
    saveCredentials(bodies),
  )
  const screen = await render(manager, 'edit')
  const dialog = screen

  await chooseConnection(screen, dialog, sesConnection.name)
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        config: {
          kind: 'connectedSes',
          connectionId: sesConnection.id,
          from: 'hi@acme.com',
          fromName: '',
          configurationSet: 'news',
        },
      },
    ])
})

test.each([
  { receivedAt: null, text: 'No delivery notice has arrived yet' },
  { receivedAt: '2026-01-03T12:34:00Z', text: /Last delivery notice received.*2026/ },
])(
  'shows the delivery notice receipt in Inbound settings when $receivedAt',
  async ({ receivedAt, text }) => {
    worker.use(...list([{ ...withPostmark, lastDeliveryNoticeAt: receivedAt }]))
    const screen = await render()

    await expect.element(screen.getByText(text)).toBeInTheDocument()
    await expectAccessible()
  },
)

// The inbound settings of the only provider listed, opened on a server that refuses every save with
// the problem given.
async function openInboundRefusing(refusal: Record<string, unknown>) {
  worker.use(
    ...list([smtp]),
    handleSiteIntegrationsUpdate(() => problem(400, refusal)),
  )
  const screen = await render()
  return screen
}

const updates = (bodies: unknown[], answer = withPostmark) =>
  handleSiteIntegrationsUpdate(recording(bodies, answer))

async function chooseAdapter(screen: Screen, name: string) {
  await screen.getByRole('combobox', { name: 'Inbound adapter' }).click()
  await screen.getByRole('option', { name }).click()
}

const TOPIC = 'arn:aws:sns:eu-west-1:123456789012:ses-events'

async function chooseSesForm(screen: Screen, name: string) {
  await screen.getByRole('combobox', { name: 'How SES delivers its events' }).click()
  await screen.getByRole('option', { name }).click()
}

test('chooses the SES inbound adapter and sends it with its topic', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), updates(bodies))
  const screen = await render()

  await chooseAdapter(screen, 'Amazon SES')
  await screen.getByLabelText(/^SNS topic ARN/).fill(TOPIC)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...smtp, inbound: { adapter: 'ses', form: { form: 'sns', topic: TOPIC } } }])
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('chooses the SES event-publishing form and sends its user name and password', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), updates(bodies))
  const screen = await render()

  await chooseAdapter(screen, 'Amazon SES')
  await chooseSesForm(screen, 'Event publishing, basic auth')
  await expect.element(screen.getByLabelText(/^SNS topic ARN/)).not.toBeInTheDocument()
  await screen.getByLabelText(/^Basic auth user name/).fill('hook')
  await screen.getByLabelText(/^Basic auth password/).fill('pw')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...smtp,
        inbound: {
          adapter: 'ses',
          form: { form: 'eventPublishing', user: 'hook', secret: 'pw' },
        },
      },
    ])
})

const savedEventPublishing: SiteIntegrationResource = {
  ...smtp,
  inbound: {
    adapter: 'ses',
    form: {
      form: 'eventPublishing',
      user: 'hook',
      secret: '',
      secretsSet: ['secret'],
      secretsRetiring: [],
    },
  },
}

test('a saved event-publishing form shows its user name and keeps the password on a blank', async () => {
  worker.use(...list([savedEventPublishing]))
  const screen = await render()

  await expect.element(screen.getByLabelText(/^Basic auth user name/)).toHaveValue('hook')
  await expect
    .element(screen.getByLabelText(/^Basic auth password/))
    .toHaveAttribute('placeholder', 'Stored. Leave blank to keep it.')
})

test('switching the SES form starts the other form blank and sends it in full', async () => {
  const bodies: unknown[] = []
  worker.use(...list([savedEventPublishing]), updates(bodies))
  const screen = await render()

  await chooseSesForm(screen, 'SNS notifications')
  await expect.element(screen.getByLabelText(/^SNS topic ARN/)).toHaveValue('')
  await screen.getByLabelText(/^SNS topic ARN/).fill(TOPIC)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...savedEventPublishing,
        inbound: { adapter: 'ses', form: { form: 'sns', topic: TOPIC } },
      },
    ])
})

test("the server's refusal of the topic lands on its field", async () => {
  const screen = await openInboundRefusing({
    errors: { 'inbound.form.topic': ['is not an SNS topic ARN'] },
  })

  await chooseAdapter(screen, 'Amazon SES')
  await screen.getByLabelText(/^SNS topic ARN/).fill(TOPIC)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByLabelText(/^SNS topic ARN/))
    .toHaveAccessibleDescription(/is not an SNS topic ARN/)
})

// A refusal of the form as a whole has no field of its own below it: it shows on the field that
// holds it, the SES form's choice, or the adapter's choice for the adapter as a whole.
test('a refusal of the whole SES form shows in the form', async () => {
  const screen = await openInboundRefusing({
    errors: { 'inbound.form': ['needs the settings of its form in full'] },
  })

  await chooseAdapter(screen, 'Amazon SES')
  await screen.getByLabelText(/^SNS topic ARN/).fill(TOPIC)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'How SES delivers its events' }))
    .toHaveAccessibleDescription(/needs the settings of its form in full/)
})

test('a refusal of the adapter as a whole shows on the adapter choice', async () => {
  const screen = await openInboundRefusing({
    errors: { 'inbound.adapter': ['this provider does not take that adapter'] },
  })

  await chooseAdapter(screen, 'Amazon SES')
  await screen.getByLabelText(/^SNS topic ARN/).fill(TOPIC)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Inbound adapter' }))
    .toHaveAccessibleDescription(/this provider does not take that adapter/)
})

test('a saved SES adapter shows its topic', async () => {
  const saved: SiteIntegrationResource = {
    ...smtp,
    inbound: { adapter: 'ses', form: { form: 'sns', topic: TOPIC } },
  }
  worker.use(...list([saved]))
  const screen = await render()

  await expect.element(screen.getByLabelText(/^SNS topic ARN/)).toHaveValue(TOPIC)
  await expect
    .element(screen.getByRole('combobox', { name: 'Inbound adapter' }))
    .toHaveValue('Amazon SES')
})

test('changing the adapter starts the new one blank, with nothing carried over', async () => {
  const bodies: unknown[] = []
  const saved: SiteIntegrationResource = {
    ...smtp,
    inbound: {
      adapter: 'postmark',
      user: 'pm-user',
      secret: '',
      secretsSet: ['secret'],
      secretsRetiring: [],
    },
  }
  worker.use(...list([saved]), updates(bodies))
  const screen = await render()

  await chooseAdapter(screen, 'Amazon SES')
  await chooseSesForm(screen, 'Event publishing, basic auth')
  await expect.element(screen.getByLabelText(/^Basic auth user name/)).toHaveValue('')
  await expect
    .element(screen.getByLabelText(/^Basic auth password/))
    .not.toHaveAttribute('placeholder', 'Stored. Leave blank to keep it.')
  await screen.getByLabelText(/^Basic auth user name/).fill('hook')
  await screen.getByLabelText(/^Basic auth password/).fill('pw')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...saved,
        inbound: { adapter: 'ses', form: { form: 'eventPublishing', user: 'hook', secret: 'pw' } },
      },
    ])
})

test('the server refuses a secret on its field', async () => {
  const screen = await openInboundRefusing({
    errors: { 'inbound.secret': ['is required'] },
  })

  await chooseAdapter(screen, 'Postmark')
  await screen.getByLabelText(/^Basic auth user name/).fill('hook')
  await screen.getByLabelText(/^Basic auth password/).fill('nope')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByLabelText(/^Basic auth password/))
    .toHaveAccessibleDescription(/is required/)
})

test('chooses the Postmark inbound adapter and sends it with its basic auth', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), updates(bodies))
  const screen = await render()

  await chooseAdapter(screen, 'Postmark')
  await screen.getByLabelText(/^Basic auth user name/).fill('pm-user')
  await screen.getByLabelText(/^Basic auth password/).fill('pm-password')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...smtp,
        inbound: { adapter: 'postmark', user: 'pm-user', secret: 'pm-password' },
      },
    ])
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('chooses the Mailgun inbound adapter and sends it with its signing key', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), updates(bodies))
  const screen = await render()

  await chooseAdapter(screen, 'Mailgun')
  await screen.getByLabelText(/^HTTP webhook signing key/).fill('signing-value')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...smtp,
        inbound: { adapter: 'mailgun', signingKey: 'signing-value' },
      },
    ])
})

test('a saved Postmark adapter shows its user and keeps its stored password when left blank', async () => {
  const bodies: unknown[] = []
  const saved: SiteIntegrationResource = {
    ...smtp,
    inbound: {
      adapter: 'postmark',
      user: 'pm-user',
      secret: '',
      secretsSet: ['secret'],
      secretsRetiring: [],
    },
  }
  worker.use(...list([saved]), updates(bodies))
  const screen = await render()

  await expect.element(screen.getByLabelText(/^Basic auth user name/)).toHaveValue('pm-user')
  await expect.element(screen.getByLabelText(/^Basic auth password/)).toHaveValue('')
  await screen.getByLabelText(/^Basic auth user name/).fill('pm-user-2')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    // The saved adapter is sent as it was read, its secret blank: the server keeps the stored one.
    .toEqual([{ ...saved, inbound: { ...saved.inbound, user: 'pm-user-2' } }])
})

test('a saved secret shows blank, a blank keeps it and a new value starts a rotation', async () => {
  const stored: SiteIntegrationResource = {
    ...smtp,
    inbound: {
      adapter: 'postmark',
      user: 'hook',
      secret: '',
      secretsSet: ['secret'],
      secretsRetiring: [],
    },
  }
  const bodies: unknown[] = []
  worker.use(...list([stored]), updates(bodies))
  const screen = await render()

  const secret = screen.getByLabelText(/^Basic auth password/)
  await expect.element(secret).toHaveValue('')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toEqual([stored])
  // A save closes the page, back to the list; the page is opened again from its address.
  await expect
    .poll(() => lastRouter?.state.location.pathname)
    .toBe(`/workspaces/${manager.id}/settings/sending-providers`)
  await lastRouter?.navigate({
    to: noticesRoute.to,
    params: { workspaceId: manager.id, senderId: stored.id },
  })

  await screen.getByLabelText(/^Basic auth password/).fill('new-password')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([stored, { ...stored, inbound: { ...stored.inbound, secret: 'new-password' } }])
})

test('retires the old secrets of a rotating adapter', async () => {
  const bodies: unknown[] = []
  worker.use(
    ...list([withPostmark]),
    handleSiteIntegrationsUpdate(
      recording(bodies, {
        ...withPostmark,
        inbound: {
          adapter: 'postmark',
          user: 'hook',
          secret: '',
          secretsSet: ['secret'],
          secretsRetiring: [],
        },
      }),
    ),
  )
  const screen = await render()

  await screen.getByRole('button', { name: 'Retire old secrets' }).click()

  await expect.poll(() => bodies).toEqual([{ retireSecrets: true }])
  await expect.element(screen.getByRole('heading', { name: /^Inbound/ })).toBeInTheDocument()
})

test('regenerates the hook URL after a confirmation', async () => {
  const calls: string[] = []
  worker.use(
    ...list([smtp]),
    handleSiteIntegrationsRegenerateKey(({ params }) => {
      calls.push(params.id)
      return HttpResponse.json({ ...smtp, hookUrl: 'https://app.test/hooks/omik_two' })
    }),
  )
  const screen = await render()

  await screen.getByRole('button', { name: 'Regenerate URL' }).click()
  await expect
    .element(screen.getByRole('dialog', { name: 'Regenerate the hook URL?' }))
    .toBeVisible()
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Regenerate the hook URL?' })
    .getByRole('button', { name: 'Regenerate URL' })
    .click()

  await expect.poll(() => calls).toEqual([testId(1)])
})

// Retiring a rotation's old secrets and a new hook key act on the stored provider: they wait while
// the form holds a change, which a Save sends first.
test('the operations on the hook wait while the form holds a change', async () => {
  worker.use(...list([withPostmark]))
  const screen = await render()
  const dialog = screen

  await expectAccessible()
  await expect.element(dialog.getByRole('button', { name: 'Retire old secrets' })).toBeEnabled()
  await dialog.getByLabelText(/^Basic auth password/).fill('new-password')

  await expect.element(dialog.getByRole('button', { name: 'Retire old secrets' })).toBeDisabled()
  await expect.element(dialog.getByRole('button', { name: 'Regenerate URL' })).toBeDisabled()
})

const telegramConfig: SiteTelegramConfig = {
  kind: 'telegram',
  token: '',
  botId: 7000000001,
  username: 'acme_news_bot',
}

const telegramBot: SiteIntegrationResource = {
  ...smtp,
  id: testId(7),
  name: 'Telegram bot',
  channel: 'telegram',
  provider: 'telegram',
  isDefault: true,
  providerLimit: {
    perSecond: { limit: 30, source: 'provider' },
    perDay: { limit: null, source: null },
    sentLast24h: 0,
    warnings: [],
  },
  attachmentSettings: { kind: 'connectedTelegram' },
  config: telegramConfig,
  inbound: { adapter: 'telegram' },
  lastDeliveryNoticeAt: null,
  warnings: [],
  inboundAdapters: [],
}

test("a Telegram bot's inbound settings offer no adapter to choose", async () => {
  worker.use(...list([telegramBot]))
  const screen = await render()

  await expect.element(screen.getByText('https://app.test/hooks/omik_one')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('combobox', { name: 'Inbound adapter' }))
    .not.toBeInTheDocument()
})

test('moves a Telegram sender to its bot Connection', async () => {
  const bodies: unknown[] = []
  worker.use(...list([telegramBot]), saveCredentials(bodies))
  const screen = await render(manager, 'edit')
  const dialog = screen

  await expect.element(dialog.getByLabelText(/^Bot token/)).not.toBeInTheDocument()
  await chooseConnection(screen, dialog, botConnection.name)
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ config: { kind: 'connectedTelegram', connectionId: botConnection.id } }])
})

const twilioAccount: SiteIntegrationResource = {
  ...smtp,
  id: testId(8),
  name: 'Twilio (+15017250604)',
  channel: 'sms',
  provider: 'twilio',
  isDefault: true,
  config: {
    kind: 'connectedSms',
    connectionId: twilioConnection.id,
    settings: { from: '+15017250604' },
    callbackSetup: 'registered' as const,
  },
  inbound: null,
  lastDeliveryNoticeAt: null,
  warnings: [],
  inboundAdapters: [],
  hookUrl: 'https://app.test/hooks/omik_sms',
}

// A Provider whose senders depend on the region chosen first.
function regionCatalog() {
  const smsSendSchema = JSON.stringify({
    type: 'object',
    properties: {
      region: {
        type: 'string',
        title: 'Region',
        oneOf: [
          { const: 'East', title: 'East' },
          { const: 'West', title: 'West' },
        ],
      },
      from: {
        type: 'string',
        title: 'Approved sender',
        'x-options': { source: 'senders', dependsOn: ['region'] },
      },
    },
    required: ['region', 'from'],
  })
  return handleSiteConnectionsCatalog({
    body: [
      siteProvider({
        providerId: 'vonage',
        displayName: 'VONAGE',
        description: '',
        documentationUrl: '',
        maturity: 'stable',
        categories: ['sms'],
        capabilities: ['smsSend'],
        setup: 'sms',
        logoHash: '',
        accountSchema: '',
        smsSendSchema,
      }),
    ],
  })
}

test('moving an SMS sender to another Connection clears its sender and region', async () => {
  const account = senderConnection(testId(31), 'vonage', 'Example account')
  const spare = senderConnection(testId(48), 'vonage', 'Spare account')
  worker.use(
    ...list([
      {
        ...twilioAccount,
        provider: 'sms',
        editableSettings: {
          config: {
            kind: 'connectedSms',
            connectionId: account.id,
            settings: { from: 'EastShop', region: 'East' },
          },
        },
        config: {
          kind: 'connectedSms',
          connectionId: account.id,
          settings: { from: 'EastShop', region: 'East' },
          callbackSetup: 'registered' as const,
        },
      },
    ]),
    regionCatalog(),
    handleSiteConnectionsList({ body: [relayConnection, account, spare] }),
    handleSiteConnectionsSenderOptions({
      body: { options: [{ value: 'EastShop', label: 'EastShop' }], nextPageToken: '' },
    }),
  )
  const screen = await render(manager, 'edit')
  const dialog = screen
  const region = dialog.getByRole('combobox', { name: /^Region/ })
  const sender = dialog.getByRole('combobox', { name: /^Approved sender/ })
  await expect.element(region).toHaveValue('East')
  await expect.element(sender).toHaveValue('EastShop')

  await dialog.getByRole('combobox', { name: /^Connection/ }).click()
  await expect.element(screen.getByRole('option', { name: spare.name })).toBeVisible()
  await expect
    .element(screen.getByRole('option', { name: relayConnection.name }))
    .not.toBeInTheDocument()
  await screen.getByRole('option', { name: spare.name }).click()
  await expect.element(sender).toHaveValue('')
  await expect.element(region).toHaveValue('')
  // The senders wait for a region to be chosen again.
  await expect.element(sender).toBeDisabled()
})
