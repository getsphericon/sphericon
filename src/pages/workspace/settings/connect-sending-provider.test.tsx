import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsGet,
  handleSiteConnectionsList,
  handleSiteConnectionsSenderOptions,
  handleSiteIntegrationsList,
  handleSiteSendingSetupCreateAccount,
  handleSiteSendingSetupCreateKnownSender,
  handleSiteSendingSetupCreateSender,
  handleSiteIntegrationsGet,
  handleSiteSendingSetupOutcome,
  handleSiteSendingSetupRepair,
  handleSiteSendingSetupRepairStatus,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  ConnectionResource,
  Permission,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId_/senders/new.tsx'
import { Route as repairRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId_/senders/repair.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/connect/$providerId.tsx'
import { answerOf } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailIntegration,
  testId,
  workspace as workspacePayload,
  siteProvider,
} from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { ConnectSendingProviderPage } from './connect-sending-provider.tsx'
import {
  NewSendingAccountSenderPage,
  RepairSendingAccountSenderPage,
} from './new-sending-account-sender.tsx'

const smtp: SiteProviderCatalogEntry = siteProvider({
  providerId: 'smtp',
  displayName: 'SMTP',
  description: 'Send through any SMTP server.',
  documentationUrl: '',
  maturity: 'beta',
  categories: ['email'],
  capabilities: ['emailSend'],
  setup: 'accountSchema',
  senderSetupMode: 'known',
  accountSchema: JSON.stringify({
    type: 'object',
    required: ['host', 'port'],
    properties: {
      host: { type: 'string', title: 'Server host' },
      port: { type: 'string', title: 'Port', default: '587' },
      username: { type: 'string', title: 'Username' },
      password: { type: 'string', title: 'Password', writeOnly: true },
    },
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
})

const relay: ConnectionResource = {
  id: testId(10),
  name: 'SMTP',
  providerId: 'smtp',
  settingsVersion: 1,
  paused: false,
  managed: false,
  canChangeAuthorization: true,
  canSetPause: true,
  canDelete: true,
  orderSubscriptionState: 'inactive',
}

const sender = emailIntegration(testId(1), 'news@example.com', {
  isDefault: true,
  config: {
    kind: 'connectedSmtp',
    connectionId: relay.id,
    from: 'news@example.com',
    fromName: '',
  },
})

const workspaceId = '101'

function accountPath(account: ConnectionResource) {
  return `/workspaces/${workspaceId}/settings/sending-providers/accounts/${account.id}`
}

function newSenderPath(account: ConnectionResource) {
  return `${accountPath(account)}/senders/new`
}

async function mount(
  permissions: Permission[],
  extra: Parameters<typeof worker.use> = [],
  { providerId = 'smtp', connectionId }: { providerId?: string; connectionId?: string } = {},
) {
  // The test's own answers come first: the first handler that matches answers.
  worker.use(
    ...extra,
    handleSiteWorkspacesList({ body: [workspacePayload({ permissions })] }),
    handleSiteConnectionsCatalog({ body: [smtp] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteAuditList(() => problem(402)),
  )
  if (connectionId) {
    return renderWithRouter(
      <NewSendingAccountSenderPage />,
      routeMount(newSenderRoute, { workspaceId, connectionId }),
    )
  }
  return renderWithRouter(<ConnectSendingProviderPage />, {
    ...routeMount(Route, { workspaceId, providerId }),
    destinations: [{ route: newSenderRoute, ui: <NewSendingAccountSenderPage /> }],
  })
}

test('connects the account and its first sender from one short form and opens the account', async () => {
  const submissions: unknown[] = []
  const { screen, router } = await mount(
    ['integrations:manage'],
    [
      handleSiteSendingSetupCreateKnownSender(async ({ request }) => {
        submissions.push(await request.json())
        return HttpResponse.json({
          state: 'connected',
          connectionId: relay.id,
          senderId: sender.id,
        })
      }),
    ],
  )
  await expect.element(screen.getByRole('heading', { level: 1, name: 'SMTP' })).toBeVisible()
  await expect.element(screen.getByText('Send through any SMTP server.')).toBeVisible()
  await expect.element(screen.getByText('Beta')).toBeVisible()
  // Required with no default: shown. Everything else waits under Advanced settings.
  await expect.element(screen.getByRole('textbox', { name: 'Server host' })).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'From address' })).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'Port' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('textbox', { name: 'Username' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('textbox', { name: 'From name' })).not.toBeInTheDocument()
  await expectAccessible()

  await screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
  await screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await screen.getByRole('button', { name: 'Connect' }).click()

  await expect
    .poll(() => submissions)
    .toEqual([
      {
        submissionId: expect.any(String),
        name: 'SMTP',
        providerId: 'smtp',
        authorization: { host: 'relay.example.com', port: '587' },
        sender: {
          name: '',
          isDefault: false,
          maxPerSecond: null,
          maxPerDay: null,
          config: { kind: 'connectedSmtp', from: 'news@example.com', fromName: '' },
        },
      },
    ])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/${workspaceId}/settings/sending-providers/accounts/${relay.id}`)
})

const accountPage = `/workspaces/${workspaceId}/settings/sending-providers/accounts/${relay.id}`

test('shows a refused credential under Advanced settings, opened, and keeps what was typed', async () => {
  const answers = new Map([
    [
      'wrong.example.com',
      () =>
        problem(400, {
          detail: 'The provider refused these credentials.',
          errors: { authorization: 'The provider refused these credentials.' },
        }),
    ],
    [
      'closed.example.com',
      () =>
        problem(400, {
          detail: 'Check the port.',
          errors: { 'authorization.port': 'This port is not open.' },
        }),
    ],
  ])
  const { screen } = await mount(
    ['integrations:manage'],
    [
      handleSiteSendingSetupCreateKnownSender(async ({ request }) => {
        const body = await request.json()
        return answerOf(answers, body.authorization.host ?? '')()
      }),
    ],
  )
  await screen.getByRole('textbox', { name: 'Server host' }).fill('wrong.example.com')
  await screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await screen.getByRole('button', { name: 'Connect' }).click()
  // No field is named: the toast says it, and the form is kept.
  await expect.element(screen.getByText('The provider refused these credentials.')).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: 'Server host' }))
    .toHaveValue('wrong.example.com')
  await expect.element(screen.getByRole('textbox', { name: 'Port' })).not.toBeInTheDocument()

  await screen.getByRole('textbox', { name: 'Server host' }).fill('closed.example.com')
  await screen.getByRole('button', { name: 'Connect' }).click()
  // The field refused is under Advanced settings, which opens by itself.
  await expect.element(screen.getByText('This port is not open.')).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'Port' })).toHaveValue('587')
  // Correcting the field clears its error and leaves the section open.
  await screen.getByRole('textbox', { name: 'Port' }).fill('2525')
  await expect.element(screen.getByText('This port is not open.')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('textbox', { name: 'Port' })).toHaveValue('2525')
})

test('keeps a required field that has a default, even an empty one, under Advanced settings', async () => {
  const withEmptyDefault: SiteProviderCatalogEntry = {
    ...smtp,
    accountSchema: JSON.stringify({
      type: 'object',
      required: ['host', 'realm'],
      properties: {
        host: { type: 'string', title: 'Server host' },
        realm: { type: 'string', title: 'Realm', default: '' },
      },
    }),
  }
  const { screen } = await mount(
    ['integrations:manage'],
    [handleSiteConnectionsCatalog({ body: [withEmptyDefault] })],
  )
  await expect.element(screen.getByRole('textbox', { name: 'Server host' })).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'Realm' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Advanced settings' }).click()
  await expect.element(screen.getByRole('textbox', { name: 'Realm' })).toBeVisible()
})

const described: SiteProviderCatalogEntry = {
  ...smtp,
  accountSchema: JSON.stringify({
    $schema: 'https://json-schema.org/draft/2020-12/schema',
    type: 'object',
    required: ['host', 'region', 'token'],
    properties: {
      host: { type: 'string', title: 'Server host', description: 'The name of your relay.' },
      region: {
        type: 'string',
        title: 'Region',
        description: 'Where the account lives.',
        oneOf: [
          { const: 'eu-central-1', title: 'Frankfurt' },
          { const: 'us-east-1', title: 'N. Virginia' },
        ],
      },
      token: {
        type: 'string',
        title: 'Access token',
        description: 'Found under Security.',
        writeOnly: true,
      },
    },
  }),
}

test('shows a description on a text field, a closed list and a secret, and sends the value chosen from the list', async () => {
  const accounts: unknown[] = []
  const { screen } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCatalog({ body: [described] }),
      handleSiteSendingSetupCreateKnownSender(async ({ request }) => {
        accounts.push(await request.json())
        return HttpResponse.json({
          state: 'connected',
          connectionId: relay.id,
          senderId: sender.id,
        })
      }),
    ],
  )
  await expect.element(screen.getByText('The name of your relay.')).toBeVisible()
  await expect.element(screen.getByText('Where the account lives.')).toBeVisible()
  await expect.element(screen.getByText('Found under Security.')).toBeVisible()
  await expect.element(screen.getByLabelText(/^Access token/)).toHaveAttribute('type', 'password')
  await screen.getByRole('combobox', { name: 'Region' }).click()
  await expect.element(screen.getByRole('option', { name: 'Frankfurt' })).toBeVisible()
  await screen.getByRole('option', { name: 'N. Virginia' }).click()
  await screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
  await screen.getByLabelText(/^Access token/).fill('secret')
  await screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect
    .poll(() => accounts)
    .toMatchObject([
      { authorization: { host: 'relay.example.com', region: 'us-east-1', token: 'secret' } },
    ])
})

// Known values offered by name, and any other value taken (ADR 0307).
const known: SiteProviderCatalogEntry = {
  ...smtp,
  accountSchema: JSON.stringify({
    $schema: 'https://json-schema.org/draft/2020-12/schema',
    type: 'object',
    required: ['host', 'region'],
    properties: {
      host: { type: 'string', title: 'Server host' },
      region: {
        type: 'string',
        title: 'Region',
        examples: ['eu-central-1', 'us-east-1'],
        'x-labels': { 'eu-central-1': 'Frankfurt', 'us-east-1': 'N. Virginia' },
      },
    },
  }),
}

async function connectKnown(accounts: unknown[]) {
  const mounted = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCatalog({ body: [known] }),
      handleSiteSendingSetupCreateKnownSender(async ({ request }) => {
        accounts.push(await request.json())
        return HttpResponse.json({
          state: 'connected',
          connectionId: relay.id,
          senderId: sender.id,
        })
      }),
    ],
  )
  await mounted.screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
  await mounted.screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  return mounted.screen
}

test('offers a known value by its name and sends its code', async () => {
  const accounts: unknown[] = []
  const screen = await connectKnown(accounts)
  await screen.getByRole('combobox', { name: 'Region' }).fill('frank')
  await expect.element(screen.getByRole('option', { name: /Frankfurt/ })).toBeVisible()
  await expect.element(screen.getByRole('option', { name: /N\. Virginia/ })).not.toBeInTheDocument()
  await screen.getByRole('option', { name: /Frankfurt/ }).click()
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect.poll(() => accounts).toMatchObject([{ authorization: { region: 'eu-central-1' } }])
})

test('takes a value that is not among the known ones as typed', async () => {
  const accounts: unknown[] = []
  const screen = await connectKnown(accounts)
  await screen.getByRole('combobox', { name: 'Region' }).fill('eu-compatible-1')
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect
    .poll(() => accounts)
    .toMatchObject([{ authorization: { region: 'eu-compatible-1' } }])
})

test('offers no named suggestions for a field without known values', async () => {
  const screen = await connectKnown([])
  await screen.getByRole('textbox', { name: 'Server host' }).fill('frank')
  await expect.element(screen.getByRole('option')).not.toBeInTheDocument()
  await expect.element(screen.getByText(/Frankfurt/)).not.toBeVisible()
})

test('shows no error before the first submit, then one that clears as the value is fixed', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [handleSiteConnectionsCatalog({ body: [described] })],
  )
  const host = screen.getByRole('textbox', { name: 'Server host' })
  await expect.element(host).not.toHaveAttribute('aria-invalid', 'true')
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect.element(host).toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByText('Server host is required. Fill it in.')).toBeVisible()
  await host.fill('relay.example.com')
  await expect.element(host).not.toHaveAttribute('aria-invalid', 'true')
  await expect
    .element(screen.getByText('Server host is required. Fill it in.'))
    .not.toBeInTheDocument()
})

test('shows a refusal of the whole account on the form, and one of a field under it', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCatalog({ body: [described] }),
      handleSiteSendingSetupCreateKnownSender(() => {
        return problem(400, {
          detail: 'Refused.',
          errors: {
            'authorization.host': 'No such host.',
            authorization: 'The account is not usable.',
          },
        })
      }),
    ],
  )
  await screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
  await screen.getByRole('combobox', { name: 'Region' }).click()
  await screen.getByRole('option', { name: 'Frankfurt' }).click()
  await screen.getByLabelText(/^Access token/).fill('secret')
  await screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect.element(screen.getByText('No such host.')).toBeVisible()
  await expect.element(screen.getByText('The account is not usable.')).toBeVisible()
  // A second try, with nothing changed, still reaches the server.
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect.element(screen.getByText('No such host.')).toBeVisible()
  await screen.getByRole('textbox', { name: 'Server host' }).fill('other.example.com')
  await expect.element(screen.getByText('No such host.')).not.toBeInTheDocument()
})

test('shows a Provider whose setup the app cannot take as one that cannot be set up, with no form', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [handleSiteConnectionsCatalog({ body: [{ ...smtp, setup: 'unsupportedProvider' }] })],
  )
  await expect.element(screen.getByRole('heading', { level: 1, name: 'SMTP' })).toBeVisible()
  await expect.element(screen.getByText(/cannot be set up from the console/)).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'Server host' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Connect' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('says why a Provider cannot be set up, with the setting it concerns and no form', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCatalog({
        body: [
          {
            ...smtp,
            setup: 'unsupportedProvider',
            unsupported: { problem: 'propertyNotString', property: 'port' },
          },
        ],
      }),
    ],
  )
  await expect
    .element(screen.getByText(/its setting "port" is not text, and Sphericon stores every/))
    .toBeVisible()
  await expect.element(screen.getByText(/ask your administrator/)).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'Server host' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Connect' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('names the account after the Provider unless the Workspace has one of that name', async () => {
  const bodies: unknown[] = []
  const { screen } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsList({ body: [relay, { ...relay, id: testId(11), name: 'SMTP 2' }] }),
      handleSiteSendingSetupCreateKnownSender(async ({ request }) => {
        bodies.push(await request.json())
        return HttpResponse.json({
          state: 'connected',
          connectionId: testId(12),
          senderId: sender.id,
        })
      }),
    ],
  )
  await screen.getByRole('button', { name: 'Connect a new account' }).click()
  await screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
  await screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await screen.getByRole('button', { name: 'Advanced settings' }).click()
  await expect.element(screen.getByRole('textbox', { name: 'Account name' })).toHaveValue('SMTP 3')
  await screen.getByRole('textbox', { name: 'Account name' }).fill('Backup relay')
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect.poll(() => bodies).toMatchObject([{ name: 'Backup relay' }])
})

test('offers the accounts first and adds a sender to the one chosen', async () => {
  const senders: unknown[] = []
  const { screen, router } = await mount(
    ['integrations:manage'],
    [handleSiteConnectionsList({ body: [relay] }), handleSiteConnectionsGet({ body: relay })],
  )
  const choice = screen.getByRole('link', { name: relay.name })
  await expect.element(choice).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'Server host' })).not.toBeInTheDocument()
  expect(linkTarget(choice.element()).path).toBe(newSenderPath(relay))
  await expect.element(screen.getByRole('button', { name: 'Connect a new account' })).toBeVisible()
  await expectAccessible()

  worker.use(
    handleSiteSendingSetupCreateSender(async ({ request }) => {
      const { sender: input } = await request.json()
      senders.push(input)
      return HttpResponse.json({ state: 'connected', connectionId: relay.id, senderId: sender.id })
    }),
  )
  await choice.click()
  // The account is in the address: a reload keeps the step.
  await expect.poll(() => router.state.location.pathname).toBe(newSenderPath(relay))
  await screen.getByRole('textbox', { name: 'From address' }).fill('sales@example.com')
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect.poll(() => senders).toMatchObject([{ config: { connectionId: relay.id } }])
  expect(senders).toMatchObject([
    { config: { kind: 'connectedSmtp', connectionId: relay.id, from: 'sales@example.com' } },
  ])
  await expect.poll(() => router.state.location.pathname).toBe(accountPage)
})

test('corrects a refused sender on the exact saved account', async () => {
  const corrected: unknown[] = []
  const reason = 'The address is not allowed.'
  const { screen, router } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsGet({ body: relay }),
      handleSiteSendingSetupCreateKnownSender({
        body: {
          state: 'senderRequired',
          connectionId: relay.id,
          errors: { 'config.from': [reason] },
        },
      }),
      recordSenders(corrected),
    ],
  )
  await screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
  await screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect.element(screen.getByText(reason)).toBeVisible()
  await screen.getByRole('link', { name: 'Correct sender settings' }).click()
  await expect.poll(() => router.state.location.pathname).toBe(newSenderPath(relay))
  await screen.getByRole('textbox', { name: 'From address' }).fill('sales@example.com')
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect
    .poll(() => corrected)
    .toMatchObject([{ config: { connectionId: relay.id, from: 'sales@example.com' } }])
})

test('shows the account for an uncertain Provider change', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [
      handleSiteSendingSetupCreateKnownSender({
        body: { state: 'unconfirmed', connectionId: relay.id },
      }),
    ],
  )
  const storageKey = `sending-knownSender-setup:${workspaceId}:smtp`
  try {
    await screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
    await screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
    await screen.getByRole('button', { name: 'Connect' }).click()
    const link = screen.getByRole('link', { name: 'Inspect the account and its senders' })
    await expect.element(link).toBeVisible()
    expect(linkTarget(link.element()).path).toBe(accountPage)
  } finally {
    sessionStorage.removeItem(storageKey)
  }
})

test('reload recovers a known sender after a lost reply without another write', async () => {
  const submissions: string[] = []
  const reads: string[] = []
  const handlers = [
    handleSiteSendingSetupCreateKnownSender(async ({ request }) => {
      const body = await request.json()
      submissions.push(body.submissionId)
      return HttpResponse.error()
    }),
    handleSiteSendingSetupOutcome(({ params }) => {
      reads.push(params.submissionId)
      return HttpResponse.json({ state: 'connected', connectionId: relay.id, senderId: sender.id })
    }),
    handleSiteIntegrationsGet({ body: sender }),
  ]
  const storageKey = `sending-knownSender-setup:${workspaceId}:smtp`
  try {
    const first = await mount(['integrations:manage'], handlers)
    await first.screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
    await first.screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
    await first.screen.getByRole('button', { name: 'Advanced settings' }).click()
    await first.screen.getByLabelText('Password').fill('sentinel-password')
    await first.screen.getByRole('button', { name: 'Connect' }).click()
    await expect.element(first.screen.getByRole('link', { name: sender.name })).toBeVisible()
    await expect
      .element(first.screen.getByRole('link', { name: sender.name }))
      .toHaveAttribute(
        'href',
        `/workspaces/${workspaceId}/settings/sending-providers/senders/${sender.id}`,
      )
    await first.screen.unmount()
    expect(sessionStorage.getItem(storageKey)).toBe(JSON.stringify(submissions[0]))
    expect(JSON.stringify(sessionStorage)).not.toContain('sentinel-password')
    reads.length = 0
    const second = await mount(['integrations:manage'], handlers)
    await expect.element(second.screen.getByRole('link', { name: sender.name })).toBeVisible()
    expect(submissions).toEqual([expect.any(String)])
    expect(reads).toEqual(submissions)
  } finally {
    sessionStorage.removeItem(storageKey)
  }
})

test.each([
  ['missing', 'This submission has no saved account yet.', 'Retry this submission'],
  [
    'expired',
    'This submission has expired. Check your saved accounts before starting over.',
    'Start a new attempt',
  ],
] as const)(
  'resolves a %s known-sender submission without posting',
  async (state, message, button) => {
    const storageKey = `sending-knownSender-setup:${workspaceId}:smtp`
    const submissionId = crypto.randomUUID()
    const reads: string[] = []
    const writes: unknown[] = []
    sessionStorage.setItem(storageKey, JSON.stringify(submissionId))
    try {
      const { screen } = await mount(
        ['integrations:manage'],
        [
          handleSiteSendingSetupOutcome(({ params }) => {
            reads.push(params.submissionId)
            return HttpResponse.json({ state })
          }),
          handleSiteSendingSetupCreateKnownSender(async ({ request }) => {
            writes.push(await request.json())
            return HttpResponse.error()
          }),
        ],
      )
      await expect.element(screen.getByText(message)).toBeVisible()
      await screen.getByRole('button', { name: button }).click()
      await expect.element(screen.getByRole('textbox', { name: 'Server host' })).toBeVisible()
      expect(reads).toEqual([submissionId])
      expect(writes).toEqual([])
    } finally {
      sessionStorage.removeItem(storageKey)
    }
  },
)

test('reuses the saved account name when retrying a combined submission', async () => {
  const savedAccount = { ...relay, name: smtp.displayName }
  const storageKey = `sending-knownSender-setup:${workspaceId}:smtp`
  const submissionId = crypto.randomUUID()
  const writes: unknown[] = []
  sessionStorage.setItem(storageKey, JSON.stringify(submissionId))
  try {
    const { screen } = await mount(
      ['integrations:manage'],
      [
        handleSiteConnectionsList({ body: [savedAccount] }),
        handleSiteSendingSetupOutcome({
          body: { state: 'retryable', connectionId: savedAccount.id },
        }),
        handleSiteSendingSetupCreateKnownSender(async ({ request }) => {
          writes.push(await request.json())
          return HttpResponse.json({
            state: 'connected',
            connectionId: savedAccount.id,
            senderId: sender.id,
          })
        }),
      ],
    )
    await screen.getByRole('button', { name: 'Retry this submission' }).click()
    await screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
    await screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
    await screen.getByRole('button', { name: 'Connect' }).click()
    await expect.poll(() => writes).toMatchObject([{ name: smtp.displayName, submissionId }])
  } finally {
    sessionStorage.removeItem(storageKey)
  }
})

test('asks before leaving a form that holds changes', async () => {
  const { screen, router } = await mount(['integrations:manage'])
  await screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
  void router.navigate({ to: '/workspaces/$workspaceId', params: { workspaceId } })
  await expect.element(screen.getByRole('dialog', { name: 'Leave without saving?' })).toBeVisible()
  await screen.getByRole('button', { name: 'Keep editing' }).click()
  expect(router.state.location.pathname).toContain('/connect/smtp')
  void router.navigate({ to: '/workspaces/$workspaceId', params: { workspaceId } })
  await screen.getByRole('button', { name: 'Leave' }).click()
  await expect.poll(() => router.state.location.pathname).toBe(`/workspaces/${workspaceId}`)
})

test('a Member who cannot manage integrations is told whom to ask', async () => {
  const { screen } = await mount([])
  await expect.element(screen.getByText(/Ask someone who can manage integrations/)).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'Server host' })).not.toBeInTheDocument()
})

const vonage: SiteProviderCatalogEntry = {
  ...smtp,
  providerId: 'vonage',
  displayName: 'Vonage',
  description: 'Text through Vonage.',
  categories: ['sms'],
  capabilities: ['smsSend'],
  setup: 'accountSchema',
  senderSetupMode: 'afterAccount',
  accountSchema: JSON.stringify({
    type: 'object',
    required: ['apiKey'],
    properties: { apiKey: { type: 'string', title: 'API key', writeOnly: true } },
  }),
  smsSendSchema: JSON.stringify({
    type: 'object',
    required: ['from'],
    properties: {
      from: { type: 'string', title: 'Number', 'x-options': { source: 'numbers' } },
    },
  }),
}
test("asks for a sender picked from the Provider's own list only once the account is saved", async () => {
  const number = '+15550100'
  const text = { ...relay, providerId: 'vonage', name: 'Vonage' }
  const connections: ConnectionResource[] = []
  const accounts: unknown[] = []
  const senders: unknown[] = []
  const { screen, router } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCatalog({ body: [vonage] }),
      handleSiteConnectionsList(() => HttpResponse.json(connections)),
      handleSiteConnectionsGet({ body: text }),
      handleSiteSendingSetupCreateAccount(async ({ request }) => {
        accounts.push(await request.json())
        connections.push(text)
        return HttpResponse.json({ state: 'saved', connectionId: text.id })
      }),
      handleSiteConnectionsSenderOptions({
        body: { options: [{ value: number, label: number }], nextPageToken: '' },
      }),
      handleSiteSendingSetupCreateSender(async ({ request }) => {
        const { sender: input } = await request.json()
        senders.push(input)
        return HttpResponse.json({ state: 'connected', connectionId: text.id, senderId: sender.id })
      }),
    ],
    { providerId: 'vonage' },
  )
  await screen.getByLabelText(/^API key/).fill('secret')
  await expect.element(screen.getByRole('combobox', { name: 'Number' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Connect' }).click()
  // The step is in the address, so a reload keeps it.
  await expect.poll(() => router.state.location.pathname).toBe(newSenderPath(text))
  expect(accounts).toEqual([
    {
      submissionId: expect.any(String),
      providerId: 'vonage',
      name: 'Vonage',
      authorization: expect.any(Object),
    },
  ])
  expect(senders).toEqual([])
  await screen.getByRole('combobox', { name: 'Number' }).click()
  await screen.getByRole('option', { name: number }).click()
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect.poll(() => senders).toMatchObject([{ config: { connectionId: text.id } }])
  expect(senders).toMatchObject([
    { config: { kind: 'connectedSms', connectionId: text.id, settings: { from: number } } },
  ])
  await expect.poll(() => router.state.location.pathname).toBe(accountPage)
})

test('reload recovers the exact account submission without writing again or storing credentials', async () => {
  const saved = { ...relay, id: testId(19), providerId: 'vonage', name: 'Vonage' }
  const connections: ConnectionResource[] = []
  const reads: string[] = []
  const writes: string[] = []
  const sentinel = 'setup-secret-sentinel'
  const storageKey = `sending-account-setup:${workspaceId}:vonage`
  const handlers = [
    handleSiteConnectionsCatalog({ body: [vonage] }),
    handleSiteConnectionsList(() => HttpResponse.json(connections)),
    handleSiteConnectionsGet({ body: saved }),
    handleSiteSendingSetupCreateAccount(async ({ request }) => {
      const { submissionId } = await request.json()
      writes.push(submissionId)
      connections.push({ ...saved, id: testId(18) }, saved)
      return HttpResponse.error()
    }),
    handleSiteSendingSetupOutcome(({ params }) => {
      reads.push(params.submissionId)
      return HttpResponse.json({ state: 'saved', connectionId: saved.id })
    }),
    handleSiteConnectionsSenderOptions({ body: { options: [], nextPageToken: '' } }),
  ]
  try {
    const first = await mount(['integrations:manage'], handlers, { providerId: 'vonage' })
    await first.screen.getByLabelText(/^API key/).fill(sentinel)
    await first.screen.getByRole('button', { name: 'Connect' }).click()
    await expect.element(first.screen.getByText('This submission saved an account.')).toBeVisible()
    await first.screen.unmount()
    const [submissionId] = writes
    expect(sessionStorage.getItem(storageKey)).toBe(JSON.stringify(submissionId))
    expect(JSON.stringify(sessionStorage)).not.toContain(sentinel)

    reads.length = 0
    const restored = await mount(['integrations:manage'], handlers, { providerId: 'vonage' })
    await expect
      .element(restored.screen.getByText('This submission saved an account.'))
      .toBeVisible()
    expect(reads).toEqual([submissionId])
    expect(writes).toEqual([submissionId])
    await restored.screen.getByRole('button', { name: 'Vonage', exact: true }).click()
    await expect.poll(() => restored.router.state.location.pathname).toBe(newSenderPath(saved))
  } finally {
  }
})

test('shows the upgrade requirement for an installed Provider with unsupported settings', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [handleSiteConnectionsCatalog({ body: [{ ...smtp, setup: 'upgradeRequired' }] })],
  )
  await expect
    .element(screen.getByText('This provider requires a newer version of Sphericon.'))
    .toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'Server host' })).not.toBeInTheDocument()
})

test('shows the catalog failure when installed Providers cannot be read', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [handleSiteConnectionsCatalog(() => problem(503))],
  )
  await expect.element(screen.getByText('Could not load installed providers')).toBeVisible()
})

test('a Provider the Workspace does not offer has no page', async () => {
  const { screen } = await mount(['integrations:manage'], [], { providerId: 'unknown' })
  await expect.element(screen.getByText('404')).toBeVisible()
})

// A sender added to an account already saved: the Provider's page with the account in its address.
const ses: SiteProviderCatalogEntry = {
  ...smtp,
  providerId: 'ses',
  displayName: 'Amazon SES',
  setup: 'accountSchema',
  accountSchema: '',
}
const telegram: SiteProviderCatalogEntry = {
  ...smtp,
  providerId: 'telegram',
  displayName: 'Telegram',
  categories: ['chat'],
  capabilities: ['telegramBot'],
  setup: 'accountSchema',
  accountSchema: JSON.stringify({
    type: 'object',
    required: ['token'],
    properties: { token: { type: 'string', title: 'Bot token', writeOnly: true } },
  }),
}
const twilio: SiteProviderCatalogEntry = {
  ...vonage,
  providerId: 'twilio',
  displayName: 'Twilio',
  setup: 'accountSchema',
  smsSendSchema: JSON.stringify({
    type: 'object',
    required: ['from'],
    properties: { from: { type: 'string', title: 'Send from' } },
  }),
}
const plainSms: SiteProviderCatalogEntry = {
  ...twilio,
  providerId: 'vonage-text',
  displayName: 'Vonage',
}
// A Provider whose senders depend on the region chosen first.
const regional: SiteProviderCatalogEntry = {
  ...vonage,
  smsSendSchema: JSON.stringify({
    type: 'object',
    required: ['region', 'from'],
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
  }),
}

// A Provider whose senders depend on the kind of sender chosen first.
const typed: SiteProviderCatalogEntry = {
  ...vonage,
  smsSendSchema: JSON.stringify({
    type: 'object',
    required: ['senderType', 'from'],
    properties: {
      senderType: {
        type: 'string',
        title: 'Sender type',
        oneOf: [
          { const: 'number', title: 'Phone number' },
          { const: 'service', title: 'Messaging service' },
        ],
      },
      from: {
        type: 'string',
        title: 'Approved sender',
        'x-options': { source: 'senders', dependsOn: ['senderType'] },
      },
    },
  }),
}

function accountOf(provider: SiteProviderCatalogEntry): ConnectionResource {
  return { ...relay, id: testId(50), providerId: provider.providerId, name: 'Example account' }
}

async function addSenderTo(
  provider: SiteProviderCatalogEntry,
  extra: Parameters<typeof worker.use> = [],
) {
  const account = accountOf(provider)
  const mounted = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCatalog({ body: [provider] }),
      handleSiteConnectionsGet({ body: account }),
      ...extra,
    ],
    { connectionId: account.id },
  )
  return { ...mounted, account }
}

function recordSenders(bodies: unknown[]) {
  return handleSiteSendingSetupCreateSender(async ({ request }) => {
    const { sender: input } = await request.json()
    bodies.push(input)
    return HttpResponse.json({ state: 'connected', senderId: sender.id })
  })
}

test('adds an SMTP sender to the account as typed', async () => {
  const bodies: unknown[] = []
  const { screen, account } = await addSenderTo(smtp, [recordSenders(bodies)])

  await screen.getByRole('textbox', { name: 'From address' }).fill('hi@acme.com')
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: '',
        isDefault: false,
        maxPerSecond: null,
        maxPerDay: null,
        config: {
          kind: 'connectedSmtp',
          connectionId: account.id,
          from: 'hi@acme.com',
          fromName: '',
        },
      },
    ])
})

test.each([smtp, ses])(
  'an empty Submit on the $displayName sender marks the From address and sends nothing',
  async (provider) => {
    const bodies: unknown[] = []
    const { screen } = await addSenderTo(provider, [recordSenders(bodies)])

    await screen.getByRole('button', { name: 'Add sender' }).click()
    const address = screen.getByLabelText(/^From address/)
    await expect.element(address).toBeInvalid()
    expect(bodies).toEqual([])

    await address.fill('hi@acme.com')
    await userEvent.tab()
    await expect.element(address).toBeValid()
  },
)

test('a second sender is the default only when asked, and may be named', async () => {
  const bodies: unknown[] = []
  const { screen } = await addSenderTo(smtp, [
    handleSiteIntegrationsList({ body: [sender] }),
    recordSenders(bodies),
  ])

  await screen.getByRole('textbox', { name: 'From address' }).fill('hi@acme.com')
  await screen.getByRole('button', { name: 'Advanced settings' }).click()
  await screen.getByLabelText(/^Name/).fill(' Mailer ')
  await screen.getByLabelText('Set as default').click()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect.poll(() => bodies).toMatchObject([{ name: ' Mailer ', isDefault: true }])
})

test('adds a sender from an SES account without accepting credentials', async () => {
  const bodies: unknown[] = []
  const { screen, account } = await addSenderTo(ses, [recordSenders(bodies)])

  await expect.element(screen.getByLabelText(/^Custom endpoint/)).not.toBeInTheDocument()
  await expect.element(screen.getByLabelText(/^Secret access key/)).not.toBeInTheDocument()
  await screen.getByLabelText(/^From address/).fill('hi@acme.com')
  await screen.getByRole('button', { name: 'Advanced settings' }).click()
  await screen.getByLabelText(/^From name/).fill('Acme')
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      { config: { kind: 'connectedSes', connectionId: account.id, fromName: 'Acme' } },
    ])
})

// A configuration set is named as SES names one: a name it would not take is flagged at the first
// submit, and nothing is sent until it is fixed.
test('checks an SES configuration set name at the submit', async () => {
  const bodies: unknown[] = []
  const { screen } = await addSenderTo(ses, [recordSenders(bodies)])

  await screen.getByLabelText(/^From address/).fill('hi@acme.com')
  await screen.getByRole('button', { name: 'Advanced settings' }).click()
  await screen.getByLabelText(/^Configuration set/).fill('my set')
  await screen.getByLabelText(/^From address/).click()
  await expect.element(screen.getByLabelText(/^Configuration set/)).toBeValid()
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect.element(screen.getByLabelText(/^Configuration set/)).toBeInvalid()
  expect(bodies).toEqual([])

  await screen.getByLabelText(/^Configuration set/).fill('marketing')
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([{ config: { kind: 'connectedSes', configurationSet: 'marketing' } }])
})

test('reports a refused sender and keeps the form', async () => {
  const { screen } = await addSenderTo(smtp, [
    handleSiteSendingSetupCreateSender(() => problem(400, { detail: 'bad host' })),
  ])

  await screen.getByRole('textbox', { name: 'From address' }).fill('hi@acme.com')
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect.element(screen.getByText('Failed to save provider')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('textbox', { name: 'From address' }))
    .toHaveValue('hi@acme.com')
})

test('adds a sender with a Provider limit', async () => {
  const bodies: unknown[] = []
  const { screen } = await addSenderTo(smtp, [recordSenders(bodies)])

  await screen.getByRole('textbox', { name: 'From address' }).fill('hi@acme.com')
  await screen.getByRole('button', { name: 'Advanced settings' }).click()
  await screen.getByLabelText('Max per second').fill('5')
  await screen.getByLabelText('Max per 24 hours').fill('1000')
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect.poll(() => bodies).toMatchObject([{ maxPerSecond: 5, maxPerDay: 1000 }])
})

function duplicateTelegramRefusal(token: string) {
  if (token === '7:rotated') {
    return problem(409, {
      errors: { 'authorization.token': 'This Telegram bot is already connected' },
    })
  }
  return undefined
}

function recordTelegramSender({
  accounts,
  senders,
  account,
  input,
  token,
  botNames,
}: {
  accounts: ConnectionResource[]
  senders: ReturnType<typeof emailIntegration>[]
  account: ConnectionResource
  input: { name?: string; isDefault?: boolean }
  token: string
  botNames: Map<string, string>
}) {
  accounts.push(account)
  const saved = emailIntegration(testId(8), input.name ?? '', {
    channel: 'telegram',
    provider: 'telegram',
    isDefault: input.isDefault ?? false,
    config: {
      kind: 'connectedTelegram',
      botId: 123,
      username: answerOf(botNames, token),
      connectionId: account.id,
    },
  })
  senders.push(saved)
  return HttpResponse.json({
    state: 'connected',
    connectionId: account.id,
    senderId: saved.id,
  })
}

test('connects a second Telegram bot with its own name and token, leaving the default alone', async () => {
  const first = accountOf(telegram)
  const second = { ...first, id: testId(51), name: 'Study club' }
  const bot = emailIntegration(testId(7), 'News', {
    channel: 'telegram',
    provider: 'telegram',
    isDefault: true,
    config: { kind: 'connectedTelegram', connectionId: first.id, botId: 7, username: 'news_bot' },
  })
  const accounts = [first]
  const senders = [bot]
  const botNames = new Map([['123:fixture', 'study_bot']])
  const { screen, router } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCatalog({ body: [telegram] }),
      handleSiteConnectionsList(() => HttpResponse.json(accounts)),
      handleSiteIntegrationsList(() => HttpResponse.json(senders)),
      handleSiteSendingSetupCreateKnownSender(async ({ request }) => {
        const { name, authorization, sender: input } = await request.json()
        const token = authorization.token ?? ''
        const refused = duplicateTelegramRefusal(token)
        // A matching token leaves both the account and sender lists unchanged.
        return (
          refused ??
          recordTelegramSender({
            accounts,
            senders,
            account: { ...second, name },
            input,
            token,
            botNames,
          })
        )
      }),
    ],
    { providerId: 'telegram' },
  )
  await expect.element(screen.getByRole('link', { name: '@news_bot' })).toBeVisible()
  await screen.getByRole('textbox', { name: 'Name' }).fill('Study club')
  await screen.getByLabelText(/^Bot token/).fill('7:rotated')
  await screen.getByRole('button', { name: 'Connect', exact: true }).click()
  await expect.element(screen.getByText('This Telegram bot is already connected')).toBeVisible()
  await screen.getByLabelText(/^Bot token/).fill('123:fixture')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Connect', exact: true }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/${workspaceId}/settings/sending-providers/accounts/${second.id}`)
  expect(senders).toMatchObject([
    { name: 'News', isDefault: true, config: { connectionId: first.id, username: 'news_bot' } },
    {
      name: 'Study club',
      isDefault: false,
      config: { connectionId: second.id, username: 'study_bot' },
    },
  ])
})

test('a Telegram bot warns that connecting replaces its webhook', async () => {
  const bodies: unknown[] = []
  const { screen, account } = await addSenderTo(telegram, [recordSenders(bodies)])

  await expect
    .element(screen.getByText("Connecting replaces the bot's webhook"))
    .toBeInTheDocument()
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: 'Example account',
        isDefault: false,
        maxPerSecond: null,
        maxPerDay: null,
        config: { kind: 'connectedTelegram', connectionId: account.id },
      },
    ])
})

test('adds a Twilio sender using the account and no credentials', async () => {
  const bodies: unknown[] = []
  const { screen, account } = await addSenderTo(twilio, [recordSenders(bodies)])

  await expect.element(screen.getByLabelText(/^Auth Token/)).not.toBeInTheDocument()
  await screen.getByLabelText(/^Send from/).fill('+15017250604')
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        config: {
          kind: 'connectedSms',
          connectionId: account.id,
          settings: { from: '+15017250604' },
        },
      },
    ])
})

test("shows the server's refusal of a sender's setting under that field", async () => {
  const { screen } = await addSenderTo(twilio, [
    handleSiteSendingSetupCreateSender(() =>
      problem(400, {
        errors: { 'config.settings.from': ['has the wrong format'] },
      }),
    ),
  ])

  await screen.getByLabelText(/^Send from/).fill('not a number')
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect.element(screen.getByText('has the wrong format')).toBeVisible()
})

test('repairs a sender setup, naming the Provider, from the saved account with an explicit submission', async () => {
  const account = accountOf(plainSms)
  const writes: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({
      body: [workspacePayload({ permissions: ['integrations:manage'] })],
    }),
    handleSiteConnectionsCatalog({ body: [plainSms] }),
    handleSiteConnectionsGet({ body: account }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteSendingSetupRepairStatus({ body: { required: true } }),
    handleSiteSendingSetupRepair(async ({ params, request }) => {
      writes.push({ id: params.id, body: await request.json() })
      return HttpResponse.json({ state: 'unconfirmed', connectionId: account.id })
    }),
  )
  const { screen } = await renderWithRouter(
    <RepairSendingAccountSenderPage />,
    routeMount(repairRoute, { workspaceId, connectionId: account.id }),
  )

  await expect.element(screen.getByRole('heading', { name: 'Repair sender setup' })).toBeVisible()
  await expect.element(screen.getByText(/checks the sender at Vonage/)).toBeVisible()
  expect(writes).toEqual([])
  await screen.getByLabelText(/^Send from/).fill('+15017250604')
  await screen.getByRole('button', { name: 'Repair Vonage sender setup' }).click()

  await expect.element(screen.getByText(/Vonage could not confirm a usable callback/)).toBeVisible()
  expect(writes).toMatchObject([
    {
      id: account.id,
      body: { config: { connectionId: account.id, settings: { from: '+15017250604' } } },
    },
  ])
})

test('does not show a repair form when the saved account has no unresolved setup', async () => {
  const account = accountOf(twilio)
  worker.use(
    handleSiteWorkspacesList({
      body: [workspacePayload({ permissions: ['integrations:manage'] })],
    }),
    handleSiteConnectionsCatalog({ body: [twilio] }),
    handleSiteConnectionsGet({ body: account }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteSendingSetupRepairStatus({ body: { required: false } }),
  )
  const { screen } = await renderWithRouter(
    <RepairSendingAccountSenderPage />,
    routeMount(repairRoute, { workspaceId, connectionId: account.id }),
  )
  await expect
    .element(screen.getByText('This account has no unresolved sender setup'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: /^Repair .* sender setup$/ }))
    .not.toBeInTheDocument()
})

test('replaces the available sender choices when the region changes', async () => {
  const requests: unknown[] = []
  const { screen, account } = await addSenderTo(regional, [
    handleSiteConnectionsSenderOptions(async ({ params, request }) => {
      const { dependencies, search, pageToken } = await request.json()
      const scope = [dependencies?.region ?? '', search ?? '', pageToken ?? ''].join('/')
      requests.push({ id: params.id, scope })
      const [option, nextPageToken] = answerOf(
        new Map([
          ['East//', ['EastShop', '']],
          ['East/shop/', ['EastShop', 'more']],
          ['East/shop/more', ['EastOutlet', '']],
          ['West//', ['WestShop', '']],
        ]),
        scope,
      )
      return HttpResponse.json({ options: [{ value: option, label: option }], nextPageToken })
    }),
  ])

  const region = screen.getByRole('combobox', { name: /^Region/ })
  await region.click()
  await screen.getByRole('option', { name: 'East' }).click()
  await screen.getByRole('textbox', { name: 'Search senders' }).fill('shop')
  await screen.getByRole('button', { name: 'Load more senders' }).click()
  const approved = screen.getByRole('combobox', { name: /^Approved sender/ })
  await approved.click()
  await screen.getByRole('option', { name: 'EastOutlet' }).click()
  await expect.element(approved).toHaveValue('EastOutlet')
  await region.click()
  await screen.getByRole('option', { name: 'West' }).click()
  await expect.element(approved).toHaveValue('')
  await approved.click()
  await expect.element(screen.getByRole('option', { name: 'WestShop' })).toBeVisible()
  await expect
    .poll(() => requests)
    .toEqual(
      expect.arrayContaining([
        { id: account.id, scope: 'East/shop/more' },
        { id: account.id, scope: 'West//' },
      ]),
    )
})

test('replaces the available sender choices when the sender type changes', async () => {
  const requests: string[] = []
  const offered = new Map([
    ['number', '+15550100'],
    ['service', 'MessagingService1'],
  ])
  const { screen } = await addSenderTo(typed, [
    handleSiteConnectionsSenderOptions(async ({ request }) => {
      const { dependencies } = await request.json()
      const kind = dependencies?.senderType ?? ''
      requests.push(kind)
      const option = answerOf(offered, kind)
      return HttpResponse.json({ options: [{ value: option, label: option }], nextPageToken: '' })
    }),
  ])

  const senderType = screen.getByRole('combobox', { name: /^Sender type/ })
  await senderType.click()
  await screen.getByRole('option', { name: 'Phone number' }).click()
  const approved = screen.getByRole('combobox', { name: /^Approved sender/ })
  await approved.click()
  await screen.getByRole('option', { name: '+15550100' }).click()
  await expect.element(approved).toHaveValue('+15550100')
  await senderType.click()
  await screen.getByRole('option', { name: 'Messaging service' }).click()
  await expect.element(approved).toHaveValue('')
  await approved.click()
  await expect.element(screen.getByRole('option', { name: 'MessagingService1' })).toBeVisible()
  await expect.element(screen.getByRole('option', { name: '+15550100' })).not.toBeInTheDocument()
  await expect.poll(() => requests).toEqual(expect.arrayContaining(['number', 'service']))
})

test('starts a new sender from the defaults of the Provider schema', async () => {
  const bodies: unknown[] = []
  const defaulted: SiteProviderCatalogEntry = {
    ...twilio,
    smsSendSchema: JSON.stringify({
      type: 'object',
      required: ['from'],
      properties: { from: { type: 'string', title: 'Send from', default: 'Globex' } },
    }),
  }
  const { screen } = await addSenderTo(defaulted, [recordSenders(bodies)])

  await expect.element(screen.getByLabelText(/^Send from/)).toHaveValue('Globex')
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect
    .poll(() => bodies)
    .toMatchObject([{ config: { kind: 'connectedSms', settings: { from: 'Globex' } } }])
})

test('opens Advanced settings for a field there that breaks its own format', async () => {
  const withContact: SiteProviderCatalogEntry = {
    ...smtp,
    accountSchema: JSON.stringify({
      $schema: 'https://json-schema.org/draft/2020-12/schema',
      type: 'object',
      required: ['host'],
      properties: {
        host: { type: 'string', title: 'Server host' },
        contact: { type: 'string', title: 'Contact email', format: 'email' },
      },
    }),
  }
  const { screen } = await mount(
    ['integrations:manage'],
    [handleSiteConnectionsCatalog({ body: [withContact] })],
  )
  const advanced = screen.getByRole('button', { name: 'Advanced settings' })
  await screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
  await screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await advanced.click()
  await screen.getByRole('textbox', { name: 'Contact email' }).fill('not-an-address')
  await advanced.click()
  await expect.element(advanced).toHaveAttribute('aria-expanded', 'false')
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect.element(advanced).toHaveAttribute('aria-expanded', 'true')
  await expect
    .element(screen.getByRole('textbox', { name: 'Contact email' }))
    .toHaveAttribute('aria-invalid', 'true')
})
test('opens the sender form from the account ID and closes back to that account', async () => {
  const account = accountOf(smtp)
  const { screen, router } = await mount(
    ['integrations:manage'],
    [handleSiteConnectionsGet({ body: account })],
    { connectionId: account.id },
  )
  await expect
    .element(screen.getByRole('heading', { name: 'Add sender to Example account' }))
    .toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Close' }).click()
  await expect.poll(() => router.state.location.pathname).toBe(accountPath(account))
})

test('a missing saved account does not offer another account’s sender form', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [handleSiteConnectionsGet(() => problem(404)), handleSiteConnectionsList({ body: [relay] })],
    { connectionId: testId(51) },
  )
  await expect.element(screen.getByRole('heading', { name: 'Page not found' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Add sender' })).not.toBeInTheDocument()
})

test('a member who can read the saved account cannot add a sender without permission', async () => {
  const { screen } = await mount([], [handleSiteConnectionsGet({ body: relay })], {
    connectionId: relay.id,
  })
  await expect.element(screen.getByRole('heading', { name: 'Add sender to SMTP' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Close' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Add sender' })).not.toBeInTheDocument()
})

test('shows a refused Provider-owned sender beside the choice', async () => {
  const number = '+15550100'
  const reason = 'The Provider no longer offers this number'
  const { screen, account, router } = await addSenderTo(vonage, [
    handleSiteConnectionsSenderOptions({
      body: { options: [{ value: number, label: number }], nextPageToken: '' },
    }),
    handleSiteSendingSetupCreateSender(() =>
      HttpResponse.json({
        state: 'senderRequired',
        connectionId: account.id,
        errors: { 'config.settings.from': [reason] },
      }),
    ),
  ])

  await screen.getByRole('combobox', { name: 'Number' }).click()
  await screen.getByRole('option', { name: number }).click()
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect.element(screen.getByText(reason)).toBeVisible()
  expect(router.state.location.pathname).toBe(newSenderPath(account))
})

test('reload recovers the exact sender after the submit reply is lost', async () => {
  const submissions: string[] = []
  const reads: string[] = []
  const handlers = [
    handleSiteSendingSetupCreateSender(async ({ request }) => {
      const body = await request.json()
      submissions.push(body.submissionId)
      return HttpResponse.error()
    }),
    handleSiteSendingSetupOutcome(({ params }) => {
      reads.push(params.submissionId)
      return HttpResponse.json({
        state: 'connected',
        connectionId: accountOf(smtp).id,
        senderId: sender.id,
      })
    }),
    handleSiteIntegrationsGet({ body: sender }),
  ]
  const first = await addSenderTo(smtp, handlers)
  const actualStorageKey = `sending-sender-setup:${workspaceId}:${first.account.id}`
  try {
    await first.screen.getByRole('textbox', { name: 'From address' }).fill('sales@example.com')
    await first.screen.getByRole('button', { name: 'Add sender' }).click()
    await expect.element(first.screen.getByRole('link', { name: sender.name })).toBeVisible()
    await expect
      .element(first.screen.getByRole('link', { name: sender.name }))
      .toHaveAttribute(
        'href',
        `/workspaces/${workspaceId}/settings/sending-providers/senders/${sender.id}`,
      )
    expect(submissions).toEqual([expect.any(String)])
    expect(sessionStorage.getItem(actualStorageKey)).toBe(JSON.stringify(submissions[0]))

    await first.screen.unmount()
    reads.length = 0
    const second = await addSenderTo(smtp, handlers)
    await expect.element(second.screen.getByRole('link', { name: sender.name })).toBeVisible()
    expect(reads).toEqual(submissions)
    expect(submissions).toEqual([expect.any(String)])
  } finally {
    sessionStorage.removeItem(actualStorageKey)
  }
})
