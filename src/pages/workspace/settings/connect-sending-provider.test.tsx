import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsCreate,
  handleSiteConnectionsList,
  handleSiteConnectionsSenderOptions,
  handleSiteIntegrationsCreate,
  handleSiteIntegrationsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  ConnectionResource,
  Permission,
  SiteCreateIntegrationInput,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/connect/$providerId.tsx'
import { answerOf } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { emailIntegration, testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { ConnectSendingProviderPage } from './connect-sending-provider.tsx'

const smtp: SiteProviderCatalogEntry = {
  providerId: 'smtp',
  displayName: 'SMTP',
  description: 'Send through any SMTP server.',
  documentationUrl: '',
  maturity: 'beta',
  categories: ['email'],
  capabilities: ['emailSend'],
  setup: 'smtp',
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
  logoHash: '',
}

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

async function mount(
  permissions: Permission[],
  extra: Parameters<typeof worker.use> = [],
  {
    providerId = 'smtp',
    search = {},
  }: { providerId?: string; search?: Record<string, string> } = {},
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
  return renderWithRouter(
    <ConnectSendingProviderPage />,
    withSearch(routeMount(Route, { workspaceId, providerId }), search),
  )
}

test('connects the account and its first sender from one short form and opens the account', async () => {
  const accounts: unknown[] = []
  const senders: unknown[] = []
  const { screen, router } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCreate(async ({ request }) => {
        accounts.push(await request.json())
        return HttpResponse.json(relay, { status: 201 })
      }),
      handleSiteIntegrationsCreate(async ({ request }) => {
        senders.push(await request.json())
        return HttpResponse.json(sender, { status: 201 })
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

  await expect.poll(() => senders).toMatchObject([{ config: { kind: 'connectedSmtp' } }])
  expect(accounts).toMatchObject([
    {
      name: 'SMTP',
      providerId: 'smtp',
      authorization: { host: 'relay.example.com', port: '587' },
    },
  ])
  expect(senders).toMatchObject([
    { config: { kind: 'connectedSmtp', connectionId: relay.id, from: 'news@example.com' } },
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
      handleSiteConnectionsCreate(async ({ request }) => {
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
      handleSiteConnectionsCreate(async ({ request }) => {
        accounts.push(await request.json())
        return HttpResponse.json(relay, { status: 201 })
      }),
      handleSiteIntegrationsCreate({ body: sender, status: 201 }),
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
      handleSiteConnectionsCreate(async ({ request }) => {
        accounts.push(await request.json())
        return HttpResponse.json(relay, { status: 201 })
      }),
      handleSiteIntegrationsCreate({ body: sender, status: 201 }),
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
      handleSiteConnectionsCreate(() => {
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

test('names the account after the Provider unless the Workspace has one of that name', async () => {
  const bodies: unknown[] = []
  const { screen } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsList({ body: [relay, { ...relay, id: testId(11), name: 'SMTP 2' }] }),
      handleSiteConnectionsCreate(async ({ request }) => {
        bodies.push(await request.json())
        return HttpResponse.json({ ...relay, id: testId(12) }, { status: 201 })
      }),
      handleSiteIntegrationsCreate({ body: sender, status: 201 }),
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
    [handleSiteConnectionsList({ body: [relay] })],
  )
  const choice = screen.getByRole('link', { name: relay.name })
  await expect.element(choice).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'Server host' })).not.toBeInTheDocument()
  expect(linkTarget(choice.element()).search).toEqual({ account: relay.id })
  await expect.element(screen.getByRole('button', { name: 'Connect a new account' })).toBeVisible()
  await expectAccessible()

  worker.use(
    handleSiteIntegrationsCreate(async ({ request }) => {
      senders.push(await request.json())
      return HttpResponse.json(sender, { status: 201 })
    }),
  )
  await choice.click()
  // The account is in the address: a reload keeps the step.
  await expect.poll(() => router.state.location.search).toEqual({ account: relay.id })
  await screen.getByRole('textbox', { name: 'From address' }).fill('sales@example.com')
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect.poll(() => senders).toMatchObject([{ config: { connectionId: relay.id } }])
  expect(senders).toMatchObject([
    { config: { kind: 'connectedSmtp', connectionId: relay.id, from: 'sales@example.com' } },
  ])
  await expect.poll(() => router.state.location.pathname).toBe(accountPage)
})

test('lands on the account with the sender still to add when the sender is refused', async () => {
  const { screen, router } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCreate({ body: relay, status: 201 }),
      handleSiteIntegrationsCreate(() =>
        problem(400, {
          detail: 'The address is not allowed.',
          errors: { 'config.from': 'The address is not allowed.' },
        }),
      ),
    ],
  )
  await screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
  await screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect.poll(() => router.state.location.pathname).toBe(accountPage)
  await expect.element(screen.getByText('The address is not allowed.')).toBeVisible()
})

test('lands on the account and tells the save is unconfirmed when the answer to the sender is lost', async () => {
  const senders: unknown[] = []
  const { screen, router } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCreate({ body: relay, status: 201 }),
      handleSiteIntegrationsCreate(async ({ request }) => {
        senders.push(await request.json())
        return HttpResponse.error()
      }),
    ],
  )
  await screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
  await screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await screen.getByRole('button', { name: 'Connect' }).click()
  // The account is saved and stays: the page goes on to it, where the list of senders shows whether
  // the lost save landed.
  await expect.poll(() => router.state.location.pathname).toBe(accountPage)
  await expect
    .element(
      screen.getByText(
        'The server did not confirm the save. Check the list of senders before adding it again.',
      ),
    )
    .toBeVisible()
  expect(senders).toMatchObject([{ config: { kind: 'connectedSmtp', connectionId: relay.id } }])
})

test('finds the saved account when the answer to its save is lost and does not create it twice', async () => {
  const connections: ConnectionResource[] = []
  const accounts: unknown[] = []
  const { screen, router } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsList(() => HttpResponse.json(connections)),
      handleSiteConnectionsCreate(async ({ request }) => {
        accounts.push(await request.json())
        connections.push(relay)
        return HttpResponse.error()
      }),
    ],
  )
  await screen.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
  await screen.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await screen.getByRole('button', { name: 'Connect' }).click()
  await expect.element(screen.getByText('Save unconfirmed')).toBeVisible()
  await screen.getByRole('button', { name: 'Check again' }).click()
  await screen.getByRole('button', { name: relay.name }).click()
  await expect.poll(() => router.state.location.search).toEqual({ account: relay.id })
  await expect.element(screen.getByRole('textbox', { name: 'From address' })).toBeVisible()
  // The account was written once: the lost answer did not lead to a second write.
  expect(accounts).toMatchObject([{ name: 'SMTP' }])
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
  setup: 'sms',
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

// A Twilio sender is picked from the Provider's own list of numbers.
const twilioNumbers: SiteProviderCatalogEntry = {
  ...vonage,
  providerId: 'twilio',
  displayName: 'Twilio',
}

test("asks for a Twilio sender picked from the Provider's own list only once the account is saved", async () => {
  const number = '+15550100'
  const text = { ...relay, providerId: 'twilio', name: 'Twilio' }
  const connections: ConnectionResource[] = []
  const senders: unknown[] = []
  const { screen, router } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCatalog({ body: [twilioNumbers] }),
      handleSiteConnectionsList(() => HttpResponse.json(connections)),
      handleSiteConnectionsCreate(() => {
        connections.push(text)
        return HttpResponse.json(text, { status: 201 })
      }),
      handleSiteConnectionsSenderOptions({
        body: { options: [{ value: number, label: number }], nextPageToken: '' },
      }),
      handleSiteIntegrationsCreate(async ({ request }) => {
        senders.push(await request.json())
        return HttpResponse.json(sender, { status: 201 })
      }),
    ],
    { providerId: 'twilio' },
  )
  await screen.getByLabelText(/^API key/).fill('secret')
  await expect.element(screen.getByRole('combobox', { name: 'Number' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Connect' }).click()
  // The step is in the address, so a reload keeps it.
  await expect.poll(() => router.state.location.search).toEqual({ account: text.id })
  await screen.getByRole('combobox', { name: 'Number' }).click()
  await screen.getByRole('option', { name: number }).click()
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect.poll(() => senders).toMatchObject([{ config: { connectionId: text.id } }])
  expect(senders).toMatchObject([
    { config: { kind: 'connectedSms', connectionId: text.id, settings: { from: number } } },
  ])
  await expect.poll(() => router.state.location.pathname).toBe(accountPage)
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
  setup: 'ses',
  accountSchema: '',
}
const telegram: SiteProviderCatalogEntry = {
  ...smtp,
  providerId: 'telegram',
  displayName: 'Telegram',
  categories: ['chat'],
  capabilities: ['telegramBot'],
  setup: 'telegram',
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
  setup: 'sms',
  smsSendSchema: JSON.stringify({
    type: 'object',
    required: ['from'],
    properties: { from: { type: 'string', title: 'Send from' } },
  }),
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
      handleSiteConnectionsList({ body: [account] }),
      ...extra,
    ],
    { providerId: provider.providerId, search: { account: account.id } },
  )
  return { ...mounted, account }
}

function recordSenders(bodies: unknown[]) {
  return handleSiteIntegrationsCreate(async ({ request }) => {
    bodies.push(await request.json())
    return HttpResponse.json(sender, { status: 201 })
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
    handleSiteIntegrationsCreate(() => problem(400, { detail: 'bad host' })),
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

function telegramConnectionId(config: SiteCreateIntegrationInput['config']) {
  if (config.kind !== 'connectedTelegram') {
    throw new Error('Expected a Telegram sender')
  }
  return config.connectionId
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
  const authorized = new Map<string, string>()
  const { screen, router } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCatalog({ body: [telegram] }),
      handleSiteConnectionsList(() => HttpResponse.json(accounts)),
      handleSiteIntegrationsList(() => HttpResponse.json(senders)),
      handleSiteConnectionsCreate(async ({ request }) => {
        const { name, authorization } = await request.json()
        const saved = { ...second, name }
        accounts.push(saved)
        authorized.set(saved.id, answerOf(botNames, authorization.token))
        return HttpResponse.json(saved, { status: 201 })
      }),
      handleSiteIntegrationsCreate(async ({ request }) => {
        const { config, name = '', isDefault = false } = await request.json()
        const accountId = telegramConnectionId(config)
        const username = answerOf(authorized, accountId)
        const saved = emailIntegration(testId(8), name, {
          channel: 'telegram',
          provider: 'telegram',
          isDefault,
          config: { kind: 'connectedTelegram', botId: 123, username, connectionId: accountId },
        })
        senders.push(saved)
        return HttpResponse.json(saved, { status: 201 })
      }),
    ],
    { providerId: 'telegram' },
  )
  await expect.element(screen.getByRole('link', { name: '@news_bot' })).toBeVisible()
  await screen.getByRole('textbox', { name: 'Name' }).fill('Study club')
  await screen.getByLabelText(/^Bot token/).fill('7:rotated')
  await screen.getByRole('button', { name: 'Connect', exact: true }).click()
  await expect.element(screen.getByText(/@news_bot is already connected/)).toBeVisible()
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
    handleSiteIntegrationsCreate(() =>
      problem(400, {
        errors: { 'config.settings.from': ['has the wrong format'] },
      }),
    ),
  ])

  await screen.getByLabelText(/^Send from/).fill('not a number')
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect.element(screen.getByText('has the wrong format')).toBeVisible()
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
