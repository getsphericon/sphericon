import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  ConnectionCheck,
  ConnectionResource,
  Permission,
  SendingDomainResource,
  SiteIntegrationResource,
  SiteSetupSender,
  SiteUpdateConnectionInput,
  SiteUpdateIntegrationInput,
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
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import {
  getSiteIntegrationsGetUrl,
  getSiteIntegrationsListUrl,
  getSiteIntegrationsUpdateUrl,
  getSiteIntegrationsDeleteUrl,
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
import { Route as providerRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { answerOf, inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  ALL_SETUP_STEPS,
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
import { routeMount, routePath } from '../../../test/routeMount.ts'
import { connection, refusedStanding } from '../../../test/sendingProviders.ts'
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
          access.set(params.connectionId, authorization?.secrets?.token)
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
    routePath(providerRoute, { workspaceId: workspace.id, providerId: account.providerId }),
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
