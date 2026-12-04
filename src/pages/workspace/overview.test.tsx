import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteAnalyticsOverview,
  handleSiteAnalyticsRevenue,
  handleSiteAttentionGet,
  handleSiteBroadcastsList,
  handleSiteSendingDomainsList,
  handleSiteSetupChecklistGet,
} from '../../generated/site/msw.gen.ts'
import { SiteAnalyticsRange } from '../../generated/site/types.gen.ts'
import type {
  SiteAnalyticsOverview,
  SiteAnalyticsPeriod,
  SiteAnalyticsRevenue,
  SiteAnalyticsRevenuePeriod,
  SiteAnalyticsSending,
  SiteBroadcastResource,
} from '../../generated/site/types.gen.ts'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { openFigure, page, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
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
const noSends: SiteAnalyticsSending = {
  broadcast: 0,
  automation: 0,
  transactional: 0,
  delivered: 0,
  bounced: 0,
  complained: 0,
}
const period: SiteAnalyticsPeriod = {
  from: '2026-10-02',
  to: '2026-10-31',
  sending: noSends,
  email: {
    sentCount: 0,
    openedCount: openFigure(0),
    machineOpenedCount: openFigure(3),
    eventsRetentionDays: 15,
    clickedCount: 0,
    untrackedCount: 0,
    openRate: openFigure(0),
    clickRate: 0,
    clickToOpenRate: openFigure(0),
  },
  newContacts: 0,
}
const overview: SiteAnalyticsOverview = {
  contacts: { total: 0, active: 0, unsubscribed: 0 },
  automations: { total: 0, active: 0, runsActive: 0, runsCompleted: 0 },
  current: period,
  previous: { ...period, from: '2026-09-02', to: '2026-10-01' },
  timeseries: [],
  deliverability: { windowHours: 24, domains: [] },
}

const broadcast = (b: Pick<SiteBroadcastResource, 'status'> & Partial<SiteBroadcastResource>) => ({
  id: testId(1),
  name: 'Spring launch',
  subject: 'Spring is here',
  body: '',
  createdAt: '2026-10-27T08:09:00Z',
  stats: {
    recipientsTotal: 100,
    sentCount: 100,
    openedCount: openFigure(38),
    clickedCount: 0,
    unsubscribedCount: 0,
    failedCount: 0,
    deliveredCount: 100,
    bouncedCount: 0,
    complainedCount: 0,
    capturedCount: 0,
    deliveryRate: 1,
    openRate: openFigure(0.38),
    clickRate: 0,
    clickToOpenRate: openFigure(0),
    unsubscribeRate: 0,
    failureRate: 0,
  },
  ...b,
})

// about is an item's object, for an item that stands for one failure.
const about = (id: string, name: string) => ({ subject: { id, name }, count: 1 })

// The overview as its link opens it: no period in the URL, so the default one.
const mount = base

beforeEach(() => {
  worker.use(
    handleSiteBroadcastsList({ body: page([]) }),
    handleSiteAnalyticsOverview({ body: overview }),
    handleSiteSetupChecklistGet({ body: finished }),
    handleSiteAnalyticsRevenue({ body: revenue }),
    handleSiteAttentionGet({ body: { items: [] } }),
  )
})

test('nothing that needs attention shows no block', async () => {
  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByRole('heading', { level: 1, name: 'Overview' })).toBeVisible()
  await expectAccessible()

  await expect.element(screen.getByText('Sends', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Needs attention')).not.toBeInTheDocument()
})

test('broken envelopes explain whether SES rejects mail or falls back', async () => {
  const baseItem = {
    kind: 'sendingDomainEnvelopeBroken',
    since: null,
    holdReason: null,
    abuse: null,
    estimatedCompletionAt: null,
  } as const
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            ...baseItem,
            severity: 'blocked',
            ...about(testId(1), 'bounce.news.test (Production)'),
          },
          { ...baseItem, severity: 'degraded', ...about(testId(2), 'bounce.news.test (Backup)') },
        ],
      },
    }),
  )
  const { screen } = await renderWithRouter(<OverviewPage />, mount)
  await expect.element(screen.getByText(/bounce.news.test \(Production\).*reject/i)).toBeVisible()
  await expect.element(screen.getByText(/bounce.news.test \(Backup\).*fall back/i)).toBeVisible()
})

test('each item says what is wrong and links to where it is fixed', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainVerificationLost',
            severity: 'blocked',
            subject: { id: testId(6), name: 'lost.acme.com' },
            count: 1,
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'enrollmentsFailed',
            severity: 'notice',
            subject: { id: testId(100), name: 'Welcome series' },
            count: 2,
          },
          {
            subject: null,
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendCapSpent',
            severity: 'degraded',
            count: 1,
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Needs attention')).toBeInTheDocument()
  await expect
    .element(screen.getByText(/The DKIM record of lost.acme.com is gone/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open email settings' }))
    .toHaveAttribute('href', '/workspaces/101/settings/channels/email')
  await expect
    .element(screen.getByText('2 runs of Welcome series failed this week'))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open the automation' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(100)}`)
  await expect.element(screen.getByText(/sent its daily sending limit/)).toBeInTheDocument()
})

test('a refused integration links to the form that saves its credentials', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'integrationProviderRefused',
            severity: 'blocked',
            ...about(testId(8), 'Twilio (+15017250604)'),
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect
    .element(screen.getByText(/Twilio \(\+15017250604\)'s credentials or account were refused/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Save its credentials' }))
    .toHaveAttribute('href', `/workspaces/101/settings/integrations/${testId(8)}/credentials`)
})

test('refused integrations in one row each link to their own credentials', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'integrationProviderRefused',
            severity: 'blocked',
            ...about(testId(8), 'Twilio'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'integrationProviderRefused',
            severity: 'blocked',
            ...about(testId(9), 'News bot'),
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect
    .element(screen.getByText(/The credentials of 2 integrations were refused/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'News bot' }))
    .toHaveAttribute('href', `/workspaces/101/settings/integrations/${testId(9)}/credentials`)
  await expect
    .element(screen.getByRole('link', { name: 'Twilio' }))
    .toHaveAttribute('href', `/workspaces/101/settings/integrations/${testId(8)}/credentials`)
})

test('items of one kind are one sentence that names them all, with one link', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'webhookDisabled',
            severity: 'notice',
            ...about(testId(1), 'https://a.test/x'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainNotBulkReady',
            severity: 'notice',
            ...about(testId(2), 'mail.acme.com'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'webhookDisabled',
            severity: 'notice',
            ...about(testId(3), 'https://b.test/y'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainNotBulkReady',
            severity: 'notice',
            ...about(testId(4), 'news.acme.com'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainNotBulkReady',
            severity: 'notice',
            ...about(testId(5), 'shop.acme.com'),
          },
          {
            since: null,
            holdReason: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'sendingDomainNotBulkReady',
            severity: 'notice',
            ...about(testId(6), 'help.acme.com'),
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect
    .element(screen.getByText('2 webhooks disabled themselves after failing deliveries'))
    .toBeInTheDocument()
  await expect.element(screen.getByText('https://a.test/x, https://b.test/y')).toBeInTheDocument()
  await expect
    .element(screen.getByText(/4 sending domains have no published DMARC record/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText('mail.acme.com, news.acme.com, shop.acme.com and 1 more'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Open webhooks' })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open email settings' }))
    .toBeInTheDocument()
})

test('items of a kind that carries its own figures are never grouped', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            subject: null,
            since: null,
            holdReason: null,
            estimatedCompletionAt: null,
            kind: 'deliverabilityWarning',
            severity: 'degraded',
            count: 1,
            abuse: { domain: 'a.test', metric: 'bounce', rate: 0.05 },
          },
          {
            subject: null,
            since: null,
            holdReason: null,
            estimatedCompletionAt: null,
            kind: 'deliverabilityWarning',
            severity: 'degraded',
            count: 1,
            abuse: { domain: 'b.test', metric: 'complaint', rate: 0.002 },
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText(/bounce rate on a.test is 5%/)).toBeInTheDocument()
  await expect.element(screen.getByText(/complaint rate on b.test is 0.2%/)).toBeInTheDocument()
})

test('grouped broadcasts link each by its name, and differ by what holds them', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            since: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'broadcastHeld',
            severity: 'blocked',
            ...about(testId(12), 'Spring launch'),
            holdReason: 'unverified_domain',
          },
          {
            since: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'broadcastHeld',
            severity: 'blocked',
            ...about(testId(13), 'Summer launch'),
            holdReason: 'unverified_domain',
          },
          {
            since: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'broadcastHeld',
            severity: 'blocked',
            ...about(testId(14), 'Autumn launch'),
            holdReason: 'no_integration',
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect
    .element(screen.getByText(/2 broadcasts are on hold. The sender domain is not verified/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Spring launch' }))
    .toHaveAttribute('href', `/workspaces/101/broadcasts/${testId(12)}/report`)
  await expect
    .element(screen.getByRole('link', { name: 'Summer launch' }))
    .toHaveAttribute('href', `/workspaces/101/broadcasts/${testId(13)}/report`)
  await expect.element(screen.getByText(/Autumn launch is on hold/)).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open the broadcast' }))
    .toHaveAttribute('href', `/workspaces/101/broadcasts/${testId(14)}/report`)
})

test('an automation that cannot send says why and links to it', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          {
            since: null,
            abuse: null,
            estimatedCompletionAt: null,
            kind: 'automationCannotSend',
            severity: 'blocked',
            subject: { id: testId(31), name: 'Welcome series' },
            count: 1,
            holdReason: 'provider_stopped',
          },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect
    .element(
      screen.getByText(
        /Welcome series cannot send its emails.*Your email provider has stopped sending/,
      ),
    )
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open the automation' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(31)}`)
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
    .element(screen.getByRole('link', { name: 'Connect Twilio' }))
    .toHaveAttribute('href', '/workspaces/101/settings/channels/sms')
})

test('a finished checklist is not shown', async () => {
  worker.use(handleSiteSetupChecklistGet({ body: finished }))

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Set up Sphericon')).not.toBeInTheDocument()
})

test('what is going out comes soonest first and what went out last with its open rate', async () => {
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

  await expect.element(screen.getByText('Autumn sale')).toBeInTheDocument()
  await expect.element(screen.getByText(/^Scheduled for/)).toBeInTheDocument()
  await expect.element(screen.getByText('Sending: 100 of 100')).toBeInTheDocument()
  await expect.element(screen.getByText('Spring launch')).toBeInTheDocument()
  await expect.element(screen.getByText('38%', { exact: true })).toBeInTheDocument()
  expect(asked.toSorted()).toEqual(['sending+scheduled by scheduledSoonest', 'sent by sentLatest'])
})

test('a new Workspace sees what to do and no wall of zeros', async () => {
  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText(/Nothing has gone out yet/)).toBeInTheDocument()
  await expect.element(screen.getByText('Nothing is sending or scheduled')).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Add broadcast' }))
    .toHaveAttribute('href', '/workspaces/101/broadcasts')
  await expect
    .element(screen.getByRole('link', { name: 'Add automation' }))
    .toHaveAttribute('href', '/workspaces/101/automations')
  await expect.element(screen.getByText('Last 30 days')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Sending', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Audience', { exact: true })).not.toBeInTheDocument()
})

test('the period shows what was sent through every surface and the audience', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: {
        ...overview,
        contacts: { total: 120, active: 110, unsubscribed: 10 },
        current: {
          ...period,
          sending: {
            broadcast: 100,
            automation: 30,
            transactional: 5,
            delivered: 130,
            bounced: 4,
            complained: 1,
          },
          newContacts: 7,
        },
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('135', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByText('Broadcasts 100 · Automations 30 · Transactional 5'))
    .toBeInTheDocument()
  await expect.element(screen.getByText('110', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Email metrics' }))
    .toHaveAttribute('href', '/workspaces/101/analytics/email-metrics?range=30d')
})

test('the Sending card shows each domain with its rates over their denominators and links to the report', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: {
        ...overview,
        current: { ...period, sending: { ...noSends, broadcast: 2, delivered: 2 } },
        deliverability: {
          windowHours: 24,
          domains: [
            {
              sendingDomainId: testId(1),
              domain: 'mail.acme.com',
              complaintRate: { numerator: 1, denominator: 2, rate: 0.5 },
              complaintCoverage: { numerator: 2, denominator: 2, rate: 1 },
              bounceRate: { numerator: 0, denominator: 2, rate: 0 },
            },
            {
              sendingDomainId: testId(2),
              domain: 'news.acme.com',
              complaintRate: { numerator: 0, denominator: 0, rate: null },
              complaintCoverage: { numerator: 0, denominator: 0, rate: null },
              bounceRate: { numerator: 1, denominator: 1, rate: 1 },
            },
          ],
        },
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect
    .element(
      screen.getByText(
        'mail.acme.com: Complaint rate 50% of 2 counted deliveries · Bounce rate 0% of 2 sent',
      ),
    )
    .toBeInTheDocument()
  await expect
    .element(
      screen.getByText(
        'news.acme.com: Complaint rate – of 0 counted deliveries · Bounce rate 100% of 1 sent',
      ),
    )
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Deliverability' }))
    .toHaveAttribute('href', '/workspaces/101/analytics/deliverability?range=30d')
})

test('the Sending card shows the rates of the last 24 hours even when the period sent nothing', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: {
        ...overview,
        deliverability: {
          windowHours: 24,
          domains: [
            {
              sendingDomainId: testId(1),
              domain: 'mail.acme.com',
              complaintRate: { numerator: 0, denominator: 3, rate: 0 },
              complaintCoverage: { numerator: 3, denominator: 3, rate: 1 },
              bounceRate: { numerator: 0, denominator: 3, rate: 0 },
            },
          ],
        },
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect
    .element(
      screen.getByText(
        'mail.acme.com: Complaint rate 0% of 3 counted deliveries · Bounce rate 0% of 3 sent',
      ),
    )
    .toBeInTheDocument()
})

test('the Sending card has no deliverability lines for a Workspace whose domains had no traffic', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: { ...overview, current: { ...period, sending: { ...noSends, broadcast: 2 } } },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('Sending domains, last 24 hours')).not.toBeInTheDocument()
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

test('each period figure shows the previous period and the change since', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: {
        ...overview,
        contacts: { total: 120, active: 110, unsubscribed: 10 },
        current: {
          ...period,
          sending: { ...noSends, broadcast: 10, delivered: 9, bounced: 3, complained: 1 },
          email: {
            ...period.email,
            sentCount: 10,
            openedCount: openFigure(5),
            openRate: openFigure(0.5),
            clickRate: 0.2,
          },
          newContacts: 6,
        },
        previous: {
          ...overview.previous,
          sending: { ...noSends, broadcast: 5, delivered: 4, bounced: 2, complained: 2 },
          email: {
            ...period.email,
            sentCount: 8,
            openedCount: openFigure(2),
            openRate: openFigure(0.25),
            clickRate: 0.1,
          },
          newContacts: 4,
        },
      },
    }),
    handleSiteAnalyticsRevenue({ body: { ...revenue, firstOrderAt: null } }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  const previousFigures = screen.getByText(/^Previous 30 days/)
  await expect
    .poll(() =>
      previousFigures
        .elements()
        .map((el) => el.textContent)
        .toSorted(),
    )
    .toEqual(
      [
        'Previous 30 days: 5 (+100%)',
        'Previous 30 days: 4 (+125%)',
        'Previous 30 days: 2 (+50%)',
        'Previous 30 days: 2 (-50%)',
        'Previous 30 days: 4 (+50%)',
        'Previous 30 days: 25% (+25 pp) Low confidence',
        'Previous 30 days: 10% (+10 pp)',
        'Previous 30 days: 2 (+150%) Low confidence',
      ].toSorted(),
    )
  await expect
    .element(
      screen.getByText(/^Previous 30 days: 25%/).getByText('Low confidence', { exact: true }),
    )
    .toBeVisible()
  await expect.element(screen.getByText('Machine opens', { exact: true })).toBeVisible()
})

test('a figure the previous period had nothing of shows no change', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: {
        ...overview,
        contacts: { total: 120, active: 110, unsubscribed: 10 },
        current: {
          ...period,
          sending: { ...noSends, broadcast: 10 },
          email: { ...period.email, sentCount: 10, openRate: openFigure(0.5) },
        },
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect.element(screen.getByText('10', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Previous 30 days: 0%')).toBeInTheDocument()
  await expect.element(screen.getByText(/Previous 30 days: .*\(/)).not.toBeInTheDocument()
})

// The rates count tracked messages only (ADR 0120); the untracked ones are named beside them.
test('the audience says how many messages the rates leave out as untracked', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: {
        ...overview,
        contacts: { total: 120, active: 110, unsubscribed: 10 },
        current: {
          ...period,
          sending: { ...noSends, broadcast: 10 },
          email: { ...period.email, sentCount: 7, untrackedCount: 3, openRate: openFigure(0.5) },
        },
      },
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, mount)

  await expect
    .element(
      screen.getByText(
        'The rates count tracked messages only. Untracked messages, beside them: 3.',
      ),
    )
    .toBeInTheDocument()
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
      body: { ...overview, contacts: { total: 3, active: 3, unsubscribed: 0 } },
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
      body: { ...overview, contacts: { total: 3, active: 3, unsubscribed: 0 } },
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
