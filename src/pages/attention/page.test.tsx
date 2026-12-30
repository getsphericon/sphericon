import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type { MailboxProvider } from '../../generated/site-orval/models.ts'
import { BroadcastChannel } from '../../generated/site-orval/models.ts'
import { getSiteAttentionGetMockHandler } from '../../generated/site-orval/site-attention/site-attention.msw.ts'
import { getSiteAttentionGetUrl } from '../../generated/site-orval/site-attention/site-attention.ts'
import {
  getSiteConnectionsListMockHandler,
  getSiteConnectionsCatalogMockHandler,
} from '../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { Route as attentionRoute } from '../../routes/workspaces/$workspaceId/attention.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  FORWARDED_DATA_SOURCE,
  genericEmailConfig,
  attentionItem,
  emailIntegration,
  testId,
  siteProvider,
} from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../test/routeMount.ts'
import { connection } from '../../test/sendingProviders.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { AttentionPage } from './page.tsx'

const mount = routeMount(attentionRoute, { workspaceId: '101' })

// A sender is looked after on the page of the account it sends through (ADR 0319).
const sendingAccount = connection(50, 'smtp', { name: 'Marketing relay' })

beforeEach(() => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([
      siteProvider({ providerId: 'smtp', capabilities: ['emailSend'] }),
    ]),
    getSiteIntegrationsListMockHandler([]),
  )
})

function serveSenders(...ids: string[]) {
  worker.use(
    getSiteConnectionsListMockHandler([sendingAccount]),
    getSiteIntegrationsListMockHandler(
      ids.map((id) =>
        emailIntegration(id, 'Sender', {
          config: genericEmailConfig(sendingAccount.id, 'a@example.com'),
        }),
      ),
    ),
  )
}

const accountPage = `/workspaces/101/settings/sending-providers/smtp/accounts/${sendingAccount.id}`
const accountTarget = { path: accountPage, search: {} }

test('nothing open says that nothing needs attention', async () => {
  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByRole('heading', { level: 1, name: 'Needs attention' }))
    .toBeVisible()
  await expect.element(screen.getByText('Nothing needs attention')).toBeVisible()
  await expectAccessible()
})

test('a failed read says so, not that nothing needs attention', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAttentionGetUrl(':workspaceId'), () =>
      siteRefusal(500),
    ),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect.element(screen.getByText('Failed to load what needs attention')).toBeVisible()
  await expect.element(screen.getByText('Nothing needs attention')).not.toBeInTheDocument()
})

test("the rows keep the read's order, a grouped row where its first item stood", async () => {
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        attentionItem(
          { kind: 'sendingDomainNotBulkReady', severity: 'degraded' },
          testId(1),
          'mail.acme.com',
        ),
        attentionItem({ kind: 'broadcastFailed', severity: 'notice' }, testId(2), 'Spring launch'),
        attentionItem(
          { kind: 'sendingDomainNotBulkReady', severity: 'degraded' },
          testId(3),
          'news.acme.com',
        ),
        attentionItem(
          { kind: 'webhookDisabled', severity: 'notice' },
          testId(4),
          'https://a.test/x',
        ),
      ],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  const rows = screen.getByRole('list', { name: 'Needs attention' }).getByRole('listitem')
  await expect
    .element(rows.nth(0).getByText('2 sending domains have no DMARC record', { exact: true }))
    .toBeVisible()
  await expect.element(rows.nth(1).getByText('Spring launch failed to send')).toBeVisible()
  await expect
    .element(
      rows.nth(2).getByText('The webhook endpoint https://a.test/x is disabled', { exact: true }),
    )
    .toBeVisible()
  await expect.element(rows.nth(3)).not.toBeInTheDocument()
  const first = rows.nth(0).getByRole('button')
  const second = rows.nth(1).getByRole('button')
  const third = rows.nth(2).getByRole('button')
  await expect.element(first).toHaveAttribute('aria-expanded', 'true')
  await expect.element(second).toHaveAttribute('aria-expanded', 'false')
  await expect.element(third).toHaveAttribute('aria-expanded', 'false')
  await second.click()
  await expect.element(first).toHaveAttribute('aria-expanded', 'false')
  await expect.element(second).toHaveAttribute('aria-expanded', 'true')
  await expect.element(third).toHaveAttribute('aria-expanded', 'false')
  await expectAccessible()
})

test('a row says its title and detail, and lists the objects of a group', async () => {
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        attentionItem(
          { kind: 'webhookDisabled', severity: 'notice' },
          testId(1),
          'https://a.test/x',
        ),
        attentionItem(
          { kind: 'webhookDisabled', severity: 'notice' },
          testId(2),
          'https://b.test/y',
        ),
      ],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  const row = screen.getByRole('list', { name: 'Needs attention' }).getByRole('listitem')
  await expect
    .element(row.getByText('2 webhook endpoints are disabled', { exact: true }))
    .toBeVisible()
  await expect
    .element(
      row.getByText(
        'They receive no events until they are enabled again. The status of each in the list of webhook endpoints says why.',
        { exact: true },
      ),
    )
    .toBeVisible()
  await expect.element(row.getByText('https://a.test/x', { exact: true })).toBeVisible()
  await expect.element(row.getByText('https://b.test/y', { exact: true })).toBeVisible()
})

test('each item says what is wrong and links to where it is fixed', async () => {
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        attentionItem(
          { kind: 'sendingDomainVerificationLost', severity: 'blocked' },
          testId(6),
          'lost.acme.com',
        ),
        {
          ...attentionItem(
            { kind: 'enrollmentsFailed', severity: 'notice' },
            testId(100),
            'Welcome series',
          ),
          count: 2,
        },
        attentionItem({ kind: 'sendCapSpent', severity: 'degraded' }),
      ],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText(/The DKIM record of lost.acme.com is gone/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open domains' }))
    .toHaveAttribute('href', '/workspaces/101/settings/domains?search=lost.acme.com')
  await expect
    .element(screen.getByRole('button', { name: '2 runs of Welcome series failed this week' }))
    .toBeVisible()
  await screen.getByRole('button', { name: '2 runs of Welcome series failed this week' }).click()
  await expect
    .element(screen.getByRole('link', { name: 'Open the automation' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(100)}/report`)
  await expect.element(screen.getByText(/sent its daily sending limit/)).toBeInTheDocument()
})

test('a refused connection links to the page that saves its credentials', async () => {
  serveSenders(testId(8))
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        attentionItem(
          { kind: 'connectionProviderRefused', severity: 'blocked' },
          sendingAccount.id,
          'Twilio (+15017250604)',
        ),
      ],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(
      screen.getByText(/The credentials or account of Twilio \(\+15017250604\) were refused/),
    )
    .toBeInTheDocument()
  const link = screen.getByRole('link', { name: 'Open the connection' })
  await expect.element(link).toBeVisible()
  expect(linkTarget(link.element())).toEqual(accountTarget)
})

test('a Connection links to its page by whether it sends, its Provider listed or not', async () => {
  const ads = connection(53, 'fixture-ad-platform', { name: 'Ads' })
  const retired = connection(54, 'retired-store', { name: 'Old store' })
  const retiredSender = connection(55, 'retired-relay', { name: 'Old relay' })
  const accounts = [sendingAccount, ads, retired, retiredSender]
  worker.use(
    getSiteConnectionsListMockHandler(accounts),
    getSiteConnectionsCatalogMockHandler([
      siteProvider({ providerId: 'smtp', capabilities: ['emailSend'] }),
      siteProvider({ providerId: 'fixture-ad-platform', adAudiences: { minimumMembers: 100 } }),
    ]),
    getSiteIntegrationsListMockHandler([
      emailIntegration(testId(1), 'Receipts', {
        config: genericEmailConfig(retiredSender.id, 'receipts@example.com'),
      }),
    ]),
    getSiteAttentionGetMockHandler({
      items: accounts.map(({ id, name }) =>
        attentionItem({ kind: 'connectionSettingsUnusable', severity: 'blocked' }, id, name),
      ),
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  const page = async (name: string) => {
    const link = screen.getByRole('link', { name })
    await expect.element(link).toBeVisible()
    return linkTarget(link.element())
  }
  const settings = '/workspaces/101/settings'
  expect(await page('Marketing relay')).toEqual({
    path: `${settings}/sending-providers/smtp/accounts/50`,
    search: {},
  })
  expect(await page('Ads')).toEqual({
    path: `${settings}/integrations/fixture-ad-platform/connections/53`,
    search: {},
  })
  expect(await page('Old store')).toEqual({
    path: `${settings}/integrations/retired-store/connections/54`,
    search: {},
  })
  expect(await page('Old relay')).toEqual({
    path: `${settings}/sending-providers/retired-relay/accounts/55`,
    search: {},
  })
})

// An item of the Connection 50 about one of the streams or topics its adapter no longer offers.
const stopped = (kind: 'connectionImportStreamNotOffered' | 'connectionTopicNotOffered') =>
  attentionItem({ kind, severity: 'notice' }, sendingAccount.id, 'Desk')

test('a stopped stream and a stopped topic each have a row naming them and their connection', async () => {
  serveSenders(testId(8))
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        {
          ...stopped('connectionImportStreamNotOffered'),
          streamId: 'closures',
          streamName: 'Ticket closures',
        },
        {
          ...stopped('connectionImportStreamNotOffered'),
          streamId: 'replies',
          streamName: 'Ticket replies',
        },
        {
          ...stopped('connectionTopicNotOffered'),
          topicId: 'ticket-closed',
          topicName: 'Ticket closed',
        },
      ],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText('Desk no longer offers the import “Ticket closures”'))
    .toBeVisible()
  await expect
    .element(screen.getByText('Desk no longer offers the import “Ticket replies”'))
    .toBeVisible()
  await expect
    .element(screen.getByText('Desk no longer offers the subscription “Ticket closed”'))
    .toBeVisible()
  // The first row is open.
  const link = screen.getByRole('link', { name: 'Open the connection' })
  await expect.element(link).toBeVisible()
  expect(linkTarget(link.element())).toEqual(accountTarget)
  await expectAccessible()
})

test('refused connections in one row each link to their own page', async () => {
  const twilio = connection(50, 'smtp', { name: 'Twilio' })
  const news = connection(51, 'smtp', { name: 'News bot' })
  worker.use(
    getSiteConnectionsListMockHandler([twilio, news]),
    getSiteAttentionGetMockHandler({
      items: [
        attentionItem(
          { kind: 'connectionProviderRefused', severity: 'blocked' },
          twilio.id,
          'Twilio',
        ),
        attentionItem(
          { kind: 'connectionProviderRefused', severity: 'blocked' },
          news.id,
          'News bot',
        ),
      ],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText(/The credentials of 2 connections were refused/))
    .toBeInTheDocument()
  const newsLink = screen.getByRole('link', { name: 'News bot' })
  const twilioLink = screen.getByRole('link', { name: 'Twilio' })
  await expect.element(newsLink).toBeVisible()
  await expect.element(twilioLink).toBeVisible()
  expect(linkTarget(newsLink.element())).toEqual({
    path: `/workspaces/101/settings/sending-providers/smtp/accounts/${news.id}`,
    search: {},
  })
  expect(linkTarget(twilioLink.element())).toEqual({
    path: `/workspaces/101/settings/sending-providers/smtp/accounts/${twilio.id}`,
    search: {},
  })
})

test('a silent hook describes both causes and links to the inbound settings', async () => {
  serveSenders(testId(1))
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        attentionItem(
          { kind: 'integrationSilentIngestHook', severity: 'degraded' },
          testId(1),
          'Custom SES',
        ),
      ],
    }),
  )
  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText('Custom SES has received no recent delivery notices'))
    .toBeVisible()
  await expect
    .element(screen.getByText(/Callbacks may be missing, or delivery events may be disabled/))
    .toBeVisible()
  const link = screen.getByRole('link', { name: 'Check its inbound settings' })
  await expect.element(link).toBeVisible()
  expect(linkTarget(link.element())).toEqual(accountTarget)
  await expectAccessible()
})

const noAdapter = (id: string, name: string) =>
  attentionItem({ kind: 'integrationNoInboundAdapter', severity: 'degraded' }, id, name)

test('an integration without an inbound adapter links to its inbound settings', async () => {
  serveSenders(testId(1))
  worker.use(getSiteAttentionGetMockHandler({ items: [noAdapter(testId(1), 'Custom SES')] }))

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  const link = screen.getByRole('link', { name: 'Set its inbound adapter' })
  await expect.element(link).toBeInTheDocument()
  expect(linkTarget(link.element())).toEqual(accountTarget)
  await expectAccessible()
})

test('integrations without an inbound adapter in one row each link to their own inbound settings', async () => {
  serveSenders(testId(1), testId(2))
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [noAdapter(testId(1), 'Custom SES'), noAdapter(testId(2), 'Main SES')],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  const customSes = screen.getByRole('link', { name: 'Custom SES' })
  const ses = screen.getByRole('link', { name: 'Main SES' })
  await expect.element(customSes).toBeInTheDocument()
  expect(linkTarget(customSes.element())).toEqual(accountTarget)
  expect(linkTarget(ses.element())).toEqual(accountTarget)
})

test('items of one kind are one row that names every object, with one link', async () => {
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        attentionItem(
          { kind: 'webhookDisabled', severity: 'notice' },
          testId(1),
          'https://a.test/x',
        ),
        attentionItem(
          { kind: 'sendingDomainNotBulkReady', severity: 'degraded' },
          testId(2),
          'mail.acme.com',
        ),
        attentionItem(
          { kind: 'webhookDisabled', severity: 'notice' },
          testId(3),
          'https://b.test/y',
        ),
        attentionItem(
          { kind: 'sendingDomainNotBulkReady', severity: 'degraded' },
          testId(4),
          'news.acme.com',
        ),
        attentionItem(
          { kind: 'sendingDomainNotBulkReady', severity: 'degraded' },
          testId(5),
          'shop.acme.com',
        ),
        attentionItem(
          { kind: 'sendingDomainNotBulkReady', severity: 'degraded' },
          testId(6),
          'help.acme.com',
        ),
      ],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText('2 webhook endpoints are disabled', { exact: true }))
    .toBeVisible()
  await expect.element(screen.getByText('https://a.test/x', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('https://b.test/y', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Open webhook endpoints' })).toBeVisible()
  await screen.getByRole('button', { name: '4 sending domains have no DMARC record' }).click()
  await expect
    .element(screen.getByText('4 sending domains have no DMARC record', { exact: true }))
    .toBeVisible()
  await expect
    .element(
      screen.getByText(
        'Gmail and Yahoo reject or spam-folder bulk mail from them. Publish the suggested DMARC records, then verify the domains again.',
        { exact: true },
      ),
    )
    .toBeVisible()
  await expect.element(screen.getByText('mail.acme.com', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('news.acme.com', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('shop.acme.com', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('help.acme.com', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Open domains' })).toBeInTheDocument()
})

const reportHref = (
  router: Awaited<ReturnType<typeof renderWithRouter>>['router'],
  channel: BroadcastChannel,
  broadcastId: string,
) =>
  router.buildLocation({
    to: broadcastRoutes[channel].report,
    params: { workspaceId: '101', broadcastId },
  }).href

test('grouped broadcasts link each by its name, and differ by what holds them', async () => {
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        {
          ...attentionItem(
            { kind: 'broadcastHeld', severity: 'blocked' },
            testId(12),
            'Spring launch',
          ),
          holdReason: 'unverified_domain',
        },
        {
          ...attentionItem(
            { kind: 'broadcastHeld', severity: 'blocked' },
            testId(13),
            'Summer launch',
          ),
          holdReason: 'unverified_domain',
        },
        {
          ...attentionItem(
            { kind: 'broadcastHeld', severity: 'blocked' },
            testId(14),
            'Autumn launch',
          ),
          holdReason: 'no_integration',
        },
      ],
    }),
  )

  const { screen, router } = await renderWithRouter(<AttentionPage />, mount)
  await expect.element(screen.getByText('2 broadcasts are on hold', { exact: true })).toBeVisible()
  await expect
    .element(
      screen.getByText(
        'The sending domain is not verified. Publish its DKIM record and verify the domain to resume.',
        { exact: true },
      ),
    )
    .toBeVisible()
  // An unverified domain is lifted on Domains: the names stay, and the row links there.
  await expect.element(screen.getByText('Spring launch', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Summer launch', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open domains' }))
    .toHaveAttribute('href', '/workspaces/101/settings/domains')
  await expect.element(screen.getByText('Autumn launch is on hold', { exact: true })).toBeVisible()
  await screen.getByRole('button', { name: 'Autumn launch is on hold' }).click()
  await expect.element(screen.getByText(/^No email sender can send it/)).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open the broadcast' }))
    .toHaveAttribute('href', reportHref(router, 'email', testId(14)))
})

test.each(Object.values(BroadcastChannel))(
  'a Broadcast links to the report of its Channel, alone or in a group, %s',
  async (channel) => {
    const held = (id: string, name: string) => ({
      ...attentionItem({ kind: 'broadcastHeld', severity: 'blocked' }, id, name),
      subject: { type: 'broadcast', id, name, channel } as const,
    })
    const failed = {
      ...attentionItem({ kind: 'broadcastFailed', severity: 'notice' }, testId(3), 'Autumn launch'),
      subject: { type: 'broadcast', id: testId(3), name: 'Autumn launch', channel } as const,
    }
    worker.use(
      getSiteAttentionGetMockHandler({
        items: [held(testId(1), 'Spring launch'), held(testId(2), 'Summer launch'), failed],
      }),
    )

    const { screen, router } = await renderWithRouter(<AttentionPage />, mount)

    const report = (id: string) => reportHref(router, channel, id)
    await expect
      .element(screen.getByRole('link', { name: 'Spring launch' }))
      .toHaveAttribute('href', report(testId(1)))
    await expect
      .element(screen.getByRole('link', { name: 'Summer launch' }))
      .toHaveAttribute('href', report(testId(2)))
    await screen.getByRole('button', { name: 'Autumn launch failed to send' }).click()
    await expect
      .element(screen.getByRole('link', { name: 'Open the broadcast' }))
      .toHaveAttribute('href', report(testId(3)))
  },
)

test('an automation that cannot send says why and links to it', async () => {
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        {
          ...attentionItem(
            { kind: 'automationCannotSend', severity: 'blocked' },
            testId(31),
            'Welcome series',
          ),
          holdReason: 'provider_stopped',
        },
      ],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText('Welcome series cannot send its emails', { exact: true }))
    .toBeVisible()
  await expect
    .element(
      screen.getByText(
        /^Your email provider has stopped sending.* Each email waits until this is fixed\.$/,
      ),
    )
    .toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open the automation' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(31)}/report`)
})

// A hold for an unverified From is lifted on Domains (ADR 0233); every other hold keeps its action.
test.each([
  {
    kind: 'broadcastHeld',
    name: 'Spring launch',
    ownAction: 'Open the broadcast',
    title: 'Spring launch is on hold',
  },
  {
    kind: 'automationCannotSend',
    name: 'Welcome',
    ownAction: 'Open the automation',
    title: 'Welcome cannot send its emails',
  },
] as const)(
  'a %s item held for an unverified domain leads to Domains, any other hold keeps its action',
  async ({ kind, name, ownAction, title }) => {
    worker.use(
      getSiteAttentionGetMockHandler({
        items: [
          {
            ...attentionItem({ kind, severity: 'blocked' }, testId(1), name),
            holdReason: 'unverified_domain',
          },
        ],
      }),
    )
    const { screen } = await renderWithRouter(<AttentionPage />, mount)
    await expect.element(screen.getByText(title, { exact: true })).toBeVisible()
    await expect
      .element(screen.getByRole('link', { name: 'Open domains' }))
      .toHaveAttribute('href', '/workspaces/101/settings/domains')
    await expect.element(screen.getByRole('link', { name: ownAction })).not.toBeInTheDocument()
  },
)

test('grouped items held for an unverified domain name each object and link once to Domains', async () => {
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        {
          ...attentionItem(
            { kind: 'broadcastHeld', severity: 'blocked' },
            testId(1),
            'Spring launch',
          ),
          holdReason: 'unverified_domain',
        },
        {
          ...attentionItem(
            { kind: 'broadcastHeld', severity: 'blocked' },
            testId(2),
            'Summer launch',
          ),
          holdReason: 'unverified_domain',
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<AttentionPage />, mount)
  await expect.element(screen.getByText('Spring launch', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Summer launch', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open domains' }))
    .toHaveAttribute('href', '/workspaces/101/settings/domains')
})

// A Connection's item opens its page, where its limits and its provider's standing are.
test('a Connection that sent its Provider limit opens its page', async () => {
  serveSenders(testId(1))
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        attentionItem(
          { kind: 'providerLimitSpent', severity: 'degraded' },
          sendingAccount.id,
          'Twilio',
        ),
      ],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  const link = screen.getByRole('link', { name: 'Open the connection' })
  await expect.element(link).toBeVisible()
  expect(linkTarget(link.element())).toEqual(accountTarget)
})

// rejection is an item about a Sending domain that a Mailbox provider rejects the mail of.
const rejection = (provider: MailboxProvider) => ({
  ...attentionItem(
    { kind: 'mailboxProviderRejectsSendingDomain', severity: 'degraded' },
    testId(6),
    'mail.acme.com',
  ),
  count: 31,
  mailboxProvider: provider,
  statusCode: '5.7.26',
  providerAnswer: '550 5.7.26 unauthenticated',
})

test('a provider rejecting a Sending domain says the provider, the domain, the code and the answer, and opens Domains', async () => {
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [rejection('gmail'), rejection('yahoo'), rejection('other')],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(
      screen.getByText('Mail from mail.acme.com is rejected by Gmail and Google Workspace', {
        exact: true,
      }),
    )
    .toBeVisible()
  await expect
    .element(
      screen.getByText('Mail from mail.acme.com is rejected by Yahoo and AOL', { exact: true }),
    )
    .toBeVisible()
  await expect
    .element(
      screen.getByText('Mail from mail.acme.com is rejected by other providers', { exact: true }),
    )
    .toBeVisible()
  await expect
    .element(
      screen
        .getByText(
          'The addresses are not suppressed. 31 messages were rejected; the most frequent code is 5.7.26 and the latest answer is: 550 5.7.26 unauthenticated. Check the DNS records of the domain.',
          { exact: true },
        )
        .first(),
    )
    .toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open domains' }).first())
    .toHaveAttribute('href', '/workspaces/101/settings/domains?search=mail.acme.com')
})

test('quiet inputs link to their Automations and an unexplained trigger keeps its own row', async () => {
  const quiet = attentionItem({ kind: 'eventSourceQuiet', severity: 'degraded' }, testId(1))
  const explained = { type: 'automation' as const, id: testId(100), name: 'Segment onboarding' }
  worker.use(
    getSiteConnectionsCatalogMockHandler(
      [
        { providerId: 'segment', displayName: 'Renamed Segment' },
        { providerId: 'rudderstack', displayName: 'RudderStack' },
      ].map((entry) =>
        siteProvider({
          ...entry,
          categories: [],
          dataSource: FORWARDED_DATA_SOURCE,
          maturity: 'stable',
          setup: 'eventSource',
        }),
      ),
    ),
    getSiteAttentionGetMockHandler({
      items: [
        {
          ...quiet,
          affectedAutomations: [explained],
          since: '2026-06-02T10:00:00Z',
          subject: {
            type: 'eventSource',
            id: testId(1),
            platform: 'segment',
            inputId: testId(11),
            inputName: 'Website',
          },
        },
        {
          ...quiet,
          affectedAutomations: [explained],
          since: '2026-06-03T10:00:00Z',
          subject: {
            type: 'eventSource',
            id: testId(1),
            platform: 'segment',
            inputId: testId(12),
            inputName: 'Backend',
          },
        },
        attentionItem(
          { kind: 'automationTriggerQuiet', severity: 'degraded' },
          testId(101),
          'Mixed-source onboarding',
        ),
      ],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByText('No deliveries from Renamed Segment (Backend) for a day'))
    .toBeVisible()
  await expect
    .element(screen.getByText('No deliveries from Renamed Segment (Website) for a day'))
    .toBeVisible()
  const website = screen.getByRole('listitem').filter({ hasText: 'Renamed Segment (Website)' })
  await expect
    .element(website.getByRole('link', { name: 'Segment onboarding' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(100)}/report`)
  const backend = screen.getByRole('listitem').filter({ hasText: 'Renamed Segment (Backend)' })
  await backend.getByRole('button').click()
  await expect
    .element(backend.getByRole('link', { name: 'Segment onboarding' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(100)}/report`)
  const link = backend.getByRole('link', { name: 'Open event sources' })
  await expect.element(link).toBeVisible()
  expect(linkTarget(link.element())).toEqual({
    path: `/workspaces/101/settings/integrations/segment/inputs/${testId(12)}`,
    search: {},
  })
  await expect
    .element(screen.getByText('Segment onboarding has a quiet trigger'))
    .not.toBeInTheDocument()
  const unexplained = screen.getByRole('listitem').filter({ hasText: 'Mixed-source onboarding' })
  await unexplained.getByRole('button').click()
  await expect
    .element(unexplained.getByRole('link', { name: 'Open the automation' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(101)}/report`)
})

test('a quiet Event Trigger links to the affected Automation', async () => {
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        attentionItem(
          { kind: 'automationTriggerQuiet', severity: 'degraded' },
          testId(100),
          'Quiet onboarding',
        ),
      ],
    }),
  )
  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect.element(screen.getByText('Quiet onboarding has a quiet trigger')).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open the automation' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(100)}/report`)
})

test('a quiet Event source links to the Automations whose triggers it explains', async () => {
  worker.use(
    getSiteConnectionsCatalogMockHandler([]),
    getSiteAttentionGetMockHandler({
      items: [
        {
          ...attentionItem({ kind: 'eventSourceQuiet', severity: 'degraded' }, testId(1)),
          affectedAutomations: [
            { type: 'automation', id: testId(100), name: 'Segment onboarding' },
          ],
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByRole('link', { name: 'Segment onboarding' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(100)}/report`)
})

test('a missing Consent statement links to Privacy and consent', async () => {
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [attentionItem({ kind: 'consentStatementMissing', severity: 'blocked' })],
    }),
  )

  const { screen } = await renderWithRouter(<AttentionPage />, mount)

  await expect
    .element(screen.getByRole('link', { name: 'State that the list agreed' }))
    .toHaveAttribute('href', '/workspaces/101/settings/privacy')
})
