import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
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
import { linkTarget, routeMount, withSearch } from '../../../test/routeMount.ts'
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
  await expect
    .element(dialog.getByRole('heading', { name: 'Sending domain example.com' }))
    .toBeVisible()
  await dialog.getByRole('button', { name: 'Add sending domain' }).click()
  await expect.element(dialog.getByText('dk1._domainkey.example.com')).toBeVisible()
  await expect.element(dialog.getByText('Pending', { exact: true })).toBeVisible()
  await expect
    .element(dialog.getByRole('button', { name: /^Send a test email/ }))
    .not.toBeInTheDocument()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Verify now' }).click()
  await expect.element(dialog.getByText(/The DKIM record was not found/)).toBeVisible()
  await dialog.getByRole('button', { name: 'Finish' }).click()

  const row = group.getByRole('row', { name: /sales@example.com/ })
  await expect
    .poll(() => linkTarget(row.getByRole('link', { name: 'Continue setup' }).element()))
    .toMatchObject({
      path: `/workspaces/${workspace.id}/settings/sending-providers/accounts/${backup.id}`,
    })
  await expect.element(row.getByText('Bounces and complaints are not configured')).toBeVisible()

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
  await expect.element(dialog.getByText('Done', { exact: true }).first()).toBeVisible()
  await expect
    .element(dialog.getByText('example.com is verified. Every sender on it shares it.'))
    .toBeVisible()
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
  await expect
    .poll(() => linkTarget(row.getByRole('link', { name: 'Continue setup' }).element()))
    .toMatchObject({
      path: `/workspaces/${workspace.id}/settings/sending-providers/accounts/${account.id}`,
    })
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
  await expect
    .poll(() => linkTarget(row.getByRole('link', { name: 'Test sender' }).element()))
    .toMatchObject({
      path: `/workspaces/${workspace.id}/settings/sending-providers/accounts/${connection.id}`,
    })
})
