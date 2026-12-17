import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsCreate,
  handleSiteConnectionsDependencies,
  handleSiteConnectionsList,
  handleSiteIntegrationsCreate,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsUpdate,
  handleSiteIntegrationsTestSend,
  handleSiteIntegrationsList,
  handleSiteSendingDomainsCreate,
  handleSiteSendingDomainsList,
  handleSiteSetupChecklistGet,
  handleSiteSendingDomainsVerify,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  ConnectionResource,
  SendingDomainResource,
  SiteIntegrationResource,
  SiteSetupSenderStatus,
} from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { answerOf } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailIntegration,
  page,
  testId,
  TIMESTAMPS,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { SendingProvidersPage } from './sending-providers.tsx'

const account: ConnectionResource = {
  id: testId(10),
  name: 'Marketing relay',
  providerId: 'smtp',
  settingsVersion: 1,
  paused: false,
  managed: false,
  canChangeAuthorization: true,
  canSetPause: true,
  canDelete: true,
  orderSubscriptionState: 'inactive',
}
const unused = { ...account, id: testId(11), name: 'Backup relay', paused: true }

function sender(id: number, name: string, from: string) {
  return emailIntegration(testId(id), name, {
    config: { kind: 'connectedSmtp', connectionId: account.id, from, fromName: '' },
  })
}

const catalog = handleSiteConnectionsCatalog({
  body: [
    {
      providerId: 'smtp',
      displayName: 'SMTP',
      description: '',
      documentationUrl: '',
      maturity: '',
      categories: ['email'],
      capabilities: ['emailSend'],
      setup: 'smtp',
      accountSchema: JSON.stringify({
        type: 'object',
        required: ['host'],
        properties: { host: { type: 'string', title: 'Server host' } },
      }),
      smsSendSchema: '',
      logoHash: '',
    },
  ],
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

function checklist(
  senders: SiteIntegrationResource[],
  status: Exclude<SiteSetupSenderStatus, 'unavailable'>,
) {
  return {
    dismissed: false,
    completedAt: null,
    senders: senders.map(({ id, name, channel, isDefault }) => ({
      id,
      name,
      channel,
      status,
      transactionalReady: isDefault && status !== 'pendingDns',
      routeReady: status !== 'pendingDns',
      routeHold: status === 'pendingDns' ? ('unverified_domain' as const) : null,
      needsPostalAddress: status === 'missingBusinessDetails',
      needsConsent: status === 'missingBusinessDetails',
    })),
  }
}

function checklistFromDNS(
  senders: SiteIntegrationResource[],
  domain: SendingDomainResource | undefined,
) {
  return checklist(senders, domain?.verified ? 'ready' : 'pendingDns')
}

test('groups senders and shows an unused sending account', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account, unused] }),
    handleSiteIntegrationsList({
      body: [
        { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true },
        sender(2, 'Announcements', 'updates@example.com'),
      ],
    }),
    handleSiteSetupChecklistGet({ body: checklist([], 'ready') }),
    handleSiteSendingDomainsList({ body: page([verifiedDns]) }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const marketing = screen.getByRole('region', { name: 'Marketing relay' })
  const newsletter = marketing.getByRole('row', { name: /Newsletter/ })
  await expect.element(newsletter.getByText('news@example.com')).toBeVisible()
  await expect.element(newsletter.getByText('Email')).toBeVisible()
  await expect.element(newsletter.getByText('Default')).toBeVisible()
  await expect
    .element(newsletter.getByRole('button', { name: 'Bounces and complaints are not configured' }))
    .toBeVisible()
  await expect.element(marketing.getByRole('row', { name: /Announcements/ })).toBeVisible()
  const backup = screen.getByRole('region', { name: 'Backup relay' })
  await expect.element(backup.getByText('No senders use this connection.')).toBeVisible()
  await expect.element(backup.getByText('Paused')).toBeVisible()
  expect(
    linkTarget(marketing.getByRole('link', { name: 'Marketing relay' }).element()),
  ).toMatchObject({
    path: `/workspaces/${workspace.id}/settings/sending-providers/accounts/${account.id}`,
  })
  await expectAccessible()
})

test('resumes DNS verification, skips feedback and then repairs it from the sender', async () => {
  const workspace = workspacePayload({
    permissions: ['integrations:manage', 'sending_domains:manage'],
  })
  const backup = { ...unused, paused: false }
  const first = { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true }
  const added = emailIntegration(testId(2), 'sales@example.com', {
    config: {
      kind: 'connectedSmtp',
      connectionId: backup.id,
      from: 'sales@example.com',
      fromName: '',
    },
  })
  const records = [first]
  const requests: unknown[] = []
  let stored = added
  let domains: SendingDomainResource[] = []
  let checkedDomain = { ...dns, lastCheckedAt: TIMESTAMPS.updatedAt }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account, backup] }),
    handleSiteIntegrationsList(() => HttpResponse.json(records)),
    handleSiteIntegrationsCreate(async ({ request }) => {
      requests.push(await request.json())
      records.push(added)
      return HttpResponse.json(added, { status: 201 })
    }),
    handleSiteIntegrationsGet(() => HttpResponse.json(stored)),
    handleSiteIntegrationsUpdate(async ({ request }) => {
      expect(await request.json()).toMatchObject({
        inbound: { adapter: 'postmark', user: 'notices', secret: 'provider-password' },
      })
      stored = {
        ...added,
        inbound: {
          adapter: 'postmark',
          user: 'notices',
          secret: '',
          secretsSet: ['secret'],
          secretsRetiring: [],
        },
      }
      records[1] = stored
      return HttpResponse.json(stored)
    }),
    handleSiteIntegrationsTestSend(({ params }) => {
      expect(params).toMatchObject({ workspaceId: workspace.id, id: added.id })
      return HttpResponse.json({
        from: 'sales@example.com',
        sender: 'integration',
        captured: false,
      })
    }),
    handleSiteSetupChecklistGet(() => HttpResponse.json(checklistFromDNS(records, domains[0]))),
    handleSiteSendingDomainsList(() => HttpResponse.json(page(domains))),
    handleSiteSendingDomainsCreate(async ({ request }) => {
      expect(await request.json()).toMatchObject({ domain: 'example.com' })
      domains = [dns]
      return HttpResponse.json(dns, { status: 201 })
    }),
    handleSiteSendingDomainsVerify(() => {
      domains = [checkedDomain]
      return HttpResponse.json(checkedDomain)
    }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const group = screen.getByRole('region', { name: 'Backup relay' })
  await group.getByRole('button', { name: 'Add sender' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add sender to Backup relay' })
  await dialog.getByRole('textbox', { name: 'From address' }).fill('sales@example.com')
  await dialog.getByRole('button', { name: 'Add sender' }).click()
  await expect.element(dialog.getByText('example.com', { exact: true })).toBeVisible()
  await dialog.getByRole('button', { name: 'Add sending domain' }).click()
  await expect.element(dialog.getByText('dk1._domainkey.example.com')).toBeVisible()
  await expect.element(dialog.getByText('Pending', { exact: true })).toBeVisible()
  await expect
    .element(dialog.getByRole('button', { name: 'Send me a test email' }))
    .not.toBeInTheDocument()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Verify now' }).click()
  await expect.element(dialog.getByText(/The DKIM record was not found/)).toBeVisible()
  await dialog.getByRole('button', { name: 'Finish later' }).click()

  const row = group.getByRole('row', { name: /sales@example.com/ })
  await row.getByRole('button', { name: 'Continue setup' }).click()
  const resumed = screen.getByRole('dialog', { name: 'Continue setup' })
  await expect.element(resumed.getByText('sales@example.com', { exact: true })).toBeVisible()
  await expect.element(resumed.getByText('dk1._domainkey.example.com')).toBeVisible()
  checkedDomain = { ...verifiedDns, lastCheckedAt: TIMESTAMPS.updatedAt }
  await resumed.getByRole('button', { name: 'Verify now' }).click()
  await expect.element(resumed.getByText('Verified', { exact: true })).toBeVisible()
  await expect.element(resumed.getByText(added.hookUrl)).toBeVisible()
  await expect.element(resumed.getByText('No delivery notice has arrived yet')).toBeVisible()
  await resumed.getByRole('button', { name: 'Skip delivery notifications' }).click()
  await expect.element(resumed.getByText('Ready for marketing email')).toBeVisible()
  await expect.element(resumed.getByText('Bounces and complaints are not configured')).toBeVisible()
  await resumed.getByRole('button', { name: 'Send me a test email' }).click()
  await expect.element(resumed.getByText('Test email sent from sales@example.com')).toBeVisible()
  await resumed.getByRole('button', { name: 'Finish', exact: true }).click()
  await expect.element(row.getByText('Bounces and complaints are not configured')).toBeVisible()
  await row.getByRole('button', { name: 'Test sender' }).click()
  const testSender = screen.getByRole('dialog', { name: 'Test sender' })
  await expect
    .element(testSender.getByRole('button', { name: 'Send me a test email' }))
    .toBeVisible()
  await testSender.getByRole('button', { name: 'Finish', exact: true }).click()

  const repair = row.getByRole('button', { name: 'Set up delivery notifications' })
  await repair.click()
  const feedback = screen.getByRole('dialog', { name: /Inbound callbacks/ })
  await feedback.getByRole('combobox', { name: 'Inbound adapter' }).click()
  await screen.getByRole('option', { name: 'Postmark' }).click()
  await expect.element(feedback.getByText(/message stream’s webhook/)).toBeVisible()
  await feedback.getByLabelText(/^Basic auth user name/).fill('notices')
  await feedback.getByLabelText(/^Basic auth password/).fill('provider-password')
  await feedback.getByRole('button', { name: 'Save', exact: true }).click()
  await expect.element(repair).not.toBeInTheDocument()
  expect(requests).toMatchObject([
    {
      config: { kind: 'connectedSmtp', connectionId: backup.id, from: 'sales@example.com' },
    },
  ])
})

test('reuses the verified domain for another sender and reopens DNS if verification is lost', async () => {
  const workspace = workspacePayload({
    permissions: ['integrations:manage', 'sending_domains:manage'],
  })
  const first = sender(1, 'Newsletter', 'news@example.com')
  const second = emailIntegration(testId(2), 'Announcements', {
    ...sender(2, 'Announcements', 'updates@example.com'),
    inbound: {
      adapter: 'mailgun',
      signingKey: '',
      secretsSet: ['signingKey'],
      secretsRetiring: [],
    },
  })
  const senders = [first]
  let record = verifiedDns
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account] }),
    handleSiteIntegrationsList(() => HttpResponse.json(senders)),
    handleSiteIntegrationsCreate(() => {
      senders.push(second)
      return HttpResponse.json(second, { status: 201 })
    }),
    handleSiteSetupChecklistGet(() => HttpResponse.json(checklistFromDNS(senders, record))),
    handleSiteSendingDomainsList(() => HttpResponse.json(page([record]))),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const group = screen.getByRole('region', { name: account.name })
  await group.getByRole('button', { name: 'Add sender' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('textbox', { name: 'From address' }).fill('updates@example.com')
  await dialog.getByRole('button', { name: 'Add sender' }).click()
  await expect.element(dialog.getByText('Verified', { exact: true })).toBeVisible()
  await expect
    .element(dialog.getByRole('button', { name: 'Add sending domain' }))
    .not.toBeInTheDocument()
  await expect.element(dialog.getByRole('button', { name: 'Verify now' })).not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Finish' }).click()

  record = { ...verifiedDns, verified: false, verificationLostAt: TIMESTAMPS.updatedAt }
  await screen.unmount()
  const reopened = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const row = reopened.screen.getByRole('row', { name: /Announcements/ })
  await row.getByRole('button', { name: 'Continue setup' }).click()
  const resumed = reopened.screen.getByRole('dialog', { name: 'Continue setup' })
  await expect.element(resumed.getByText('Verification lost')).toBeVisible()
  await expect.element(resumed.getByText('dk1._domainkey.example.com')).toBeVisible()
})

test('a read-only Member can see channel settings and an empty account list', async () => {
  const workspace = workspacePayload({ permissions: [], requireConfirmedOptIn: true })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteIntegrationsList({ body: [] }),
    catalog,
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await expect.element(screen.getByText('No providers connected yet')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Add integration' }))
    .not.toBeInTheDocument()
  await screen.getByRole('tab', { name: 'Channel settings' }).click()
  await expect.element(screen.getByRole('heading', { name: 'Confirmed opt-in' })).toBeVisible()
  await expectAccessible()
})

test('reviews dependencies before removing an account with senders', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const newsletter = { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account] }),
    handleSiteConnectionsDependencies({
      body: { senders: [{ id: newsletter.id, name: newsletter.name }], orderSubscription: false },
    }),
    handleSiteIntegrationsList({ body: [newsletter] }),
    handleSiteSetupChecklistGet({ body: checklist([], 'ready') }),
    handleSiteSendingDomainsList({ body: page([verifiedDns]) }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const group = screen.getByRole('region', { name: 'Marketing relay' })
  await group.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(dialog.getByText('Newsletter')).toBeVisible()
  await expect
    .element(dialog.getByRole('button', { name: 'Delete connection' }))
    .not.toBeInTheDocument()
})

test('connects SMTP and resumes the saved account after cancelling sender setup', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const connections: ConnectionResource[] = []
  const senders: ReturnType<typeof sender>[] = []
  const added = {
    ...sender(1, 'News', 'news@example.com'),
    isDefault: true,
    config: {
      kind: 'connectedSmtp' as const,
      connectionId: account.id,
      from: 'news@example.com',
      fromName: 'News',
    },
  }
  const authorizationAnswers = new Map([
    [
      'wrong.example.com',
      () =>
        problem(400, {
          detail: 'The provider refused these credentials.',
          errors: { authorization: 'The provider refused these credentials.' },
        }),
    ],
    [
      'relay.example.com',
      () => {
        connections.push(account)
        return HttpResponse.json(account, { status: 201 })
      },
    ],
  ])
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList(() => HttpResponse.json(connections)),
    handleSiteConnectionsCreate(async ({ request }) => {
      const body = await request.json()
      return answerOf(authorizationAnswers, body.authorization.host ?? '')()
    }),
    handleSiteIntegrationsList(() => HttpResponse.json(senders)),
    handleSiteIntegrationsCreate(() => {
      senders.push(added)
      return HttpResponse.json(added, { status: 201 })
    }),
    handleSiteSetupChecklistGet({ body: checklist([], 'pendingDns') }),
    handleSiteSendingDomainsList({ body: page([]) }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'Add integration' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('button', { name: 'SMTP' }).click()
  await dialog.getByRole('textbox', { name: 'Name', exact: true }).fill(account.name)
  const host = dialog.getByRole('textbox', { name: 'Server host' })
  await host.fill('wrong.example.com')
  await dialog.getByRole('button', { name: 'Add connection' }).click()
  await expect.element(screen.getByText('The provider refused these credentials.')).toBeVisible()
  await expect.element(host).toHaveValue('wrong.example.com')
  await expect
    .element(dialog.getByRole('textbox', { name: 'Name', exact: true }))
    .toHaveValue(account.name)
  await host.fill('relay.example.com')
  await dialog.getByRole('button', { name: 'Add connection' }).click()
  await expect.element(dialog.getByRole('textbox', { name: 'From address' })).toBeVisible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()

  const saved = screen.getByRole('region', { name: account.name })
  await saved.getByRole('button', { name: 'Add sender' }).click()
  await dialog.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await dialog.getByRole('textbox', { name: 'From name' }).fill('News')
  await dialog.getByRole('button', { name: 'Add sender' }).click()
  await dialog.getByRole('button', { name: 'Finish later' }).click()
  await expect.element(saved.getByRole('row', { name: /News/ }).getByText('Default')).toBeVisible()
})

test('reuses an existing Telegram account for a sender from the provider picker', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const bot = { ...account, providerId: 'telegram', name: 'News bot account' }
  const added = emailIntegration(testId(1), 'News bot', {
    channel: 'telegram',
    provider: 'telegram',
    isDefault: true,
    config: {
      kind: 'connectedTelegram',
      connectionId: bot.id,
      botId: 7000000001,
      username: 'news_bot',
    },
  })
  const senders: ReturnType<typeof sender>[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [bot] }),
    handleSiteConnectionsCatalog({
      body: [
        {
          providerId: 'telegram',
          displayName: 'Telegram Bot',
          description: '',
          documentationUrl: '',
          maturity: '',
          categories: ['messaging'],
          capabilities: ['telegramBot'],
          setup: 'telegram',
          accountSchema: '',
          smsSendSchema: '',
          logoHash: '',
        },
      ],
    }),
    handleSiteIntegrationsList(() => HttpResponse.json(senders)),
    handleSiteIntegrationsCreate(async ({ request }) => {
      const body = await request.json()
      expect(body.config).toMatchObject({ kind: 'connectedTelegram', connectionId: bot.id })
      senders.push(added)
      return HttpResponse.json(added, { status: 201 })
    }),
    handleSiteAuditList(() => problem(402)),
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'Add integration' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('tab', { name: 'Messengers' }).click()
  await dialog.getByRole('button', { name: 'Telegram Bot' }).click()
  await dialog.getByRole('button', { name: bot.name }).click()
  await dialog.getByRole('button', { name: 'Add sender' }).click()
  const group = screen.getByRole('region', { name: bot.name })
  const row = group.getByRole('row', { name: /News bot/ })
  await expect.element(row.getByText('Telegram')).toBeVisible()
  await expect.element(row.getByText('Default')).toBeVisible()
})

test('resumes a saved account and sender after both save responses are lost', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const connections: ConnectionResource[] = []
  const senders: ReturnType<typeof sender>[] = []
  const savedSender = {
    ...sender(1, 'News', 'news@example.com'),
    isDefault: true,
    config: {
      kind: 'connectedSmtp' as const,
      connectionId: account.id,
      from: 'news@example.com',
      fromName: 'News',
    },
  }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList(() => HttpResponse.json(connections)),
    handleSiteConnectionsCreate(
      () => {
        connections.push(account)
        return HttpResponse.error()
      },
      { once: true },
    ),
    handleSiteIntegrationsList(() => HttpResponse.json(senders)),
    handleSiteIntegrationsCreate(
      () => {
        senders.push(savedSender)
        return HttpResponse.error()
      },
      { once: true },
    ),
    handleSiteSetupChecklistGet({ body: checklist([], 'pendingDns') }),
    handleSiteSendingDomainsList({ body: page([]) }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'Add integration' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('button', { name: 'SMTP' }).click()
  await dialog.getByRole('textbox', { name: 'Name', exact: true }).fill(account.name)
  await dialog.getByRole('textbox', { name: 'Server host' }).fill('relay.example.com')
  await dialog.getByRole('button', { name: 'Add connection' }).click()
  await dialog.getByRole('button', { name: account.name }).click()
  await dialog.getByRole('textbox', { name: 'From address' }).fill('news@example.com')
  await dialog.getByRole('textbox', { name: 'From name' }).fill('News')
  await dialog.getByRole('button', { name: 'Add sender' }).click()
  await dialog.getByRole('button', { name: /news@example.com/ }).click()
  await dialog.getByRole('button', { name: 'Finish later' }).click()
  await expect.element(screen.getByRole('row', { name: /News/ })).toBeVisible()
})

test('asks for business details for marketing from the sender account and skips them for Transactional email', async () => {
  const workspace = workspacePayload({
    permissions: ['integrations:manage'],
    postalAddress: null,
    consentStatementRequired: true,
  })
  const configured = { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account] }),
    handleSiteIntegrationsList({ body: [configured] }),
    handleSiteSendingDomainsList({ body: page([verifiedDns]) }),
    handleSiteSetupChecklistGet({ body: checklist([configured], 'missingBusinessDetails') }),
    handleSiteIntegrationsGet({ body: configured }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const row = screen.getByRole('row', { name: /Newsletter/ })
  await row.getByRole('button', { name: 'Continue setup' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Continue setup' })
  await dialog.getByRole('button', { name: 'Skip delivery notifications' }).click()
  await expect
    .element(dialog.getByText('Ask an Owner or Admin to add the Workspace’s postal address.'))
    .toBeVisible()
  await expect.element(dialog.getByRole('heading', { name: 'Consent statement' })).toBeVisible()
  await expect
    .element(dialog.getByRole('button', { name: 'Send me a test email' }))
    .not.toBeInTheDocument()
  await dialog.getByText('Transactional email', { exact: true }).click()
  await expect.element(dialog.getByText('Ready for transactional email')).toBeVisible()
  await expect.element(dialog.getByRole('button', { name: 'Send me a test email' })).toBeVisible()
  await expect
    .element(dialog.getByRole('heading', { name: 'Consent statement' }))
    .not.toBeInTheDocument()
})

test('offers a route test for an Amazon SES sender without a custom endpoint', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const connection = { ...account, name: 'Amazon SES account', providerId: 'ses' }
  const configured = emailIntegration(testId(1), 'Amazon SES sender', {
    provider: 'ses',
    config: {
      kind: 'connectedSes',
      connectionId: connection.id,
      from: 'news@example.com',
      fromName: '',
      configurationSet: 'missing-configuration-set',
      configurationSetMissing: true,
      compatible: false,
    },
  })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [connection] }),
    handleSiteIntegrationsList({ body: [configured] }),
    handleSiteSetupChecklistGet({ body: checklist([configured], 'ready') }),
    handleSiteSendingDomainsList({ body: page([verifiedDns]) }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )

  const row = screen.getByRole('row', { name: /Amazon SES sender/ })
  await expect.element(row.getByRole('button', { name: 'Test sender' })).toBeVisible()
})
