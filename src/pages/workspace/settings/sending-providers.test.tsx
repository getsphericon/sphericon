import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsCheck,
  handleSiteConnectionsDependencies,
  handleSiteConnectionsList,
  handleSiteConnectionsGet,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsUpdate,
  handleSiteIntegrationsTestSend,
  handleSiteIntegrationsList,
  handleSiteSendingDomainsList,
  handleSiteSetupChecklistGet,
  handleSiteSendingSetupRepair,
  handleSiteSendingSetupRepairStatus,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  ConnectionResource,
  SendingDomainResource,
  SiteIntegrationResource,
  SiteSetupSenderStatus,
} from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { Route as repairRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId_/senders/repair.tsx'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId.tsx'
import { Route as noticesRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/delivery-notifications.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailIntegration,
  page,
  testId,
  TIMESTAMPS,
  workspace as workspacePayload,
  siteProvider,
} from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { DeliveryNotificationsPage } from './delivery-notifications.tsx'
import { RepairSendingAccountSenderPage } from './new-sending-account-sender.tsx'
import { SendingAccountPage } from './sending-account.tsx'
import { SendingProvidersPage } from './sending-providers.tsx'
import { SendingSenderPage } from './sending-sender.tsx'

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
    siteProvider({
      providerId: 'smtp',
      displayName: 'SMTP',
      description: '',
      documentationUrl: '',
      categories: ['email'],
      capabilities: ['emailSend'],
      setup: 'smtp',
      accountSchema: JSON.stringify({
        type: 'object',
        required: ['host'],
        properties: { host: { type: 'string', title: 'Server host' } },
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
    }),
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
  const senderLink = newsletter.getByRole('link', { name: 'Newsletter' })
  await expect
    .poll(() => linkTarget(senderLink.element()))
    .toEqual({
      path: `/workspaces/${workspace.id}/settings/sending-providers/senders/${testId(1)}`,
      search: {},
    })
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

test('adds a sender on its own page, resumes DNS on the account page and repairs feedback from the sender', async () => {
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
  const records = [first, added]
  let stored = added
  const domains = [dns]
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account, backup] }),
    handleSiteIntegrationsList(() => HttpResponse.json(records)),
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
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen, router } = await renderWithRouter(<SendingProvidersPage />, {
    ...routeMount(Route, { workspaceId: workspace.id }),
    destinations: [{ route: noticesRoute, ui: <DeliveryNotificationsPage /> }],
  })
  const group = screen.getByRole('region', { name: 'Backup relay' })
  await expect
    .poll(() => linkTarget(group.getByRole('link', { name: 'Add sender' }).element()))
    .toMatchObject({
      path: `/workspaces/${workspace.id}/settings/sending-providers/accounts/${backup.id}/senders/new`,
      search: {},
    })
  await expectAccessible()

  const row = group.getByRole('row', { name: /sales@example.com/ })
  await expect
    .poll(() => linkTarget(row.getByRole('link', { name: 'Continue setup' }).element()))
    .toMatchObject({
      path: `/workspaces/${workspace.id}/settings/sending-providers/accounts/${backup.id}`,
    })
  await expect.element(row.getByText('Bounces and complaints are not configured')).toBeVisible()

  const repair = row.getByRole('link', { name: 'Set up delivery notifications' })
  await repair.click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      `/workspaces/${workspace.id}/settings/sending-providers/senders/${added.id}/delivery-notifications`,
    )
  router.history.back()
  await expect.element(repair).toBeVisible()
  await repair.click()
  await screen.getByRole('link', { name: 'Close', exact: true }).click()
  await expect.element(repair).toBeVisible()
  await repair.click()
  await expect.element(screen.getByRole('heading', { name: /Inbound callbacks/ })).toBeVisible()
  const feedback = screen
  await feedback.getByRole('combobox', { name: 'Inbound adapter' }).click()
  await screen.getByRole('option', { name: 'Postmark' }).click()
  await expect.element(feedback.getByText(/message stream’s webhook/)).toBeVisible()
  await feedback.getByLabelText(/^Basic auth user name/).fill('notices')
  await feedback.getByLabelText(/^Basic auth password/).fill('provider-password')
  await feedback.getByRole('button', { name: 'Save', exact: true }).click()
  await expect.element(row).toBeVisible()
  await expect.element(repair).not.toBeInTheDocument()
})

test('a sender whose domain lost its verification has Continue setup to its account page', async () => {
  const workspace = workspacePayload({
    permissions: ['integrations:manage', 'sending_domains:manage'],
  })
  const announcements = emailIntegration(testId(2), 'Announcements', {
    ...sender(2, 'Announcements', 'updates@example.com'),
  })
  const record = { ...verifiedDns, verified: false, verificationLostAt: TIMESTAMPS.updatedAt }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account] }),
    handleSiteIntegrationsList({
      body: [sender(1, 'Newsletter', 'news@example.com'), announcements],
    }),
    handleSiteSetupChecklistGet(() => HttpResponse.json(checklistFromDNS([announcements], record))),
    handleSiteSendingDomainsList(() => HttpResponse.json(page([record]))),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const row = screen.getByRole('row', { name: /Announcements/ })
  await expect
    .poll(() => linkTarget(row.getByRole('link', { name: 'Continue setup' }).element()))
    .toMatchObject({
      path: `/workspaces/${workspace.id}/settings/sending-providers/accounts/${account.id}`,
    })
})

test('a read-only Member can see an empty account list', async () => {
  const workspace = workspacePayload({ permissions: [] })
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
  await expectAccessible()
})

test('reviews dependencies before removing an account with senders', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const newsletter = { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account] }),
    handleSiteConnectionsDependencies({
      body: {
        senders: [{ id: newsletter.id, name: newsletter.name }],
        orderSubscription: false,
        deleteBlockedBy: 'senders',
      },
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

test('the picker only picks: a Provider is a link to its page, and one Channel shows alone', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await screen.getByRole('button', { name: 'Add integration' }).click()
  const dialog = screen.getByRole('dialog')
  const smtp = dialog.getByRole('link', { name: /^SMTP/ })
  await expect.element(smtp).toBeVisible()
  expect(linkTarget(smtp.element())).toEqual({
    path: `/workspaces/${workspace.id}/settings/sending-providers/connect/smtp`,
    search: {},
  })
  await expect.element(dialog.getByRole('link', { name: /^Test inbox/ })).toBeVisible()
})

test('opened for one Channel, the picker shows that Channel alone', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    withSearch(routeMount(Route, { workspaceId: workspace.id }), { setup: 'email' }),
  )
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByRole('heading', { name: 'Email' })).toBeVisible()
  await expect.element(dialog.getByRole('tab')).not.toBeInTheDocument()
  await expect.element(dialog.getByRole('link', { name: /^Test inbox/ })).not.toBeInTheDocument()
})

test('offers a test send only on the email account when a bot is ready too', async () => {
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
      compatible: false,
    },
  })
  const bot = { ...account, id: testId(12), name: 'Study club', providerId: 'telegram' }
  const telegram = emailIntegration(testId(7), 'News bot', {
    channel: 'telegram',
    provider: 'telegram',
    config: { kind: 'connectedTelegram', connectionId: bot.id, botId: 7, username: 'news_bot' },
  })
  const senders = [configured, telegram]
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [connection, bot] }),
    handleSiteIntegrationsList({ body: senders }),
    handleSiteSetupChecklistGet({ body: checklist(senders, 'ready') }),
    handleSiteSendingDomainsList({ body: page([verifiedDns]) }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )

  const row = screen.getByRole('row', { name: /Amazon SES sender/ })
  await expect
    .poll(() => linkTarget(row.getByRole('link', { name: 'Test sender' }).element()))
    .toMatchObject({
      path: `/workspaces/${workspace.id}/settings/sending-providers/accounts/${connection.id}`,
    })
  const botRow = screen.getByRole('row', { name: /News bot/ })
  const botLink = botRow.getByRole('link', { name: 'News bot' })
  await expect
    .poll(() => linkTarget(botLink.element()))
    .toMatchObject({
      path: `/workspaces/${workspace.id}/settings/sending-providers/senders/${telegram.id}`,
    })
  await expect.element(botRow.getByRole('link', { name: 'Test sender' })).not.toBeInTheDocument()
})

test('opens settings for a bot that has no account yet', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const bot = emailIntegration(testId(7), 'Study club', {
    channel: 'telegram',
    provider: 'telegram',
    config: { kind: 'telegram', token: '', botId: 7, username: 'study_bot' },
    inbound: { adapter: 'telegram' },
    warnings: [],
    inboundAdapters: [],
    attachmentSettings: { kind: 'connectedTelegram' },
  })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteIntegrationsGet({ body: bot }),
    handleSiteIntegrationsList({ body: [bot] }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )
  const { screen } = await renderWithRouter(
    <SendingSenderPage />,
    routeMount(senderRoute, { workspaceId: workspace.id, senderId: bot.id }),
  )
  await expect.element(screen.getByRole('heading', { name: bot.name })).toBeVisible()
  await expect.element(screen.getByText('@study_bot')).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'View webhook' })).toBeVisible()
  await expectAccessible()
  await expect
    .element(screen.getByRole('link', { name: 'Edit sender' }))
    .toHaveAttribute(
      'href',
      `/workspaces/${workspace.id}/settings/sending-providers/senders/${bot.id}/edit`,
    )
})

test('opens and submits a Telegram repair from the affected account', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const bot = { ...account, providerId: 'telegram', name: 'Study club' }
  const repairPaths: Array<{ workspaceId: string; id: string }> = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsGet({ body: bot }),
    handleSiteConnectionsCheck({
      body: { access: 'available', permissions: [], features: [], warnings: [] },
    }),
    handleSiteIntegrationsList({ body: [] }),
    handleSiteSetupChecklistGet(() => HttpResponse.json(checklistFromDNS([], undefined))),
    handleSiteSendingSetupRepairStatus(({ params }) => {
      expect(params).toMatchObject({ workspaceId: workspace.id, id: bot.id })
      return HttpResponse.json({ required: true })
    }),
    handleSiteSendingSetupRepair(({ params }) => {
      expect(params).toMatchObject({ workspaceId: workspace.id, id: bot.id })
      repairPaths.push({ workspaceId: params.workspaceId, id: params.id })
      return HttpResponse.json({ state: 'unconfirmed', connectionId: bot.id })
    }),
    handleSiteConnectionsCatalog({
      body: [
        siteProvider({
          providerId: 'telegram',
          displayName: 'Telegram',
          description: '',
          documentationUrl: '',
          categories: ['chat'],
          capabilities: ['telegramBot'],
          setup: 'telegram',
          senderSetupMode: 'known',
          accountSchema: JSON.stringify({
            type: 'object',
            required: ['token'],
            properties: { token: { type: 'string', title: 'Bot token', writeOnly: true } },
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
        }),
      ],
    }),
  )
  const params = { workspaceId: workspace.id, connectionId: bot.id }
  const { screen } = await renderWithRouter(<SendingAccountPage />, {
    ...routeMount(accountRoute, params),
    destinations: [{ route: repairRoute, ui: <RepairSendingAccountSenderPage /> }],
  })

  const repair = screen.getByRole('link', { name: 'Repair Telegram sender setup' })
  await repair.click()
  await expect.element(screen.getByRole('heading', { name: 'Repair sender setup' })).toBeVisible()
  await expect.element(screen.getByText(/checks the sender at Telegram/)).toBeVisible()
  expect(repairPaths).toEqual([])
  await screen.getByRole('button', { name: 'Repair Telegram sender setup' }).click()
  await expect
    .element(screen.getByText(/Telegram could not confirm a usable callback for this sender/))
    .toBeVisible()
  expect(repairPaths).toEqual([{ workspaceId: workspace.id, id: bot.id }])
})

test('opens delivery notifications directly with read-only access', async () => {
  const workspace = workspacePayload({ permissions: [] })
  const record = sender(2, 'Announcements', 'updates@example.com')
  const reads: string[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteIntegrationsGet(({ params }) => {
      reads.push(params.id)
      return HttpResponse.json(record)
    }),
  )
  const { screen } = await renderWithRouter(
    <DeliveryNotificationsPage />,
    routeMount(noticesRoute, { workspaceId: workspace.id, senderId: record.id }),
  )

  await expect
    .element(screen.getByRole('heading', { name: 'Inbound callbacks: Announcements' }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Regenerate URL' }))
    .not.toBeInTheDocument()
  expect(reads).toEqual([record.id])
})

test('shows an unavailable sender at its direct address', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const reads: string[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteIntegrationsGet(({ params }) => {
      reads.push(params.id)
      return problem(404)
    }),
  )
  const { screen } = await renderWithRouter(
    <SendingSenderPage />,
    routeMount(senderRoute, { workspaceId: workspace.id, senderId: testId(99) }),
  )

  await expect.element(screen.getByText('404', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Edit sender' })).not.toBeInTheDocument()
  expect(reads).toEqual([testId(99)])
})
