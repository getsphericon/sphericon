import { http, delay, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import { BroadcastChannel, SiteAnalyticsRange } from '../../generated/site-orval/models.ts'
import type {
  SiteAnalyticsChannelFigures,
  SiteAnalyticsChannelPoint,
  SiteAnalyticsOverview,
  SiteAnalyticsOverviewChannel,
  SiteAnalyticsPeriod,
  SiteAnalyticsRevenue,
  SiteAnalyticsRevenuePeriod,
  SiteBroadcastSummary,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAnalyticsOverviewMockHandler,
  getSiteAnalyticsRevenueMockHandler,
  getSiteAnalyticsNewPeopleMockHandler,
} from '../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import {
  getSiteAnalyticsOverviewUrl,
  getSiteAnalyticsRevenueUrl,
  getSiteAnalyticsNewPeopleUrl,
} from '../../generated/site-orval/site-analytics/site-analytics.ts'
import { getSiteAttentionGetMockHandler } from '../../generated/site-orval/site-attention/site-attention.msw.ts'
import { getSiteBroadcastsListMockHandler } from '../../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import { getSiteBroadcastsListUrl } from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import {
  getSiteConnectionsListMockHandler,
  getSiteConnectionsCatalogMockHandler,
} from '../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteIntegrationsListUrl } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteSetupChecklistGetMockHandler } from '../../generated/site-orval/site-setup-checklist/site-setup-checklist.msw.ts'
import {
  getSiteSetupChecklistGetUrl,
  getSiteSetupChecklistDismissUrl,
} from '../../generated/site-orval/site-setup-checklist/site-setup-checklist.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  genericEmailConfig,
  attentionItem,
  broadcastSummary,
  emailIntegration,
  page,
  SUMMARY_FIGURES,
  testId,
  workspace,
  siteProvider,
} from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { linkTarget, routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { formatDate, formatLocalTime } from '../../utils/datetime.ts'
import { OverviewPage } from './overview.tsx'

const finished = {
  senders: [],
  dismissed: false,
  completedAt: '2026-10-01T10:00:00Z',
}

const revenuePeriod: SiteAnalyticsRevenuePeriod = {
  from: '2026-10-02',
  to: '2026-10-31',
  total: 0,
  credited: 0,
  orders: 0,
  creditedOrders: 0,
  creditedByChannel: [
    { channel: 'email', credited: 0, creditedOrders: 0 },
    { channel: 'telegram', credited: 0, creditedOrders: 0 },
    { channel: 'sms', credited: 0, creditedOrders: 0 },
  ],
  otherCurrencyOrders: [],
}

const revenue: SiteAnalyticsRevenue = {
  reportingCurrency: 'USD',
  firstOrderAt: '2026-10-01T10:00:00Z',
  current: revenuePeriod,
  previous: { ...revenuePeriod, from: '2026-09-02', to: '2026-10-01' },
  series: [],
}

// withRevenue is the revenue with the given figures of the current and the previous period.
const withRevenue = (
  current: Partial<SiteAnalyticsRevenuePeriod>,
  previous: Partial<SiteAnalyticsRevenuePeriod> = {},
): SiteAnalyticsRevenue => ({
  ...revenue,
  current: { ...revenue.current, ...current },
  previous: { ...revenue.previous, ...previous },
})

// The test router does not run the route's search validation, so the period is spelled out.
const base = routeMount(overviewRoute, { workspaceId: '101' })
const period: SiteAnalyticsPeriod = { from: '2026-10-02', to: '2026-10-31', newContacts: 0 }
const nothing: SiteAnalyticsChannelFigures = {
  sent: 0,
  tracked: 0,
  clicked: 0,
  clickRate: 0,
  unsubscribed: 0,
  revenuePerRecipient: {
    reportingCurrency: null,
    amount: 0,
    trackedMessages: 0,
    value: null,
    creditClosesAt: null,
  },
}
const days: SiteAnalyticsChannelPoint[] = [
  { date: '2026-10-30', sent: 0, clicked: 0 },
  { date: '2026-10-31', sent: 0, clicked: 0 },
]
// row is a Channel's row with the given figures of the range and of the period before.
const row = (
  channel: SiteAnalyticsOverviewChannel['channel'],
  current: Partial<SiteAnalyticsChannelFigures> = {},
  previous: Partial<SiteAnalyticsChannelFigures> = {},
): SiteAnalyticsOverviewChannel => ({
  channel,
  current: { ...nothing, ...current },
  previous: { ...nothing, ...previous },
  timeseries: days,
})
const overview: SiteAnalyticsOverview = {
  contacts: { total: 0 },
  automations: { total: 0, active: 0, runsActive: 0, runsCompleted: 0 },
  current: period,
  previous: { ...period, from: '2026-09-02', to: '2026-10-01' },
  channels: [],
  totals: {
    current: { sent: 0, tracked: 0, clicked: 0, unsubscribed: 0 },
    previous: { sent: 0, tracked: 0, clicked: 0, unsubscribed: 0 },
  },
}

const broadcast = (
  b: Pick<SiteBroadcastSummary, 'sendState'> & Partial<SiteBroadcastSummary>,
): SiteBroadcastSummary =>
  broadcastSummary({
    id: testId(1),
    name: 'Spring launch',
    stats: {
      ...SUMMARY_FIGURES,
      recipientsTotal: 100,
      sentCount: 100,
      clickedCount: 12,
      clickRate: 0.12,
    },
    ...b,
  })

// The overview as its link opens it: no period in the URL, so the default one.
const mount = base

beforeEach(() => {
  worker.use(
    getSiteBroadcastsListMockHandler(page([])),
    getSiteAnalyticsOverviewMockHandler(overview),
    getSiteSetupChecklistGetMockHandler(finished),
    getSiteAnalyticsRevenueMockHandler(revenue),
    getSiteAttentionGetMockHandler({ items: [] }),
    getSiteAnalyticsNewPeopleMockHandler({ total: 0, timeseries: [] }),
  )
})

test("what needs attention is the navigation's to say, not the overview's", async () => {
  worker.use(
    getSiteAttentionGetMockHandler({
      items: [
        attentionItem(
          { kind: 'sendingDomainNotBulkReady', severity: 'degraded' },
          testId(1),
          'mail.acme.com',
        ),
      ],
    }),
  )
  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByRole('heading', { level: 1, name: 'Overview' })).toBeVisible()
  await expect.element(screen.getByText('Sends', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByRole('alert')).not.toBeInTheDocument()
  await expectAccessible()
})

const pendingSender = {
  id: testId(1),
  name: 'Newsletter',
  channel: 'email',
  status: 'pendingDns',
  routeReady: false,
  routeHold: 'unverified_domain',
  needsPostalAddress: false,
  needsConsent: false,
  transactionalReady: false,
} as const

const pending = { completedAt: null, dismissed: false, senders: [pendingSender] }

test('Continue setup on Overview opens the account page of a pending sender', async () => {
  const sender = emailIntegration(pendingSender.id, pendingSender.name, {
    config: genericEmailConfig(testId(10), 'news@acme.com'),
  })
  worker.use(
    getSiteSetupChecklistGetMockHandler(pending),
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['integrations:manage', 'sending_domains:manage'] }),
    ]),
    getSiteIntegrationsListMockHandler([sender]),
    getSiteConnectionsListMockHandler([]),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByRole('heading', { name: 'Set up your workspace' })).toBeVisible()
  await expect.element(screen.getByText('Set up sending')).toBeVisible()
  await expect.element(screen.getByText('Send your first message')).toBeVisible()
  await expect.element(screen.getByText('Waiting for DNS verification.')).toBeVisible()
  await expect
    .element(screen.getByRole('progressbar', { name: 'Workspace setup progress' }))
    .toHaveAttribute('aria-valuetext', '0 of 2 complete')
  await expect
    .poll(() => linkTarget(screen.getByRole('link', { name: 'Continue setup' }).element()))
    .toMatchObject({ path: '/workspaces/101/settings/sending-providers/smtp/accounts/10' })
  await screen.getByRole('button', { name: 'Choose a message type' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Add broadcast' }))
    .toHaveAttribute('href', '/workspaces/101/broadcasts')
  await expect
    .element(screen.getByRole('menuitem', { name: 'Transactional email API access' }))
    .toHaveAttribute('href', '/workspaces/101/settings/api-keys')
})

test('Continue setup links to the account page from its first render', async () => {
  const sender = emailIntegration(pendingSender.id, pendingSender.name, {
    config: genericEmailConfig(testId(10), 'news@acme.com'),
  })
  worker.use(
    getSiteSetupChecklistGetMockHandler(pending),
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['integrations:manage', 'sending_domains:manage'] }),
    ]),
    // The senders arrive after the checklist: the link must not first point at the list.
    http.get<{ workspaceId: string }>(getSiteIntegrationsListUrl(':workspaceId'), async () => {
      await delay(300)
      return HttpResponse.json([sender])
    }),
    getSiteConnectionsListMockHandler([]),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const link = screen.getByRole('link', { name: 'Continue setup' })
  await expect.element(link).toBeVisible()
  expect(linkTarget(link.element())).toMatchObject({
    path: '/workspaces/101/settings/sending-providers/smtp/accounts/10',
  })
})

test('a sender with no Connection has no account page: Continue setup opens the Provider page', async () => {
  const bare = emailIntegration(pendingSender.id, pendingSender.name, {
    config: genericEmailConfig(undefined, 'news@acme.com'),
  })
  worker.use(
    getSiteSetupChecklistGetMockHandler(pending),
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['integrations:manage', 'sending_domains:manage'] }),
    ]),
    getSiteConnectionsListMockHandler([]),
    getSiteIntegrationsListMockHandler([bare]),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const link = screen.getByRole('link', { name: 'Continue setup' })
  await expect
    .poll(() => linkTarget(link.element()))
    .toMatchObject({
      path: '/workspaces/101/settings/sending-providers/smtp',
      search: {},
    })
})

test('a done sending step shows no senders, a Transactional route alone completing it', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteIntegrationsListMockHandler([]),
    getSiteSetupChecklistGetMockHandler({
      ...pending,
      senders: [
        {
          ...pendingSender,
          status: 'missingBusinessDetails',
          routeReady: true,
          routeHold: null,
          needsPostalAddress: true,
          transactionalReady: true,
        },
        { ...pendingSender, id: testId(2), name: 'Digest' },
      ],
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Set up sending')).toBeVisible()
  await expect.element(screen.getByText('Done', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('progressbar', { name: 'Workspace setup progress' }))
    .toHaveAttribute('aria-valuetext', '1 of 2 complete')
  await expect.element(screen.getByText(/Newsletter/)).not.toBeInTheDocument()
  await expect.element(screen.getByText(/Digest/)).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Add sender' })).not.toBeInTheDocument()
})

test('a Member dismisses their unfinished checklist', async () => {
  let dismissed = false
  worker.use(
    http.get<{ workspaceId: string }>(getSiteSetupChecklistGetUrl(':workspaceId'), () =>
      HttpResponse.json({ ...pending, dismissed }),
    ),
    http.post<{ workspaceId: string }>(getSiteSetupChecklistDismissUrl(':workspaceId'), () => {
      dismissed = true
      return new HttpResponse(null, { status: 204 })
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)
  await expect.element(screen.getByRole('heading', { name: 'Set up your workspace' })).toBeVisible()
  await screen.getByRole('button', { name: 'Dismiss setup checklist' }).click()
  await expect
    .element(screen.getByRole('heading', { name: 'Set up your workspace' }))
    .not.toBeInTheDocument()
})

test('a finished checklist is not shown', async () => {
  worker.use(getSiteSetupChecklistGetMockHandler(finished))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Set up your workspace')).not.toBeInTheDocument()
})

test('one table lists what is going out soonest first, then what went out last with its click rate', async () => {
  const asked: string[] = []
  const byOrder = new Map<string | null, ReturnType<typeof broadcast>[]>([
    ['sentLatest', [broadcast({ sendState: 'sent', sentAt: '2026-10-27T08:09:00Z' })]],
    [
      'scheduledSoonest',
      [
        broadcast({ id: testId(3), name: 'Flash sale', sendState: 'sending' }),
        broadcast({
          id: testId(2),
          name: 'Autumn sale',
          sendState: 'scheduled',
          schedule: { kind: 'moment', at: '2026-11-03T09:00:00Z' },
        }),
      ],
    ],
  ])
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      const query = new URL(request.url).searchParams
      asked.push(`${query.getAll('sendState').join('+')} by ${query.get('order')}`)
      return HttpResponse.json({ items: answerOf(byOrder, query.get('order')), totalItems: 2 })
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const rows = screen.getByRole('row')
  // The header row, then the Broadcasts: sending, scheduled, sent.
  await expect
    .poll(() => rows.elements().map((tr) => tr.querySelector('td')?.textContent.trim() ?? null))
    .toEqual([null, 'Flash sale', 'Autumn sale', 'Spring launch'])
  const cells = (index: number) =>
    [...(rows.elements()[index]?.querySelectorAll('td') ?? [])].map((td) => td.textContent.trim())
  expect(cells(1)).toEqual(['Flash sale', 'Email', 'Sending', '-', '100 of 100', '-'])
  expect(cells(2)).toEqual(['Autumn sale', 'Email', 'Scheduled', expect.any(String), '-', '-'])
  expect(cells(3)).toEqual(['Spring launch', 'Email', 'Sent', expect.any(String), '100', '12%'])
  await expectAccessible()
  expect(asked.toSorted()).toEqual(['sending+scheduled by scheduledSoonest', 'sent by sentLatest'])
})

test("a Broadcast scheduled for a local time shows it as the recipient's local time", async () => {
  const byOrder = new Map<string | null, ReturnType<typeof broadcast>[]>([
    ['sentLatest', []],
    [
      'scheduledSoonest',
      [
        broadcast({
          name: 'Autumn sale',
          sendState: 'scheduled',
          schedule: {
            kind: 'localTime',
            date: '2030-05-06',
            time: '10:00',
            startsAt: '2030-05-05T20:00:00Z',
            endsAt: '2030-05-06T22:00:00Z',
          },
        }),
      ],
    ],
  ])
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      const items = answerOf(byOrder, new URL(request.url).searchParams.get('order'))
      return HttpResponse.json({ items, totalItems: items.length })
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect
    .element(
      screen.getByText(
        `${formatDate('2030-05-06', 'en')}, ${formatLocalTime('10:00', 'en')} recipient's local time`,
      ),
    )
    .toBeInTheDocument()
})

test('a Broadcast sending to an audience not counted yet shows no count, and a held one says so', async () => {
  const noRecipients = { ...SUMMARY_FIGURES, recipientsTotal: 0, sentCount: 0 }
  const byOrder = new Map<string | null, ReturnType<typeof broadcast>[]>([
    ['sentLatest', []],
    [
      'scheduledSoonest',
      [
        broadcast({ id: testId(3), name: 'Flash sale', sendState: 'sending', stats: noRecipients }),
        broadcast({
          id: testId(4),
          name: 'Held sale',
          sendState: 'sending',
          holdReason: 'no_integration',
          stats: noRecipients,
        }),
      ],
    ],
  ])
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      const order = new URL(request.url).searchParams.get('order')
      return HttpResponse.json({ items: answerOf(byOrder, order), totalItems: 2 })
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const rows = screen.getByRole('row')
  await expect
    .poll(() => rows.elements().map((tr) => tr.querySelector('td')?.textContent.trim() ?? null))
    .toEqual([null, 'Flash sale', 'Held sale'])
  const cells = (index: number) =>
    [...(rows.elements()[index]?.querySelectorAll('td') ?? [])].map((td) => td.textContent.trim())
  expect(cells(1)).toEqual(['Flash sale', 'Email', 'Sending', '-', '-', '-'])
  expect(cells(2)).toEqual(['Held sale', 'Email', 'SendingOn hold', '-', '-', '-'])
})

test('a Broadcast going or gone out links to the report of its Channel, whichever it is', async () => {
  const channels = Object.values(BroadcastChannel)
  // One sent and one sending Broadcast of each Channel, named after it.
  const byOrder = new Map<string | null, ReturnType<typeof broadcast>[]>([
    [
      'sentLatest',
      channels.map((channel, index) =>
        broadcast({
          id: testId(10 + index),
          name: `Sent ${channel}`,
          sendState: 'sent',
          channel,
          sentAt: '2026-10-27T08:09:00Z',
        }),
      ),
    ],
    [
      'scheduledSoonest',
      channels.map((channel, index) =>
        broadcast({
          id: testId(20 + index),
          name: `Sending ${channel}`,
          sendState: 'sending',
          channel,
        }),
      ),
    ],
  ])
  worker.use(
    http.get<{ workspaceId: string }>(getSiteBroadcastsListUrl(':workspaceId'), ({ request }) => {
      const order = new URL(request.url).searchParams.get('order')
      return HttpResponse.json({ items: answerOf(byOrder, order), totalItems: channels.length })
    }),
  )

  const { screen, router } = await renderWithRouter(<OverviewPage />, mount)

  const report = (channel: BroadcastChannel, id: string) =>
    router.buildLocation({
      to: broadcastRoutes[channel].report,
      params: { workspaceId: '101', broadcastId: id },
    }).href
  await Promise.all(
    channels.map(async (channel, index) => {
      await expect
        .element(screen.getByRole('link', { name: `Sent ${channel}` }))
        .toHaveAttribute('href', report(channel, testId(10 + index)))
      await expect
        .element(screen.getByRole('link', { name: `Sending ${channel}` }))
        .toHaveAttribute('href', report(channel, testId(20 + index)))
    }),
  )
})

test('a new Workspace sees what to do and no wall of zeros', async () => {
  // No Integration and nothing sent: the overview answers no row and no Contact.
  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Nothing sent yet', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByText(/Start with a broadcast, or an automation/))
    .toBeInTheDocument()
  await expect.element(screen.getByText(/active automation/)).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Create', exact: true }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Add broadcast' }))
    .toHaveAttribute('href', '/workspaces/101/broadcasts')
  await expect
    .element(screen.getByRole('menuitem', { name: 'Add automation' }))
    .toHaveAttribute('href', '/workspaces/101/automations')
  await expect.element(screen.getByText('Last 30 days')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Channels', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Contacts', { exact: true })).not.toBeInTheDocument()
})

test('setup from an empty Workspace opens the shared sending provider picker', async () => {
  worker.use(
    getSiteSetupChecklistGetMockHandler({ ...pending, senders: [] }),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['integrations:manage'] })]),
    getSiteConnectionsCatalogMockHandler([
      siteProvider({
        providerId: 'smtp',
        displayName: 'SMTP',
        description: '',
        documentationUrl: '',
        categories: ['email'],
        capabilities: ['emailSend'],
        setup: 'accountSchema',
        accountSchema: '',
        logoHash: '',
      }),
    ]),
    getSiteConnectionsListMockHandler([]),
    getSiteIntegrationsListMockHandler([]),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)
  await screen.getByRole('button', { name: 'Start setup' }).click()
  const modal = screen.getByRole('dialog')
  await expect.element(modal.getByRole('heading', { name: 'Email' })).toBeVisible()
  // The picker only picks: a Provider is a link to its page.
  const smtp = modal.getByRole('link', { name: /^SMTP/ })
  await expect.element(smtp).toBeVisible()
  expect(linkTarget(smtp.element()).path).toBe(
    '/workspaces/101/settings/sending-providers/smtp/accounts/new',
  )
})

// Emailed and texted: a row each, linked to its report, with the totals of the counts.
const sentByEmailAndSMS: SiteAnalyticsOverview = {
  ...overview,
  contacts: { total: 120 },
  current: { ...period, newContacts: 7 },
  channels: [
    row(
      'email',
      { sent: 100, tracked: 80, clicked: 20, clickRate: 0.25, unsubscribed: 3 },
      { sent: 50, tracked: 40, clicked: 4, clickRate: 0.1, unsubscribed: 1 },
    ),
    row('sms', { sent: 30, tracked: 10, clicked: 1, clickRate: 0.1, unsubscribed: 1 }),
  ],
  totals: {
    current: { sent: 130, tracked: 90, clicked: 21, unsubscribed: 4 },
    previous: { sent: 50, tracked: 40, clicked: 4, unsubscribed: 1 },
  },
}

test('the period shows a row per Channel, each figure with the previous period and the change since', async () => {
  worker.use(getSiteAnalyticsOverviewMockHandler(sentByEmailAndSMS))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const email = screen.getByRole('row', { name: /^Email/ })
  const sms = screen.getByRole('row', { name: /^SMS/ })
  const totals = screen.getByRole('row', { name: /^Total/ })
  await expect.element(email.getByText('100', { exact: true })).toBeInTheDocument()
  await expect.element(email.getByText('25%', { exact: true })).toBeInTheDocument()
  await expect.element(sms.getByText('30', { exact: true })).toBeInTheDocument()
  await expect.element(sms.getByText('10%', { exact: true })).toBeInTheDocument()
  // The totals of the counts carry no rate.
  await expect.element(totals.getByText('130', { exact: true })).toBeInTheDocument()
  await expect.element(totals.getByText('21', { exact: true })).toBeInTheDocument()
  // A rate is a figure of its own, "25%"; the changes under the counts are in parentheses.
  await expect.element(totals.getByText(/^[\d.]+%$/)).not.toBeInTheDocument()
  await expect.element(screen.getByRole('row', { name: /^Telegram/ })).not.toBeInTheDocument()
  await expect
    .element(email.getByRole('link', { name: 'Email' }))
    .toHaveAttribute('href', '/workspaces/101/analytics/email?range=30d')
  await expect
    .element(sms.getByRole('link', { name: 'SMS' }))
    .toHaveAttribute('href', '/workspaces/101/analytics/sms?range=30d')
  await expectAccessible()

  // The send cohort's size is the Channel report's: the table has no tracked column.
  await expect
    .element(screen.getByRole('columnheader', { name: 'Tracked' }))
    .not.toBeInTheDocument()
  await expect.element(email.getByText('80', { exact: true })).not.toBeInTheDocument()

  // Each figure of a row shows the previous period and the change since.
  await Promise.all(
    ['50 (+100%)', '4 (+400%)', '10% (+15 pp)', '1 (+200%)'].map(async (previous) =>
      expect.element(email.getByText(previous, { exact: true })).toBeInTheDocument(),
    ),
  )
  await expect.element(totals.getByText('50 (+160%)', { exact: true })).toBeInTheDocument()
  // A click rate is over the tracked messages: with none in the previous period, there is no rate
  // to compare with.
  await expect.element(sms.getByText('0%', { exact: true }).first()).toBeInTheDocument()
  await expect.element(sms.getByText(/ pp\)$/)).not.toBeInTheDocument()

  // The overview shows no open rate, no delivery and no Sending domain rate.
  await expect.element(screen.getByText('Open rate')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Delivered')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Bounced')).not.toBeInTheDocument()
  await expect.element(screen.getByText(/Complaint rate/)).not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Deliverability' })).not.toBeInTheDocument()

  // The Contacts card shows the number of Contacts and the new ones of the period.
  await expect
    .element(screen.getByRole('link', { name: '120', exact: true }))
    .toHaveAttribute('href', '/workspaces/101/contacts')
  const label = screen.getByText('New contacts', { exact: true })
  await expect.element(label).toBeVisible()
  expect(label.element().parentElement?.textContent).toMatch(/^New contacts7Previous 30 days: 0/)
})

test('a Channel with an Integration and nothing sent shows its row of zeros', async () => {
  worker.use(getSiteAnalyticsOverviewMockHandler({ ...overview, channels: [row('telegram')] }))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const telegram = screen.getByRole('row', { name: /^Telegram/ })
  await expect.element(screen.getByText('Channels', { exact: true })).toBeInTheDocument()
  // The click rate and, under it, the one of the period before.
  await expect.element(telegram.getByText('0%', { exact: true }).first()).toBeInTheDocument()
  await expect.element(telegram.getByText('0%', { exact: true }).nth(1)).toBeInTheDocument()
  await expect.element(screen.getByText('Last 30 days')).toBeInTheDocument()
})

test('the Contacts card shows the new Contacts by source and links to the report', async () => {
  worker.use(
    getSiteAnalyticsOverviewMockHandler({
      ...overview,
      contacts: { total: 120 },
      current: { ...period, newContacts: 5 },
    }),
    getSiteAnalyticsNewPeopleMockHandler({
      total: 5,
      timeseries: [
        {
          date: '2026-10-30',
          manual: 0,
          api: 1,
          tracker: 0,
          eventSource: 0,
          dataSource: 0,
          import: 2,
        },
        {
          date: '2026-10-31',
          manual: 0,
          api: 2,
          tracker: 0,
          eventSource: 0,
          dataSource: 0,
          import: 0,
        },
      ],
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const label = screen.getByText('New contacts', { exact: true })
  await expect.element(label).toBeVisible()
  const contacts = label.element().closest('section')
  expect(contacts?.textContent).toMatch(/API\s*3/)
  expect(contacts?.textContent).toMatch(/CSV import\s*2/)
  await expect
    .element(screen.getByRole('link', { name: 'New people' }))
    .toHaveAttribute('href', '/workspaces/101/analytics/new-people?range=30d')
  await expectAccessible()
})

test('revenue compares the total, the credited share and the orders with the previous period', async () => {
  worker.use(
    getSiteAnalyticsRevenueMockHandler(
      withRevenue(
        { total: 123456, credited: 30864, orders: 17, creditedOrders: 5 },
        { total: 61728, credited: 30864, orders: 0, creditedOrders: 0 },
      ),
    ),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Previous 30 days: $617.28 (+100%)')).toBeInTheDocument()
  await expect.element(screen.getByText('Previous 30 days: 50% (-25 pp)')).toBeInTheDocument()
  await expect.element(screen.getByText('Previous 30 days: 0', { exact: true })).toBeInTheDocument()
})

test('revenue shows the total, the credited share and the orders in the Reporting currency', async () => {
  worker.use(
    getSiteAnalyticsRevenueMockHandler(
      withRevenue({ total: 123456, credited: 30864, orders: 17, creditedOrders: 5 }),
    ),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('$1,234.56')).toBeInTheDocument()
  await expect.element(screen.getByText('25%')).toBeInTheDocument()
  await expect.element(screen.getByText('17', { exact: true })).toBeInTheDocument()
})

// earned is a Revenue per recipient in USD of the given revenue over the given tracked messages.
const earned = (amount: number, trackedMessages: number) => ({
  reportingCurrency: 'USD' as const,
  amount,
  trackedMessages,
  value: amount / trackedMessages,
  creditClosesAt: null,
})

test('the Channels show the revenue credited through each, with the previous period', async () => {
  worker.use(
    getSiteAnalyticsRevenueMockHandler(
      withRevenue(
        {
          total: 123456,
          credited: 40000,
          orders: 17,
          creditedOrders: 5,
          creditedByChannel: [
            { channel: 'email', credited: 25000, creditedOrders: 3 },
            { channel: 'telegram', credited: 0, creditedOrders: 0 },
            { channel: 'sms', credited: 15000, creditedOrders: 2 },
          ],
        },
        {
          total: 50000,
          credited: 20000,
          orders: 4,
          creditedOrders: 1,
          creditedByChannel: [
            { channel: 'email', credited: 0, creditedOrders: 0 },
            { channel: 'telegram', credited: 20000, creditedOrders: 1 },
            { channel: 'sms', credited: 0, creditedOrders: 0 },
          ],
        },
      ),
    ),
  )

  worker.use(
    getSiteAnalyticsOverviewMockHandler({
      ...sentByEmailAndSMS,
      channels: [
        row(
          'email',
          {
            sent: 100,
            tracked: 80,
            clicked: 20,
            clickRate: 0.25,
            unsubscribed: 3,
            revenuePerRecipient: earned(24000, 80),
          },
          {
            sent: 50,
            tracked: 40,
            clicked: 4,
            clickRate: 0.1,
            unsubscribed: 1,
            revenuePerRecipient: earned(2000, 40),
          },
        ),
        row('sms', { sent: 30, tracked: 10, clicked: 1, clickRate: 0.1, unsubscribed: 1 }),
      ],
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const email = screen.getByRole('row', { name: /^Email/ })
  const sms = screen.getByRole('row', { name: /^SMS/ })
  const totals = screen.getByRole('row', { name: /^Total/ })
  // A row leads with its revenue.
  await expect
    .element(screen.getByRole('row', { name: /^Channel Revenue/ }))
    .toHaveTextContent('ChannelRevenueRevenue per recipientSentClickedClick rateUnsubscribed')
  // The Revenue per recipient of the send cohort, with the previous period's under it.
  await expect.element(email.getByText('$3.00', { exact: true })).toBeInTheDocument()
  await expect.element(email.getByText('$0.50', { exact: true })).toBeInTheDocument()
  // With no tracked message there is no figure, never a zero.
  await expect.element(sms.getByText('-', { exact: true }).first()).toBeInTheDocument()
  await expect.element(email.getByText('$250.00', { exact: true })).toBeInTheDocument()
  // Nothing was credited through email before: there is no change to show.
  await expect.element(email.getByText('$0.00', { exact: true })).toBeInTheDocument()
  await expect.element(sms.getByText('$150.00', { exact: true })).toBeInTheDocument()
  // The total is everything credited, the Channel without a row included.
  await expect.element(totals.getByText('$400.00', { exact: true })).toBeInTheDocument()
  await expect.element(totals.getByText('$200.00 (+100%)', { exact: true })).toBeInTheDocument()
  await expectAccessible()
})

test('a Workspace that never sent an Order has no revenue column', async () => {
  worker.use(
    getSiteAnalyticsOverviewMockHandler(sentByEmailAndSMS),
    getSiteAnalyticsRevenueMockHandler({ ...revenue, firstOrderAt: null }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const email = screen.getByRole('row', { name: /^Email/ })
  await expect.element(email).toBeInTheDocument()
  await expect.element(email.getByText(/\$/)).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('columnheader', { name: 'Revenue per recipient' }))
    .not.toBeInTheDocument()
})

test('a new period keeps the figures on screen until its own are in', async () => {
  const held = Promise.withResolvers<undefined>()
  worker.use(
    // The overview of the default period answers at once, the one of 90 days once held is resolved.
    http.get<{ workspaceId: string }>(
      getSiteAnalyticsOverviewUrl(':workspaceId'),
      async ({ request }) => {
        await answerOf(
          new Map([
            ['30d', Promise.resolve(undefined)],
            ['90d', held.promise],
          ]),
          new URL(request.url).searchParams.get('range'),
        )
        return HttpResponse.json(sentByEmailAndSMS)
      },
    ),
  )
  const { screen, router } = await renderWithRouter(<OverviewPage />, mount)
  await expect.element(screen.getByRole('row', { name: /^Email/ })).toBeInTheDocument()

  await screen.getByText('Last 90 days').click()

  // The page does not fall back to the skeleton, which would shrink it and lose the scroll.
  await expect.poll(() => router.state.location.searchStr).toBe('?range=90d')
  await expect.element(screen.getByRole('row', { name: /^Email/ })).toBeInTheDocument()
  held.resolve(undefined)
  await expect
    .element(screen.getByText('Under each figure: the previous 90 days and the change since'))
    .toBeInTheDocument()
})

test('the period of the URL is the one sent to the server', async () => {
  const ranges: (string | null)[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAnalyticsRevenueUrl(':workspaceId'), ({ request }) => {
      ranges.push(new URL(request.url).searchParams.get('range'))
      return HttpResponse.json(revenue)
    }),
  )

  await renderWithRouter(<OverviewPage />, withSearch(base, { range: '7d' }))

  await expect.poll(() => ranges).toEqual([SiteAnalyticsRange['7d']])
})

test('picking a period puts it in the URL', async () => {
  worker.use(getSiteAnalyticsOverviewMockHandler({ ...overview, contacts: { total: 3 } }))
  const { screen, router } = await renderWithRouter(<OverviewPage />, mount)

  await screen.getByText('Last 90 days').click()

  await expect
    .poll(() => router.state.location.search)
    .toEqual({ range: SiteAnalyticsRange['90d'] })
  expect(router.state.location.pathname).toBe(base.initialPath)
})

test('the page reads one overview for its period, and the new people with it, not after it', async () => {
  const reads: string[] = []
  const held = Promise.withResolvers<undefined>()
  worker.use(
    http.get<{ workspaceId: string }>(
      getSiteAnalyticsOverviewUrl(':workspaceId'),
      async ({ request }) => {
        reads.push(`overview ${new URL(request.url).searchParams.get('range')}`)
        await held.promise
        return HttpResponse.json({ ...overview, contacts: { total: 3 } })
      },
    ),
    http.get<{ workspaceId: string }>(getSiteAnalyticsNewPeopleUrl(':workspaceId'), () => {
      reads.push('new people')
      return HttpResponse.json({ total: 0, timeseries: [] })
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, withSearch(base, { range: '7d' }))

  // While the overview is still out, the independent read of the new people has started.
  await expect.poll(() => reads).toContain('new people')
  held.resolve(undefined)
  await expect.element(screen.getByText('New contacts', { exact: true })).toBeVisible()
  expect(reads.filter((read) => read.startsWith('overview'))).toEqual(['overview 7d'])
})

test('the default period is the absent param: opened bare, the URL stays bare, and picking it back clears it', async () => {
  const ranges: (string | null)[] = []
  worker.use(
    getSiteAnalyticsOverviewMockHandler({ ...overview, contacts: { total: 3 } }),
    http.get<{ workspaceId: string }>(getSiteAnalyticsRevenueUrl(':workspaceId'), ({ request }) => {
      ranges.push(new URL(request.url).searchParams.get('range'))
      return HttpResponse.json(revenue)
    }),
  )
  const { screen, router } = await renderWithRouter(<OverviewPage />, base)

  await expect.poll(() => ranges).toEqual([SiteAnalyticsRange['30d']])
  expect(router.state.location.searchStr).toBe('')

  await screen.getByText('Last 90 days').click()
  await expect.poll(() => router.state.location.searchStr).toBe('?range=90d')
  await screen.getByText('Last 30 days').click()

  await expect.poll(() => router.state.location.searchStr).toBe('')
})

test('a Workspace that never sent an Order has no revenue block, whatever its currency', async () => {
  worker.use(getSiteAnalyticsRevenueMockHandler({ ...revenue, firstOrderAt: null }))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Sends', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Revenue', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Total revenue')).not.toBeInTheDocument()
})

test('orders in another currency are named with the way to change the currency', async () => {
  worker.use(
    getSiteAnalyticsRevenueMockHandler(
      withRevenue({ otherCurrencyOrders: [{ currency: 'EUR', orders: 3 }] }),
    ),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect
    .element(screen.getByText(/3 orders in EUR are not counted: revenue is summed in USD/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Change the reporting currency' }))
    .toHaveAttribute('href', '/workspaces/101/settings')
})

test('revenue is shown beside an unfinished checklist too', async () => {
  worker.use(getSiteSetupChecklistGetMockHandler(pending))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Set up your workspace')).toBeInTheDocument()
  await expect.element(screen.getByText('Revenue', { exact: true })).toBeInTheDocument()
})
