import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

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
  maturity: '',
  categories: ['sms'],
  capabilities: ['smsSend'],
  setup: 'vonage',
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
  const senders: unknown[] = []
  const { screen, router } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCatalog({ body: [vonage] }),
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
    { providerId: 'vonage' },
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
    { config: { kind: 'connectedSms', connectionId: text.id, from: number } },
  ])
  await expect.poll(() => router.state.location.pathname).toBe(accountPage)
})

test('a Provider the Workspace does not offer has no page', async () => {
  const { screen } = await mount(['integrations:manage'], [], { providerId: 'unknown' })
  await expect.element(screen.getByText('404')).toBeVisible()
})
