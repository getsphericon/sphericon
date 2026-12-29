import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  CallbackSetup,
  ConnectionCheck,
  ConnectionResource,
  Permission,
  SendingDomainResource,
  SiteIntegrationResource,
  SiteSetupSender,
  SiteUpdateConnectionInput,
  SiteUpdateIntegrationInput,
  SiteCreateIntegrationInput,
  CreateSendingDomainInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteAuditListUrl } from '../../../generated/site-orval/site-audit/site-audit.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsCheckMockHandler,
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteConnectionsGetUrl,
  getSiteConnectionsCheckUrl,
  getSiteConnectionsUpdateUrl,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteInstanceGetReleaseMockHandler } from '../../../generated/site-orval/site-instance/site-instance.msw.ts'
import {
  getSiteIntegrationsListMockHandler,
  getSiteIntegrationsGetMockHandler,
} from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import {
  getSiteIntegrationsGetUrl,
  getSiteIntegrationsListUrl,
  getSiteIntegrationsUpdateUrl,
  getSiteIntegrationsDeleteUrl,
  getSiteIntegrationsCreateUrl,
  getSiteIntegrationsTestSendUrl,
} from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteSendingDomainsListMockHandler } from '../../../generated/site-orval/site-sending-domains/site-sending-domains.msw.ts'
import {
  getSiteSendingDomainsListUrl,
  getSiteSendingDomainsCreateUrl,
  getSiteSendingDomainsVerifyUrl,
} from '../../../generated/site-orval/site-sending-domains/site-sending-domains.ts'
import { getSiteSetupChecklistGetMockHandler } from '../../../generated/site-orval/site-setup-checklist/site-setup-checklist.msw.ts'
import { getSiteSetupChecklistGetUrl } from '../../../generated/site-orval/site-setup-checklist/site-setup-checklist.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesCreateConsentStatementUrl } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { answerOf, inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  ALL_SETUP_STEPS,
  SHOPIFY_DATA_SOURCE,
  TIMESTAMPS,
  emailIntegration,
  genericEmailConfig,
  page,
  siteProvider,
  standing,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { idle } from '../../../test/queryClients.ts'
import { recording } from '../../../test/recording.ts'
import { renderApp, renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { connection, refusedStanding, unreadableStanding } from '../../../test/sendingProviders.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { NewSenderModal } from './new-sending-account-sender.tsx'
import { SendingAccountPage } from './sending-account.tsx'
import { SenderModal } from './sending-sender.tsx'

const account = connection(10, 'smtp', { name: 'Marketing relay' })

const catalog = getSiteConnectionsCatalogMockHandler([
  siteProvider({
    providerId: 'smtp',
    displayName: 'SMTP',
    description: 'Send through any SMTP server.',
    documentationUrl: '',
    maturity: 'beta',
    categories: [{ id: 'email', title: 'Email' }],
    capabilities: ['emailSend'],
    setupSteps: ALL_SETUP_STEPS,
    sendersPerAccount: 'many',
    setup: 'accountSchema',
    useSchemas: {
      emailSend: JSON.stringify({
        type: 'object',
        required: ['from'],
        properties: { from: { type: 'string', title: 'From address', 'x-identity': true } },
      }),
    },
    accountSchema: JSON.stringify({
      type: 'object',
      required: ['host'],
      properties: { host: { type: 'string', title: 'Server host' } },
    }),
    logoHash: '',
  }),
  siteProvider({
    providerId: 'vonage',
    displayName: 'Vonage',
    description: 'Send texts through Vonage.',
    documentationUrl: '',
    maturity: 'stable',
    categories: [{ id: 'sms', title: 'SMS' }],
    capabilities: ['smsSend'],
    setupSteps: ['deliveryNotifications'],
    setup: 'accountSchema',
    accountSchema: '',
    logoHash: '',
  }),
])

function sender(id: number, name: string, from: string) {
  return emailIntegration(testId(id), name, {
    config: genericEmailConfig(account.id, from),
  })
}

const available: ConnectionCheck = {
  access: 'available',
  permissions: [],
  features: [],
  warnings: [],
}

interface MountOptions {
  record?: ConnectionResource
  workspaceFields?: Parameters<typeof workspacePayload>[0]
}

async function mount(
  permissions: Permission[],
  extra: Parameters<typeof worker.use> = [],
  { record = account, workspaceFields = {} }: MountOptions = {},
) {
  const workspace = workspacePayload({ ...workspaceFields, permissions })
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsGetUrl(':workspaceId', ':connectionId'),
      ({ params }) =>
        params.connectionId === record.id ? HttpResponse.json(record) : siteRefusal(404),
    ),
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
    ...extra,
    catalog,
    getSiteSetupChecklistGetMockHandler(checklist()),
    getSiteSendingDomainsListMockHandler(page([])),
  )
  return renderWithRouter(<SendingAccountPage />, {
    ...routeMount(Route, {
      workspaceId: workspace.id,
      providerId: record.providerId,
      accountId: record.id,
    }),
    destinations: [
      { route: newSenderRoute, ui: <NewSenderModal /> },
      { route: senderRoute, ui: <SenderModal /> },
    ],
  })
}

test('shows the Provider, the working access and the senders of the account', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [
      getSiteConnectionsCheckMockHandler(available),
      http.get<{ workspaceId: string; integrationId: string }>(
        getSiteIntegrationsGetUrl(':workspaceId', ':integrationId'),
        ({ params }) =>
          HttpResponse.json({
            ...sender(Number(params.integrationId), 'Newsletter', 'news@example.com'),
          }),
      ),
      getSiteIntegrationsListMockHandler([
        { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true },
        {
          ...sender(2, 'Elsewhere', 'other@example.com'),
          config: genericEmailConfig(testId(99), 'other@example.com'),
        },
      ]),
    ],
  )
  await expect
    .element(screen.getByRole('heading', { level: 1, name: 'Marketing relay' }))
    .toBeVisible()
  // The trail leads to the list and the provider, and ends with the account itself.
  const trail = screen.getByRole('navigation', { name: 'Breadcrumbs' })
  await expect.element(trail.getByRole('link', { name: 'Sending providers' })).toBeVisible()
  await expect.element(trail.getByRole('link', { name: 'SMTP' })).toBeVisible()
  await expect.element(trail.getByText('Marketing relay')).toHaveAttribute('aria-current', 'page')
  await expect.element(screen.getByText('Send through any SMTP server.')).toBeVisible()
  await expect.element(screen.getByText('Beta')).toBeVisible()
  await expect
    .element(screen.getByRole('region', { name: 'Access' }).getByText('Available'))
    .toBeVisible()
  const senders = screen.getByRole('region', { name: 'Senders' })
  const row = senders.getByRole('row', { name: /Newsletter/ })
  await expect.element(row.getByText('news@example.com')).toBeVisible()
  await expect.element(row.getByText('Email')).toBeVisible()
  await expect.element(row.getByText('Default')).toBeVisible()
  await expect.element(senders.getByText('Elsewhere')).not.toBeInTheDocument()
  await expectAccessible()
})

const bot = { ...account, name: 'Study club', providerId: 'telegram' }
const studyBot = emailIntegration(testId(7), 'Study club', {
  channel: 'telegram',
  provider: 'telegram',
  config: {
    kind: 'generic',
    providerId: 'telegram',
    connectionId: bot.id,
    channel: 'telegram',
    values: { username: 'study_bot' },
    address: 'study_bot',
  },
  inbound: { adapter: 'telegram', values: {}, secretsSet: ['secret'], secretsRetiring: [] },
  warnings: [],
  inboundAdapters: [],
})

test('replaces the token of the selected bot and checks its access again', async () => {
  const tokenStates = new Map([
    ['7:revoked', 'unavailable'],
    ['7:replacement', 'available'],
  ])
  const access = new Map<string, string | undefined>([[bot.id, '7:revoked']])
  const { screen } = await mount(
    ['integrations:manage'],
    [
      getSiteConnectionsCatalogMockHandler([
        siteProvider({
          providerId: 'telegram',
          displayName: 'Telegram',
          description: '',
          documentationUrl: '',
          categories: [{ id: 'chat', title: 'Chat' }],
          capabilities: ['telegramBot'],
          setup: 'accountSchema',
          accountSchema: JSON.stringify({
            type: 'object',
            required: ['token'],
            properties: { token: { type: 'string', title: 'Bot token', writeOnly: true } },
          }),
          logoHash: '',
        }),
      ]),
      http.post<{ workspaceId: string; connectionId: string }>(
        getSiteConnectionsCheckUrl(':workspaceId', ':connectionId'),
        ({ params }) =>
          HttpResponse.json({
            ...available,
            access: answerOf(tokenStates, access.get(params.connectionId)),
          }),
      ),
      getSiteIntegrationsListMockHandler([studyBot]),
      http.put<{ workspaceId: string; connectionId: string }, SiteUpdateConnectionInput>(
        getSiteConnectionsUpdateUrl(':workspaceId', ':connectionId'),
        async ({ params, request }) => {
          const { authorization } = await request.json()
          access.set(params.connectionId, authorization?.token)
          return HttpResponse.json(bot)
        },
      ),
    ],
    { record: bot },
  )
  await expect.element(screen.getByText('study_bot')).toBeVisible()
  await expect
    .element(screen.getByRole('region', { name: 'Access' }).getByText('Unavailable'))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Replace credentials' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Bot token/).fill('7:replacement')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await screen.getByRole('button', { name: 'Leave' }).click()
  await screen.getByRole('button', { name: 'Replace credentials' }).click()
  await expect.element(dialog.getByLabelText(/^Bot token/)).toHaveValue('')
  await dialog.getByLabelText(/^Bot token/).fill('7:replacement')
  await dialog.getByRole('button', { name: 'Save changes' }).click()
  // The check again says its outcome in a toast and in the Access section.
  await expect.element(screen.getByText('The access check finished.')).toBeVisible()
  await expect
    .element(screen.getByRole('region', { name: 'Access' }).getByText('Available'))
    .toBeVisible()
  await expectAccessible()
})

const telegramReport = (hookState: 'verified' | 'setupRequired'): ConnectionCheck => ({
  ...available,
  features: [{ capability: 'telegramBot', availability: 'available', hookState }],
})

test('checks the webhook independently of token access and updates it on retry', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [
      http.post<{ workspaceId: string; connectionId: string }>(
        getSiteConnectionsCheckUrl(':workspaceId', ':connectionId'),
        inTurn(
          () => HttpResponse.json(telegramReport('setupRequired')),
          () => HttpResponse.json(telegramReport('verified')),
        ),
      ),
      getSiteIntegrationsListMockHandler([studyBot]),
    ],
    { record: bot },
  )
  // The webhook is a finding of its own, under the access of the account.
  const access = screen.getByRole('region', { name: 'Access' })
  await expect
    .element(access.getByText('The delivery callback is waiting for setup.'))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Check again' }).click()
  await expect.element(access.getByText('The callback is verified.')).toBeVisible()
})

test('sets the only sender of a bot account as its default from its row', async () => {
  let isDefault = false
  const { screen } = await mount(
    ['integrations:manage'],
    [
      getSiteConnectionsCheckMockHandler(available),
      http.get<{ workspaceId: string }>(getSiteIntegrationsListUrl(':workspaceId'), () =>
        HttpResponse.json([{ ...studyBot, isDefault }]),
      ),
      getSiteIntegrationsGetMockHandler(studyBot),
      http.put<{ workspaceId: string; integrationId: string }, SiteUpdateIntegrationInput>(
        getSiteIntegrationsUpdateUrl(':workspaceId', ':integrationId'),
        async ({ params, request }) => {
          const update = await request.json()
          isDefault = params.integrationId === studyBot.id && update.isDefault === true
          return HttpResponse.json({ ...studyBot, isDefault })
        },
      ),
    ],
    { record: bot },
  )
  const row = screen
    .getByRole('region', { name: 'Senders' })
    .getByRole('row', { name: /Study club/ })
  await row.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Set as default' }).click()
  await expect.element(row.getByText('Default')).toBeVisible()
  await expectAccessible()
})

function senderResponse(records: SiteIntegrationResource[], id: string) {
  const record = records.find((item) => item.id === id)
  return record ? HttpResponse.json(record) : siteRefusal(404)
}

test('promotes one sender and deletes the former default on a shared account', async () => {
  const first = sender(1, 'First', 'first@example.com')
  const second = sender(2, 'Second', 'second@example.com')
  let records = [{ ...first, isDefault: true }, second]
  const { screen } = await mount(
    ['integrations:manage'],
    [
      getSiteConnectionsCheckMockHandler(available),
      http.get<{ workspaceId: string; integrationId: string }>(
        getSiteIntegrationsGetUrl(':workspaceId', ':integrationId'),
        ({ params }) => senderResponse(records, params.integrationId),
      ),
      http.get<{ workspaceId: string }>(getSiteIntegrationsListUrl(':workspaceId'), () =>
        HttpResponse.json(records),
      ),
      http.put<{ workspaceId: string; integrationId: string }, SiteUpdateIntegrationInput>(
        getSiteIntegrationsUpdateUrl(':workspaceId', ':integrationId'),
        async ({ params, request }) => {
          const update = await request.json()
          records = records.map((item) => ({
            ...item,
            isDefault: item.id === params.integrationId && update.isDefault === true,
          }))
          return senderResponse(records, params.integrationId)
        },
      ),
      http.delete<{ workspaceId: string; integrationId: string }>(
        getSiteIntegrationsDeleteUrl(':workspaceId', ':integrationId'),
        ({ params }) => {
          records = records.filter(({ id }) => id !== params.integrationId)
          return new HttpResponse(null, { status: 204 })
        },
      ),
    ],
  )
  await expect.element(screen.getByText('Available', { exact: true })).toBeVisible()
  const senders = screen.getByRole('region', { name: 'Senders' })
  const row = senders.getByRole('row', { name: /Second/ })
  await row.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Set as default' }).click()
  await expect.element(row.getByText('Default')).toBeVisible()
  const former = senders.getByRole('row', { name: /First/ })
  await former.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  const confirmation = screen.getByRole('dialog')
  await confirmation.getByLabelText('Type First to confirm').fill('First')
  await confirmation.getByRole('button', { name: 'Delete' }).click()
  await expect.element(former).not.toBeInTheDocument()
  await expect.element(row.getByText('Default')).toBeVisible()
})

test('says when access could not be confirmed and checks again on request', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [
      http.post<{ workspaceId: string; connectionId: string }>(
        getSiteConnectionsCheckUrl(':workspaceId', ':connectionId'),
        inTurn(
          () =>
            HttpResponse.json({ ...available, access: 'unknown', issue: 'temporarilyUnavailable' }),
          () => HttpResponse.json(available),
        ),
      ),
      getSiteIntegrationsListMockHandler([]),
    ],
  )
  const access = screen.getByRole('region', { name: 'Access' })
  await expect.element(access.getByText('Unverified')).toBeVisible()
  await access.getByRole('button', { name: 'Check again' }).click()
  await expect
    .element(screen.getByRole('region', { name: 'Access' }).getByText('Available'))
    .toBeVisible()
  await expectAccessible()
})

test("says on the page all that a check found, a sender's limits beside its issue", async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [
      getSiteConnectionsCheckMockHandler({
        ...available,
        access: 'unavailable',
        issue: 'setupRequired',
        senders: [
          {
            integrationId: testId(1),
            name: 'News sender',
            availability: 'unavailable',
            issue: 'permissionDenied',
            perSecond: 14,
            perDay: null,
          },
        ],
        importStreams: [{ id: 'customers', availability: 'unknown' }],
        features: [
          {
            capability: 'deliveryCallbacks',
            availability: 'unavailable',
            issue: 'setupRequired',
            hookState: 'setupRequired',
          },
        ],
      }),
      getSiteIntegrationsListMockHandler([]),
      getSiteConnectionsCatalogMockHandler([
        siteProvider({
          providerId: 'smtp',
          displayName: 'SMTP',
          dataSource: SHOPIFY_DATA_SOURCE,
          logoHash: '',
        }),
      ]),
    ],
  )
  const access = screen.getByRole('region', { name: 'Access' })
  await expect.element(access.getByText(/remove the ones you do not use/)).toBeVisible()
  await expect
    .element(access.getByText('Ask the provider administrator to grant the required permission.'))
    .toBeVisible()
  await expect.element(access.getByText('Customers')).toBeVisible()
  await expect.element(access.getByText('14 messages a second')).toBeVisible()
  await expect
    .element(access.getByText('The delivery callback is waiting for setup.'))
    .toBeVisible()
  await expect
    .element(access.getByText('Finish setting up signed delivery callbacks.'))
    .toBeVisible()
})

test("opening an account checks it anew after a row's Test connection", async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    getSiteInstanceGetReleaseMockHandler({}),
    getSiteWorkspacesListMockHandler([workspace]),
    catalog,
    getSiteConnectionsListMockHandler([account]),
    getSiteConnectionsGetMockHandler(account),
    getSiteIntegrationsListMockHandler([]),
    getSiteSetupChecklistGetMockHandler(checklist()),
    getSiteSendingDomainsListMockHandler(page([])),
    http.post(
      getSiteConnectionsCheckUrl(':workspaceId', ':connectionId'),
      inTurn(
        () => HttpResponse.json({ ...available, access: 'unavailable' }),
        () => HttpResponse.json(available),
      ),
    ),
  )
  const { screen } = await renderApp(
    `/workspaces/${workspace.id}/settings/sending-providers/${account.providerId}`,
  )
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Test connection' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Test connection' })
  await expect.element(dialog.getByText('Unavailable')).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect.element(dialog).not.toBeInTheDocument()
  await screen.getByRole('link', { name: account.name }).click()
  await expect
    .element(screen.getByRole('region', { name: 'Access' }).getByText('Available'))
    .toBeVisible()
})

test('does not check again for the Add sender dialog over the page', async () => {
  const checked: string[] = []
  const { screen } = await mount(
    ['integrations:manage'],
    [
      http.post<{ workspaceId: string; connectionId: string }>(
        getSiteConnectionsCheckUrl(':workspaceId', ':connectionId'),
        ({ params }) => {
          checked.push(params.connectionId)
          return HttpResponse.json(available)
        },
      ),
      getSiteIntegrationsListMockHandler([]),
    ],
  )
  await screen
    .getByRole('region', { name: 'Senders' })
    .getByRole('link', { name: 'Add sender' })
    .click()
  await expect.element(screen.getByRole('textbox', { name: 'From address' })).toBeVisible()
  await idle()
  expect(checked).toEqual([account.id])
})

test('says that an account without senders has none and adds a sender on the account', async () => {
  const bodies: unknown[] = []
  const records: ReturnType<typeof sender>[] = []
  const { screen } = await mount(
    ['integrations:manage'],
    [
      getSiteConnectionsCheckMockHandler(available),
      http.get<{ workspaceId: string }>(getSiteIntegrationsListUrl(':workspaceId'), () =>
        HttpResponse.json(records),
      ),
      http.get<{ workspaceId: string; integrationId: string }>(
        getSiteIntegrationsGetUrl(':workspaceId', ':integrationId'),
        () => HttpResponse.json(records[0]),
      ),
      http.post<{ workspaceId: string }, SiteCreateIntegrationInput>(
        getSiteIntegrationsCreateUrl(':workspaceId'),
        async ({ request }) => {
          bodies.push(await request.json())
          const added = { ...sender(3, 'sales@example.com', 'sales@example.com'), isDefault: true }
          records.push(added)
          return HttpResponse.json(added, { status: 201 })
        },
      ),
    ],
  )
  const senders = screen.getByRole('region', { name: 'Senders' })
  await expect.element(senders.getByText('This account has no senders yet.')).toBeVisible()
  await senders.getByRole('link', { name: 'Add sender' }).click()
  await screen.getByRole('textbox', { name: 'From address' }).fill('sales@example.com')
  await screen.getByRole('button', { name: 'Add sender' }).click()
  await expect.element(senders.getByRole('row', { name: /sales@example.com/ })).toBeVisible()
  expect(bodies).toMatchObject([
    {
      config: {
        kind: 'generic',
        providerId: 'smtp',
        channel: 'email',
        connectionId: account.id,
        values: { from: 'sales@example.com' },
      },
    },
  ])
})

test('says why the stored settings cannot be used and asks for a new authorization', async () => {
  const { screen } = await mount([], [getSiteIntegrationsListMockHandler([])], {
    record: { ...account, status: 'settings_unusable', standing: unreadableStanding },
  })
  const alert = screen.getByRole('alert').filter({ hasText: 'Settings cannot be used' })
  await expect.element(alert).toBeVisible()
  await expect
    .element(alert.getByText(/cannot be opened.*Enter the authorization again/))
    .toBeVisible()
})

test('a Member without the permission to manage integrations reads the page and changes nothing', async () => {
  const { screen } = await mount(
    [],
    [
      getSiteIntegrationsListMockHandler([
        { ...sender(1, 'Newsletter', 'news@example.com'), connectionHold: 'provider_refused' },
      ]),
    ],
    { record: { ...account, status: 'provider_refused', standing: refusedStanding } },
  )
  // Why the account is in its state is the status's popover, read by anyone.
  await screen.getByRole('button', { name: 'Access refused' }).click()
  await expect
    .element(screen.getByText('The Provider refused the saved credentials.'))
    .toBeVisible()
  const senders = screen.getByRole('region', { name: 'Senders' })
  await expect.element(senders.getByRole('row', { name: /Newsletter/ })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Check again' })).not.toBeInTheDocument()
  await expect.element(senders.getByRole('link', { name: 'Add sender' })).not.toBeInTheDocument()
  await expect
    .element(senders.getByRole('button', { name: 'More actions' }))
    .not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Account actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Review uses' })).toBeVisible()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit connection' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Pause all uses' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('a Managed Connection offers only the controls the Workspace is granted', async () => {
  const managed = { ...account, managed: true, canSetPause: false, canChangeAuthorization: false }
  const { screen } = await mount(
    ['integrations:manage'],
    [getSiteConnectionsCheckMockHandler(available), getSiteIntegrationsListMockHandler([])],
    { record: managed },
  )
  await expect.element(screen.getByText('Operator-managed')).toBeVisible()
  await screen.getByRole('button', { name: 'Account actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Review uses' })).toBeVisible()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Pause all uses' }))
    .not.toBeInTheDocument()
})

test('a Connection that is not in the Workspace is not found', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsGetUrl(':workspaceId', ':connectionId'),
      () => siteRefusal(404),
    ),
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
    catalog,
    getSiteIntegrationsListMockHandler([]),
  )
  const { screen } = await renderWithRouter(
    <SendingAccountPage />,
    routeMount(Route, {
      workspaceId: workspace.id,
      providerId: 'smtp',
      accountId: testId(77),
    }),
  )
  await expect.element(screen.getByText('404')).toBeVisible()
})

const dns: SendingDomainResource = {
  ...TIMESTAMPS,
  id: testId(40),
  domain: 'example.com',
  dkimSelector: 'dk1',
  dkimRecord: { type: 'TXT', host: 'dk1._domainkey.example.com', value: 'v=DKIM1; p=KEY' },
  dmarcRecord: { type: 'TXT', host: '_dmarc.example.com', value: 'v=DMARC1; p=none' },
  defaultReplyTo: null,
  verified: false,
  verifiedAt: null,
  verificationLostAt: null,
  lastCheckedAt: null,
  dmarcCheckedAt: null,
  dmarcFoundAt: null,
  discardedAt: null,
  envelopes: [],
}
const verifiedDns = { ...dns, verified: true, verifiedAt: TIMESTAMPS.updatedAt }

function readiness(record: SiteIntegrationResource, over: Partial<SiteSetupSender>) {
  return {
    id: record.id,
    name: record.name,
    channel: record.channel,
    status: 'pendingDns' as const,
    routeReady: false,
    routeHold: 'unverified_domain' as const,
    needsPostalAddress: false,
    needsConsent: false,
    transactionalReady: false,
    ...over,
  }
}

function checklist(...senders: SiteSetupSender[]) {
  return { dismissed: false, completedAt: null, senders }
}

const mailgunNotices = {
  adapter: 'mailgun',
  values: {},
  secretsSet: ['signingKey'],
  secretsRetiring: [],
}

const manager: Permission[] = ['integrations:manage', 'sending_domains:manage', 'workspace:update']

test('shows every part of the setup together while DNS is pending, and each can be finished', async () => {
  const news = { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true }
  let stored = news
  let domains: SendingDomainResource[] = []
  let stated = false
  const { screen } = await mount(
    manager,
    [
      getSiteConnectionsCheckMockHandler(available),
      http.get<{ workspaceId: string }>(getSiteIntegrationsListUrl(':workspaceId'), () =>
        HttpResponse.json([stored]),
      ),
      http.get<{ workspaceId: string; integrationId: string }>(
        getSiteIntegrationsGetUrl(':workspaceId', ':integrationId'),
        () => HttpResponse.json(stored),
      ),
      http.put<{ workspaceId: string; integrationId: string }, SiteUpdateIntegrationInput>(
        getSiteIntegrationsUpdateUrl(':workspaceId', ':integrationId'),
        () => {
          stored = { ...news, inbound: mailgunNotices }
          return HttpResponse.json(stored)
        },
      ),
      http.get<{ workspaceId: string }>(getSiteSetupChecklistGetUrl(':workspaceId'), () =>
        HttpResponse.json(checklist(readiness(stored, { needsConsent: !stated }))),
      ),
      http.get<{ workspaceId: string }>(getSiteSendingDomainsListUrl(':workspaceId'), () =>
        HttpResponse.json(page(domains)),
      ),
      http.post<{ workspaceId: string }, CreateSendingDomainInput>(
        getSiteSendingDomainsCreateUrl(':workspaceId'),
        () => {
          domains = [dns]
          return HttpResponse.json(dns, { status: 201 })
        },
      ),
      http.post<{ workspaceId: string; sendingDomainId: string }>(
        getSiteSendingDomainsVerifyUrl(':workspaceId', ':sendingDomainId'),
        () => {
          domains = [{ ...dns, lastCheckedAt: TIMESTAMPS.updatedAt }]
          return HttpResponse.json(domains[0])
        },
      ),
      http.post<{ workspaceId: string }>(
        getSiteWorkspacesCreateConsentStatementUrl(':workspaceId'),
        () => {
          stated = true
          return HttpResponse.json({ statedAt: TIMESTAMPS.createdAt, statedBy: null })
        },
      ),
    ],
    { workspaceFields: { consentStatementRequired: true } },
  )
  const domain = screen.getByRole('region', { name: 'Sending domain example.com' })
  const notices = screen.getByRole('region', { name: 'Delivery notifications of Newsletter' })
  const business = screen.getByRole('region', { name: 'Business details for marketing email' })
  await expect.element(domain.getByText('To do', { exact: true })).toBeVisible()
  await expect.element(notices.getByText('To do', { exact: true })).toBeVisible()
  await expect.element(business.getByText('To do', { exact: true })).toBeVisible()

  await domain.getByRole('button', { name: 'Add sending domain' }).click()
  await expect.element(domain.getByText('dk1._domainkey.example.com')).toBeVisible()
  await domain.getByRole('button', { name: 'Verify now' }).click()
  await expect.element(domain.getByText(/The DKIM record was not found/)).toBeVisible()

  await notices.getByRole('button', { name: 'Change the inbound adapter' }).click()
  await screen.getByRole('combobox', { name: 'Inbound adapter' }).click()
  await screen.getByRole('option', { name: 'mailgun' }).click()
  await screen.getByLabelText(/^Webhook signing key/).fill('key-123')
  await screen.getByRole('dialog').getByRole('button', { name: 'Save', exact: true }).click()
  await expect.element(notices.getByText('Done', { exact: true })).toBeVisible()

  await business.getByRole('button', { name: 'State that the list agreed' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'State', exact: true }).click()
  await expect.element(business.getByText('Done', { exact: true })).toBeVisible()
  await expect.element(domain.getByText('To do', { exact: true })).toBeVisible()
  await expectAccessible()
})

function noticed(record: SiteIntegrationResource) {
  return { ...record, inbound: mailgunNotices }
}

test('a finished section is short, a verified domain is shared, and a part that does not apply is absent', async () => {
  const news = {
    ...noticed(sender(1, 'Newsletter', 'news@example.com')),
    isDefault: true,
    lastDeliveryNoticeAt: '2026-01-03T12:34:00Z',
  }
  const updates = noticed(sender(2, 'Announcements', 'updates@example.com'))
  // Its Provider takes no Inbound adapter and it sends SMS: no domain, but its Callback setup is shown.
  const texts = emailIntegration(testId(3), 'Alerts', {
    channel: 'sms',
    warnings: [],
    inboundAdapters: [],
    config: {
      kind: 'generic',
      providerId: 'twilio',
      connectionId: account.id,
      channel: 'sms',
      values: { from: '+15550100' },
      address: '+15550100',
      callbackSetup: 'manual' as const,
    },
  })
  const requests: string[] = []
  const { screen } = await mount(
    ['integrations:manage', 'sending_domains:manage', 'workspace:update'],
    [
      getSiteConnectionsCheckMockHandler(available),
      getSiteIntegrationsListMockHandler([news, updates, texts]),
      getSiteSetupChecklistGetMockHandler(
        checklist(
          readiness(news, {
            status: 'ready',
            routeReady: true,
            routeHold: null,
            transactionalReady: true,
          }),
          readiness(updates, { status: 'ready', routeReady: true, routeHold: null }),
        ),
      ),
      getSiteSendingDomainsListMockHandler(page([verifiedDns])),
      http.post<{ workspaceId: string; integrationId: string }>(
        getSiteIntegrationsTestSendUrl(':workspaceId', ':integrationId'),
        ({ params }) => {
          requests.push(params.integrationId)
          return HttpResponse.json({
            from: 'news@example.com',
            sender: 'integration',
            captured: false,
          })
        },
      ),
    ],
  )
  const domain = screen.getByRole('region', { name: 'Sending domain example.com' })
  await expect.element(domain.getByText('Done', { exact: true })).toBeVisible()
  await expect
    .element(domain.getByText('example.com is verified. Every sender on it shares it.'))
    .toBeVisible()
  await expect.element(domain.getByRole('button')).not.toBeInTheDocument()
  const notices = screen.getByRole('region', { name: 'Delivery notifications of Newsletter' })
  await expect.element(notices.getByText('Delivery notifications are set up.')).toBeVisible()
  await expect.element(notices.getByText(/^Last delivery notice received.*2026/)).toBeVisible()
  const silent = screen.getByRole('region', { name: 'Delivery notifications of Announcements' })
  await expect.element(silent.getByText('Delivery notifications are set up.')).toBeVisible()
  await expect.element(silent.getByText('No delivery notice has arrived yet')).toBeVisible()
  const callbacks = screen.getByRole('region', { name: 'Delivery notifications of Alerts' })
  await expect.element(callbacks.getByText('Callbacks not configured')).toBeVisible()
  await expect.element(callbacks.getByText(texts.hookUrl)).toBeVisible()
  const business = screen.getByRole('region', { name: 'Business details for marketing email' })
  await expect.element(business.getByText('Done', { exact: true })).toBeVisible()
  const readyNow = screen.getByRole('region', { name: 'Readiness' })
  await expect.element(readyNow.getByText('Ready for marketing email')).toBeVisible()
  await expect.element(readyNow.getByText('Ready for transactional email')).toBeVisible()
  await readyNow.getByRole('button', { name: 'Send a test email from Newsletter' }).click()
  // The outcome of a test send is a toast.
  await expect.element(screen.getByText('Test email sent from news@example.com')).toBeVisible()
  expect(requests).toEqual([news.id])
  await expectAccessible()
})

function smsTexter(setup: CallbackSetup) {
  return emailIntegration(testId(3), 'Texter', {
    channel: 'sms',
    provider: 'vonage',
    warnings: [],
    inboundAdapters: [],
    config: {
      kind: 'generic',
      providerId: 'twilio',
      connectionId: account.id,
      channel: 'sms',
      values: { from: 'Acme' },
      address: 'Acme',
      callbackSetup: setup,
    },
  })
}

async function mountTexter(texter: SiteIntegrationResource) {
  const { screen } = await mount(
    ['integrations:manage'],
    [
      getSiteConnectionsCheckMockHandler(available),
      getSiteIntegrationsListMockHandler([texter]),
      getSiteSetupChecklistGetMockHandler(checklist(readiness(texter, {}))),
    ],
  )
  return screen.getByRole('region', { name: 'Delivery notifications of Texter' })
}

test('an SMS sender whose callbacks could not be set shows the address to paste, whatever its Provider', async () => {
  const texter = smsTexter('manual')
  const section = await mountTexter(texter)
  await expect.element(section.getByText('Callbacks not configured')).toBeVisible()
  await expect.element(section.getByText(/where Vonage posts replies/)).toBeVisible()
  await expect.element(section.getByText(texter.hookUrl)).toBeVisible()
  await expect.element(section.getByText('To do', { exact: true })).toBeVisible()
})

test.each([
  {
    setup: 'registered' as const,
    receivedAt: '2026-01-03T12:34:00Z',
    text: 'Delivery callbacks registered with Vonage',
    notice: /^Last delivery notice received.*2026/,
  },
  {
    setup: 'none' as const,
    receivedAt: null,
    text: 'This sender has no callbacks at Vonage: it receives no replies or delivery reports.',
    notice: 'No delivery notice has arrived yet',
  },
])('an SMS sender of any Provider with callbacks $setup is done: $notice', async (row) => {
  const { setup, receivedAt, text, notice } = row
  const texter = { ...smsTexter(setup), lastDeliveryNoticeAt: receivedAt }
  const section = await mountTexter(texter)
  await expect.element(section.getByText(text)).toBeVisible()
  await expect.element(section.getByText(notice)).toBeVisible()
  await expect.element(section.getByText('Done', { exact: true })).toBeVisible()
  await expect.element(section.getByText('Callbacks not configured')).not.toBeInTheDocument()
  await expect.element(section.getByText(texter.hookUrl)).not.toBeInTheDocument()
})

test('a domain whose verification was lost is to do again, and leaving delivery notifications keeps the warning', async () => {
  const news = sender(1, 'Newsletter', 'news@example.com')
  const lost = { ...verifiedDns, verified: false, verificationLostAt: TIMESTAMPS.updatedAt }
  const { screen } = await mount(
    ['integrations:manage', 'sending_domains:manage'],
    [
      getSiteConnectionsCheckMockHandler(available),
      getSiteIntegrationsListMockHandler([news]),
      getSiteIntegrationsGetMockHandler(news),
      getSiteSetupChecklistGetMockHandler(checklist(readiness(news, {}))),
      getSiteSendingDomainsListMockHandler(page([lost])),
    ],
  )
  const domain = screen.getByRole('region', { name: 'Sending domain example.com' })
  await expect.element(domain.getByText('To do', { exact: true })).toBeVisible()
  await expect.element(domain.getByText('Verification lost')).toBeVisible()
  await expect.element(domain.getByText('dk1._domainkey.example.com')).toBeVisible()
  const notices = screen.getByRole('region', { name: 'Delivery notifications of Newsletter' })
  await notices.getByRole('button', { name: 'Skip delivery notifications' }).click()
  await expect.element(notices.getByText('Bounces and complaints are not configured')).toBeVisible()
  await expect
    .element(notices.getByRole('button', { name: 'Set up delivery notifications' }))
    .toBeVisible()
})

test('a sender whose Provider also posts to the account’s own address shows both setups', async () => {
  const base = smsTexter('registered')
  const texter = {
    ...base,
    config: {
      ...base.config,
      accountCallback: {
        setup: 'manual' as const,
        url: 'https://app.test/hooks/connections/omk_one',
        verifyToken: 'account-verify-token',
      },
    },
  }
  const section = await mountTexter(texter)
  await expect.element(section.getByText('Number callback address')).toBeVisible()
  await expect.element(section.getByText('App callback address', { exact: true })).toBeVisible()
  await expect.element(section.getByText('App callback address not configured')).toBeVisible()
  await expect
    .element(section.getByText('https://app.test/hooks/connections/omk_one'))
    .toBeVisible()
  await expect.element(section.getByText('account-verify-token')).toBeVisible()
  await expect.element(section.getByText('To do', { exact: true })).toBeVisible()
})

test('the postal address and the Consent statement are asked for marketing email only', async () => {
  const alerts = emailIntegration(testId(3), 'Alerts', {
    channel: 'sms',
    warnings: [],
    inboundAdapters: [],
    config: {
      kind: 'generic',
      providerId: 'twilio',
      connectionId: account.id,
      channel: 'sms',
      values: { from: '+15550100' },
      address: '+15550100',
      callbackSetup: 'registered' as const,
    },
  })
  const { screen } = await mount(
    ['integrations:manage'],
    [
      getSiteConnectionsCheckMockHandler(available),
      getSiteIntegrationsListMockHandler([alerts]),
      getSiteSetupChecklistGetMockHandler(
        checklist(readiness(alerts, { needsPostalAddress: true, needsConsent: true })),
      ),
    ],
  )
  await expect.element(screen.getByRole('region', { name: 'Senders' })).toBeVisible()
  await expect
    .element(screen.getByRole('region', { name: 'Business details for marketing email' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('region', { name: 'Readiness' })).not.toBeInTheDocument()
})

test('a Member without the permission to manage Sending domains or the Workspace is told whom to ask', async () => {
  const news = noticed(sender(1, 'Newsletter', 'news@example.com'))
  const { screen } = await mount(
    ['integrations:manage'],
    [
      getSiteConnectionsCheckMockHandler(available),
      getSiteIntegrationsListMockHandler([news]),
      getSiteSetupChecklistGetMockHandler(
        checklist(readiness(news, { needsPostalAddress: true, needsConsent: true })),
      ),
      getSiteSendingDomainsListMockHandler(page([dns])),
    ],
    { workspaceFields: { postalAddress: null, consentStatementRequired: true } },
  )
  const domain = screen.getByRole('region', { name: 'Sending domain example.com' })
  await expect
    .element(domain.getByText('Ask a Workspace admin to add or verify this sending domain'))
    .toBeVisible()
  await expect.element(domain.getByRole('button', { name: 'Verify now' })).not.toBeInTheDocument()
  const business = screen.getByRole('region', { name: 'Business details for marketing email' })
  await expect
    .element(business.getByText('Ask an Owner or Admin to add the Workspace’s postal address.'))
    .toBeVisible()
  await expect
    .element(business.getByText('Only an owner or admin of this workspace can state it.'))
    .toBeVisible()
  await expectAccessible()
})

// A read that succeeds with no quota is a Provider that does not tell it: no permission advice, and
// the limit is the one set by hand.
test('says the Provider does not report its quota and asks for the limit by hand', async () => {
  const untold: ConnectionResource = {
    ...account,
    standing: standing({ quotaCheckedAt: '2026-02-01T00:00:00Z', quotaNotReported: true }),
  }
  const { screen } = await mount(
    ['integrations:manage'],
    [getSiteConnectionsCheckMockHandler(available), getSiteIntegrationsListMockHandler([])],
    { record: untold },
  )

  await expect
    .element(
      screen.getByText('The provider does not report its quota. Set the limit by hand.', {
        exact: true,
      }),
    )
    .toBeVisible()
  await expect.element(screen.getByText('Quota unread')).not.toBeInTheDocument()
})

const unread: ConnectionResource = {
  ...account,
  standing: standing({
    quotaCheckedAt: '2026-02-01T00:00:00Z',
    quotaUnavailableSince: '2026-02-01T00:00:00Z',
    warnings: ['providerQuotaUnavailable'],
  }),
}

// What to grant is the Provider's word, from its manifest: the app knows no permission of its own.
test('names the permission the Provider needs for an unread quota', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [
      getSiteConnectionsCatalogMockHandler([
        siteProvider({ providerId: 'smtp', sendQuotaPermission: 'read-quota' }),
      ]),
      getSiteConnectionsCheckMockHandler(available),
      getSiteIntegrationsListMockHandler([]),
    ],
    { record: unread },
  )

  await expect.element(screen.getByText('Quota unread')).toBeVisible()
  await expect.element(screen.getByText(/read-quota/)).toBeVisible()
})

test('advises on an unread quota without a permission when the Provider names none', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [getSiteConnectionsCheckMockHandler(available), getSiteIntegrationsListMockHandler([])],
    { record: unread },
  )

  await expect.element(screen.getByText(/credentials may read the quota/)).toBeVisible()
  await expect.element(screen.getByText(/permission/)).not.toBeInTheDocument()
})

// The Provider limit is the Connection's (ADR 0327): its page shows the limit in force beside what
// the provider reports, and who manages integrations sets it there.
test('shows the Provider limit of the account and sets it', async () => {
  const saved: unknown[] = []
  const limited: ConnectionResource = {
    ...account,
    maxPerSecond: 5,
    providerLimit: {
      perSecond: { limit: 5, source: 'manual' },
      perDay: { limit: 50000, source: 'provider' },
      sentLast24h: 12,
      warnings: [],
    },
    standing: standing({ reportedMaxPerSecond: 14, reportedMaxPerDay: 50000 }),
  }
  const { screen } = await mount(
    ['integrations:manage'],
    [
      getSiteConnectionsCheckMockHandler(available),
      getSiteIntegrationsListMockHandler([]),
      http.put<{ workspaceId: string; connectionId: string }, SiteUpdateConnectionInput>(
        getSiteConnectionsUpdateUrl(':workspaceId', ':connectionId'),
        recording(saved, limited),
      ),
    ],
    { record: limited },
  )

  await expect.element(screen.getByText('Per second: 5')).toBeVisible()
  await expect.element(screen.getByText('Per 24 h: 50,000')).toBeVisible()
  await expect
    .element(screen.getByText('The provider reports: 14 per second, 50,000 per 24 h'))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Provider limit' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Provider limit' })
  await dialog.getByRole('textbox', { name: 'Max per second' }).fill('')
  await dialog.getByRole('button', { name: 'Save limits' }).click()
  await expect
    .poll(() => saved)
    .toEqual([
      expect.objectContaining({ name: 'Marketing relay', maxPerSecond: null, maxPerDay: null }),
    ])
})

test('a Member without the permission to manage integrations reads the Provider limit only', async () => {
  const { screen } = await mount([], [getSiteIntegrationsListMockHandler([])])

  await expect.element(screen.getByText('Per second: Unlimited')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Provider limit' }))
    .not.toBeInTheDocument()
})
