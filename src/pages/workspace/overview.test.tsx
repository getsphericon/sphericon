import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteAnalyticsNewPeople,
  handleSiteAnalyticsOverview,
  handleSiteAnalyticsRevenue,
  handleSiteAttentionGet,
  handleSiteBroadcastsList,
  handleSiteSendingDomainsList,
  handleSiteSetupChecklistGet,
} from '../../generated/site/msw.gen.ts'
import { BroadcastChannel, SiteAnalyticsRange } from '../../generated/site/types.gen.ts'
import type {
  SiteAnalyticsChannelFigures,
  SiteAnalyticsChannelPoint,
  SiteAnalyticsOverview,
  SiteAnalyticsOverviewChannel,
  SiteAnalyticsPeriod,
  SiteAnalyticsRevenue,
  SiteAnalyticsRevenuePeriod,
  SiteBroadcastSummary,
} from '../../generated/site/types.gen.ts'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { broadcastSummary, page, SUMMARY_FIGURES, testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { OverviewPage } from './overview.tsx'

const finished = {
  steps: {
    integration: 'done',
    sendingDomain: 'done',
    contact: 'done',
    sentEmail: 'done',
  },
  completedAt: '2026-10-01T10:00:00Z',
} as const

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
  b: Pick<SiteBroadcastSummary, 'status'> & Partial<SiteBroadcastSummary>,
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

// about is a Sending domain an item is about, for an item that stands for one failure.
const about = (id: string, name: string) => ({
  subject: { type: 'sendingDomain' as const, id, name },
  count: 1,
})

// The overview as its link opens it: no period in the URL, so the default one.
const mount = base

beforeEach(() => {
  worker.use(
    handleSiteBroadcastsList({ body: page([]) }),
    handleSiteAnalyticsOverview({ body: overview }),
    handleSiteSetupChecklistGet({ body: finished }),
    handleSiteAnalyticsRevenue({ body: revenue }),
    handleSiteAttentionGet({ body: { items: [] } }),
    handleSiteAnalyticsNewPeople({ body: { total: 0, timeseries: [] } }),
  )
})

// dmarc is an item about a Sending domain without DMARC, a kind the page says once for all of them.
const dmarc = (id: string, name: string) => ({
  kind: 'sendingDomainNotBulkReady' as const,
  severity: 'degraded' as const,
  since: null,
  holdReason: null,
  abuse: null,
  estimatedCompletionAt: null,
  ...about(id, name),
})

test('nothing that needs attention says nothing about it', async () => {
  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByRole('heading', { level: 1, name: 'Overview' })).toBeVisible()
  await expectAccessible()

  await expect.element(screen.getByText('Sends', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText(/need.* your attention/)).not.toBeInTheDocument()
})

test('open items are one alert that counts the rows of the page and links to it', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          dmarc(testId(1), 'mail.acme.com'),
          dmarc(testId(2), 'news.acme.com'),
          dmarc(testId(3), 'shop.acme.com'),
          {
            kind: 'enrollmentsFailed',
            severity: 'notice',
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            subject: { type: 'automation', id: testId(4), name: 'Welcome series' },
            count: 2,
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const alert = screen.getByRole('alert')
  await expect.element(alert.getByText('2 things need your attention')).toBeVisible()
  await expect
    .element(alert.getByRole('link', { name: 'Review' }))
    .toHaveAttribute('href', '/workspaces/101/attention')
  await expect.element(screen.getByText(/mail.acme.com/)).not.toBeInTheDocument()
  await expectAccessible()
})

test('items of one grouped kind count one', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          dmarc(testId(1), 'mail.acme.com'),
          dmarc(testId(2), 'news.acme.com'),
          dmarc(testId(3), 'shop.acme.com'),
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect
    .element(screen.getByRole('alert').getByText('1 thing needs your attention'))
    .toBeVisible()
})

test('a failed read of what needs attention leaves the overview as it is', async () => {
  worker.use(handleSiteAttentionGet(() => problem(500)))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Sends', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText(/attention/)).not.toBeInTheDocument()
})

test('an unfinished checklist is shown with its steps', async () => {
  worker.use(
    handleSiteSendingDomainsList({
      body: page([]),
    }),
    handleSiteSetupChecklistGet({
      body: {
        completedAt: null,
        steps: {
          integration: 'done',
          sendingDomain: 'pending',
          contact: 'todo',
          sentEmail: 'todo',
        },
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Set up Sphericon')).toBeInTheDocument()
  await expect.element(screen.getByText('Waiting for DNS')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open Sending domains' }))
    .toHaveAttribute('href', '/workspaces/101/settings/domains')
  await expect
    .element(screen.getByRole('link', { name: 'Connect Twilio' }))
    .toHaveAttribute('href', '/workspaces/101/settings/sms')
})

test('a finished checklist is not shown', async () => {
  worker.use(handleSiteSetupChecklistGet({ body: finished }))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Set up Sphericon')).not.toBeInTheDocument()
})

test('one table lists what is going out soonest first, then what went out last with its click rate', async () => {
  const asked: string[] = []
  const byOrder = new Map<string | null, ReturnType<typeof broadcast>[]>([
    ['sentLatest', [broadcast({ status: 'sent', sentAt: '2026-10-27T08:09:00Z' })]],
    [
      'scheduledSoonest',
      [
        broadcast({ id: testId(3), name: 'Flash sale', status: 'sending' }),
        broadcast({
          id: testId(2),
          name: 'Autumn sale',
          status: 'scheduled',
          scheduledAt: '2026-11-03T09:00:00Z',
        }),
      ],
    ],
  ])
  worker.use(
    handleSiteBroadcastsList(({ request }) => {
      const query = new URL(request.url).searchParams
      asked.push(`${query.getAll('status').join('+')} by ${query.get('order')}`)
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

test.each(Object.values(BroadcastChannel))(
  'a Broadcast going or gone out links to the report of its Channel, %s',
  async (channel) => {
    const byOrder = new Map<string | null, ReturnType<typeof broadcast>[]>([
      ['sentLatest', [broadcast({ status: 'sent', channel, sentAt: '2026-10-27T08:09:00Z' })]],
      [
        'scheduledSoonest',
        [broadcast({ id: testId(2), name: 'Flash sale', status: 'sending', channel })],
      ],
    ])
    worker.use(
      handleSiteBroadcastsList(({ request }) => {
        const order = new URL(request.url).searchParams.get('order')
        return HttpResponse.json({ items: answerOf(byOrder, order), totalItems: 1 })
      }),
    )

    const { screen, router } = await renderWithRouter(<OverviewPage />, mount)

    const report = (id: string) =>
      router.buildLocation({
        to: broadcastRoutes[channel].report,
        params: { workspaceId: '101', broadcastId: id },
      }).href
    await expect
      .element(screen.getByRole('link', { name: 'Spring launch' }))
      .toHaveAttribute('href', report(testId(1)))
    await expect
      .element(screen.getByRole('link', { name: 'Flash sale' }))
      .toHaveAttribute('href', report(testId(2)))
  },
)

test('a new Workspace sees what to do and no wall of zeros', async () => {
  // No Integration and nothing sent: the overview answers no row and no Contact.
  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText(/Nothing has gone out yet/)).toBeInTheDocument()
  await expect.element(screen.getByRole('table')).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Add broadcast' }))
    .toHaveAttribute('href', '/workspaces/101/broadcasts')
  await expect
    .element(screen.getByRole('link', { name: 'Add automation' }))
    .toHaveAttribute('href', '/workspaces/101/automations')
  await expect.element(screen.getByText('Last 30 days')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Channels', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Contacts', { exact: true })).not.toBeInTheDocument()
})

test('the contact step offers every way to add one and no single page', async () => {
  worker.use(
    handleSiteSetupChecklistGet({
      body: {
        completedAt: null,
        steps: {
          integration: 'done',
          sendingDomain: 'done',
          contact: 'todo',
          sentEmail: 'todo',
        },
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Add your first Contact')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Install the tracker' }))
    .toHaveAttribute('href', '/workspaces/101/settings/tracking')
  await expect
    .element(screen.getByRole('link', { name: 'Use the API' }))
    .toHaveAttribute('href', '/workspaces/101/settings/api-keys')
  await expect
    .element(screen.getByRole('link', { name: 'Add one by hand' }))
    .toHaveAttribute('href', '/workspaces/101/contacts')
})

test('a done contact step offers no action', async () => {
  worker.use(
    handleSiteSetupChecklistGet({
      body: {
        completedAt: null,
        steps: {
          integration: 'todo',
          sendingDomain: 'todo',
          contact: 'done',
          sentEmail: 'todo',
        },
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Add your first Contact')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Install the tracker' }))
    .not.toBeInTheDocument()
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

test('the period shows a row per Channel and the totals of the counts with no rate', async () => {
  worker.use(handleSiteAnalyticsOverview({ body: sentByEmailAndSMS }))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const email = screen.getByRole('row', { name: /^Email/ })
  const sms = screen.getByRole('row', { name: /^SMS/ })
  const totals = screen.getByRole('row', { name: /^Total/ })
  await expect.element(email.getByText('100', { exact: true })).toBeInTheDocument()
  await expect.element(email.getByText('25%', { exact: true })).toBeInTheDocument()
  await expect.element(sms.getByText('30', { exact: true })).toBeInTheDocument()
  await expect.element(sms.getByText('10%', { exact: true })).toBeInTheDocument()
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
})

test('a Channel with an Integration and nothing sent shows its row of zeros', async () => {
  worker.use(handleSiteAnalyticsOverview({ body: { ...overview, channels: [row('telegram')] } }))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const telegram = screen.getByRole('row', { name: /^Telegram/ })
  await expect.element(screen.getByText('Channels', { exact: true })).toBeInTheDocument()
  // The click rate and, under it, the one of the period before.
  await expect.element(telegram.getByText('0%', { exact: true }).first()).toBeInTheDocument()
  await expect.element(telegram.getByText('0%', { exact: true }).nth(1)).toBeInTheDocument()
  await expect.element(screen.getByText('Last 30 days')).toBeInTheDocument()
})

test('the overview shows no open rate, no delivery and no Sending domain rate', async () => {
  worker.use(handleSiteAnalyticsOverview({ body: sentByEmailAndSMS }))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByRole('row', { name: /^Email/ })).toBeInTheDocument()
  await expect.element(screen.getByText('Open rate')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Delivered')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Bounced')).not.toBeInTheDocument()
  await expect.element(screen.getByText(/Complaint rate/)).not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Deliverability' })).not.toBeInTheDocument()
})

test('each figure of a row shows the previous period and the change since', async () => {
  worker.use(handleSiteAnalyticsOverview({ body: sentByEmailAndSMS }))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  // The table names the period once, and each cell shows only its figure and the change.
  await expect
    .element(screen.getByText('Under each figure: the previous 30 days and the change since'))
    .toBeVisible()
  const email = screen.getByRole('row', { name: /^Email/ })
  await Promise.all(
    ['50 (+100%)', '40 (+100%)', '4 (+400%)', '10% (+15 pp)', '1 (+200%)'].map(async (previous) =>
      expect.element(email.getByText(previous, { exact: true })).toBeInTheDocument(),
    ),
  )
  await expect
    .element(screen.getByRole('row', { name: /^Total/ }).getByText('50 (+160%)', { exact: true }))
    .toBeInTheDocument()
})

// A click rate is over the tracked messages: with none in the previous period, there is no rate
// to compare with.
test('a click rate the previous period tracked nothing for shows no change', async () => {
  worker.use(handleSiteAnalyticsOverview({ body: sentByEmailAndSMS }))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const sms = screen.getByRole('row', { name: /^SMS/ })
  await expect.element(sms.getByText('0%', { exact: true }).first()).toBeInTheDocument()
  await expect.element(sms.getByText(/ pp\)$/)).not.toBeInTheDocument()
})

test('the Contacts card shows the new Contacts by source and links to the report', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: {
        ...overview,
        contacts: { total: 120 },
        current: { ...period, newContacts: 5 },
      },
    }),
    handleSiteAnalyticsNewPeople({
      body: {
        total: 5,
        timeseries: [
          { date: '2026-10-30', manual: 0, api: 1, tracker: 0, import: 2 },
          { date: '2026-10-31', manual: 0, api: 2, tracker: 0, import: 0 },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  // Each source with its count over the period, in the order of the report's legend.
  const label = screen.getByText('New contacts', { exact: true })
  await expect.element(label).toBeVisible()
  expect(label.element().closest('section')?.textContent).toMatch(/API3CSV import2/)
  await expect
    .element(screen.getByRole('link', { name: 'New people' }))
    .toHaveAttribute('href', '/workspaces/101/analytics/new-people?range=30d')
  await expectAccessible()
})

test('the Contacts card shows the number of Contacts and the new ones of the period', async () => {
  worker.use(handleSiteAnalyticsOverview({ body: sentByEmailAndSMS }))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect
    .element(screen.getByRole('link', { name: '120', exact: true }))
    .toHaveAttribute('href', '/workspaces/101/contacts')
  const label = screen.getByText('New contacts', { exact: true })
  await expect.element(label).toBeVisible()
  expect(label.element().parentElement?.textContent).toMatch(/^New contacts7Previous 30 days: 0/)
})

test('revenue compares the total, the credited share and the orders with the previous period', async () => {
  worker.use(
    handleSiteAnalyticsRevenue({
      body: withRevenue(
        { total: 123456, credited: 30864, orders: 17, creditedOrders: 5 },
        { total: 61728, credited: 30864, orders: 0, creditedOrders: 0 },
      ),
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Previous 30 days: $617.28 (+100%)')).toBeInTheDocument()
  await expect.element(screen.getByText('Previous 30 days: 50% (-25 pp)')).toBeInTheDocument()
  await expect.element(screen.getByText('Previous 30 days: 0', { exact: true })).toBeInTheDocument()
})

test('revenue shows the total, the credited share and the orders in the Reporting currency', async () => {
  worker.use(
    handleSiteAnalyticsRevenue({
      body: withRevenue({ total: 123456, credited: 30864, orders: 17, creditedOrders: 5 }),
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('$1,234.56')).toBeInTheDocument()
  await expect.element(screen.getByText('25%')).toBeInTheDocument()
  await expect.element(screen.getByText('17', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByText(/orders sent to Sphericon, not of your shop/))
    .toBeInTheDocument()
})

test('revenue shows the part credited through each Channel, with the previous period', async () => {
  worker.use(
    handleSiteAnalyticsRevenue({
      body: withRevenue(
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
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const email = screen.getByRole('article', { name: 'Credited through Email' })
  const telegram = screen.getByRole('article', { name: 'Credited through Telegram' })
  const sms = screen.getByRole('article', { name: 'Credited through SMS' })
  await expect.element(email.getByText('$250.00')).toBeInTheDocument()
  await expect.element(email.getByText('3 orders')).toBeInTheDocument()
  await expect.element(email.getByText('Previous 30 days: $0.00')).toBeInTheDocument()
  await expect.element(telegram.getByText('$0.00', { exact: true })).toBeInTheDocument()
  await expect.element(telegram.getByText('Previous 30 days: $200.00 (-100%)')).toBeInTheDocument()
  await expect.element(sms.getByText('$150.00')).toBeInTheDocument()
  await expect.element(sms.getByText('2 orders')).toBeInTheDocument()
  await expectAccessible()
})

test('the period of the URL is the one sent to the server', async () => {
  const ranges: (string | null)[] = []
  worker.use(
    handleSiteAnalyticsRevenue(({ request }) => {
      ranges.push(new URL(request.url).searchParams.get('range'))
      return HttpResponse.json(revenue)
    }),
  )

  await renderWithRouter(<OverviewPage />, withSearch(base, { range: '7d' }))

  await expect.poll(() => ranges).toEqual([SiteAnalyticsRange['7D']])
})

test('picking a period puts it in the URL', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: { ...overview, contacts: { total: 3 } },
    }),
  )
  const { screen, router } = await renderWithRouter(<OverviewPage />, mount)

  await screen.getByText('Last 90 days').click()

  await expect
    .poll(() => router.state.location.search)
    .toEqual({ range: SiteAnalyticsRange['90D'] })
  expect(router.state.location.pathname).toBe(base.initialPath)
})

test('the default period is the absent param: opened bare, the URL stays bare, and picking it back clears it', async () => {
  const ranges: (string | null)[] = []
  worker.use(
    handleSiteAnalyticsOverview({
      body: { ...overview, contacts: { total: 3 } },
    }),
    handleSiteAnalyticsRevenue(({ request }) => {
      ranges.push(new URL(request.url).searchParams.get('range'))
      return HttpResponse.json(revenue)
    }),
  )
  const { screen, router } = await renderWithRouter(<OverviewPage />, base)

  await expect.poll(() => ranges).toEqual([SiteAnalyticsRange['30D']])
  expect(router.state.location.searchStr).toBe('')

  await screen.getByText('Last 90 days').click()
  await expect.poll(() => router.state.location.searchStr).toBe('?range=90d')
  await screen.getByText('Last 30 days').click()

  await expect.poll(() => router.state.location.searchStr).toBe('')
})

test('a Workspace that never sent an Order has no revenue block, whatever its currency', async () => {
  worker.use(handleSiteAnalyticsRevenue({ body: { ...revenue, firstOrderAt: null } }))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Sends', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Revenue', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Total revenue')).not.toBeInTheDocument()
})

test('orders in another currency are named with the way to change the currency', async () => {
  worker.use(
    handleSiteAnalyticsRevenue({
      body: withRevenue({ otherCurrencyOrders: [{ currency: 'EUR', orders: 3 }] }),
    }),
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
  worker.use(
    handleSiteSetupChecklistGet({
      body: {
        completedAt: null,
        steps: {
          integration: 'done',
          sendingDomain: 'done',
          contact: 'todo',
          sentEmail: 'todo',
        },
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Set up Sphericon')).toBeInTheDocument()
  await expect.element(screen.getByText('Revenue', { exact: true })).toBeInTheDocument()
})
