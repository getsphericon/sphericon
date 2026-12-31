import { http, delay, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type { Permission, SiteAnalyticsOverview } from '../../generated/site-orval/models.ts'
import {
  getSiteAnalyticsOverviewMockHandler,
  getSiteAnalyticsRevenueMockHandler,
  getSiteAnalyticsNewPeopleMockHandler,
} from '../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { getSiteAttentionGetMockHandler } from '../../generated/site-orval/site-attention/site-attention.msw.ts'
import { getSiteBroadcastsListMockHandler } from '../../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import { getSiteConnectionsListMockHandler } from '../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteIntegrationsListUrl } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteSetupChecklistGetMockHandler } from '../../generated/site-orval/site-setup-checklist/site-setup-checklist.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { overview, period, revenue, row, withRevenue } from '../../test/analyticsPayloads.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  genericEmailConfig,
  emailIntegration,
  page,
  testId,
  workspace,
} from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { OverviewPage } from './overview.tsx'

const finished = {
  senders: [],
  dismissed: false,
  completedAt: '2026-10-01T10:00:00Z',
}

const base = routeMount(overviewRoute, { workspaceId: '101' })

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

// The unfinished checklist of a Member who may set up sending, over the sender given.
function servePendingSender(accountId: string | undefined) {
  const sender = emailIntegration(pendingSender.id, pendingSender.name, {
    config: genericEmailConfig(accountId, 'news@acme.com'),
  })
  worker.use(
    getSiteSetupChecklistGetMockHandler(pending),
    getSiteWorkspacesListMockHandler([
      workspace({ permissions: ['integrations:manage', 'sending_domains:manage'] }),
    ]),
    getSiteIntegrationsListMockHandler([sender]),
    getSiteConnectionsListMockHandler([]),
  )
  return sender
}

// The first Contact is often the author's own, added by hand and so not verified (ADR 0428).
test.each<{ who: string; permissions: Permission[]; links: string[] }>([
  {
    who: 'one who may change it, with links to its settings',
    permissions: ['workspace:update'],
    links: [
      '/workspaces/101/settings/privacy#confirmation-email',
      '/workspaces/101/settings/privacy#verified-address',
    ],
  },
  { who: 'a member, with no link to settings', permissions: [], links: [] },
])(
  'before the first email the verified address rule is told to $who',
  async ({ permissions, links }) => {
    worker.use(
      getSiteSetupChecklistGetMockHandler(pending),
      getSiteWorkspacesListMockHandler([workspace({ permissions, requireVerifiedAddress: true })]),
    )

    const { screen } = await renderWithRouter(<OverviewPage />, base)

    await expect
      .element(screen.getByRole('link', { name: 'Verified addresses guide' }))
      .toBeVisible()
    expect(
      screen
        .getByRole('link')
        .elements()
        .map((link) => link.getAttribute('href'))
        .filter((href) => href?.startsWith('/workspaces/101/settings/privacy')),
    ).toEqual(links)
    await expectAccessible()
  },
)

test.each([
  { name: 'the rule off', requireVerifiedAddress: false, channel: 'email' },
  { name: 'no email sender', requireVerifiedAddress: true, channel: 'sms' },
] as const)(
  'the first message says nothing of verified addresses with $name',
  async ({ requireVerifiedAddress, channel }) => {
    worker.use(
      getSiteSetupChecklistGetMockHandler({ ...pending, senders: [{ ...pendingSender, channel }] }),
      getSiteWorkspacesListMockHandler([workspace({ permissions: [], requireVerifiedAddress })]),
    )

    const { screen } = await renderWithRouter(<OverviewPage />, base)

    await expect.element(screen.getByText('Send your first message')).toBeVisible()
    await expect
      .element(screen.getByRole('link', { name: 'Verified addresses guide' }))
      .not.toBeInTheDocument()
  },
)

test('Continue setup links to the account page from its first render', async () => {
  const sender = servePendingSender(testId(10))
  worker.use(
    // The senders arrive after the checklist: the link must not first point at the list.
    http.get<{ workspaceId: string }>(getSiteIntegrationsListUrl(':workspaceId'), async () => {
      await delay(300)
      return HttpResponse.json([sender])
    }),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, base)

  const link = screen.getByRole('link', { name: 'Continue setup' })
  await expect.element(link).toBeVisible()
  expect(linkTarget(link.element())).toMatchObject({
    path: '/workspaces/101/settings/sending-providers/smtp/accounts/10',
  })
})

test('a sender with no Connection has no account page: Continue setup opens the Provider page', async () => {
  servePendingSender(undefined)

  const { screen } = await renderWithRouter(<OverviewPage />, base)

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

  const { screen } = await renderWithRouter(<OverviewPage />, base)

  await expect.element(screen.getByText('Set up sending')).toBeVisible()
  await expect.element(screen.getByText('Done', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('progressbar', { name: 'Workspace setup progress' }))
    .toHaveAttribute('aria-valuetext', '1 of 2 complete')
  await expect.element(screen.getByText(/Newsletter/)).not.toBeInTheDocument()
  await expect.element(screen.getByText(/Digest/)).not.toBeInTheDocument()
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

  const { screen } = await renderWithRouter(<OverviewPage />, base)

  const email = screen.getByRole('row', { name: /^Email/ })
  const sms = screen.getByRole('row', { name: /^SMS/ })
  const totals = screen.getByRole('row', { name: /^Total/ })
  await expectAccessible()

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
})

test('the Contacts card shows the new Contacts by Created via and links to the report', async () => {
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
          from: '2026-10-30',
          to: '2026-10-30',
          manual: 0,
          api: 1,
          tracker: 0,
          eventSource: 0,
          dataSource: 0,
          import: 2,
        },
        {
          from: '2026-10-31',
          to: '2026-10-31',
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

  const { screen } = await renderWithRouter(<OverviewPage />, base)

  const label = screen.getByText('New contacts', { exact: true })
  await expect.element(label).toBeVisible()
  const contacts = label.element().closest('section')
  // The largest source first, each with its share of the new Contacts.
  expect(contacts?.textContent).toMatch(/API\s*3 · 60%.*CSV import\s*2 · 40%/)
  await expectAccessible()
})

test('revenue shows the total, the credited share and the orders against the previous period', async () => {
  worker.use(
    getSiteAnalyticsRevenueMockHandler(
      withRevenue(
        { total: '1234.56', credited: '308.64', orders: 17, creditedOrders: 5 },
        { total: '617.28', credited: '308.64', orders: 0, creditedOrders: 0 },
      ),
    ),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, base)

  await expect.element(screen.getByText('25%')).toBeInTheDocument()
  await expect.element(screen.getByText('Previous 30 days: $617.28 (+100%)')).toBeInTheDocument()
  await expect.element(screen.getByText('Previous 30 days: 50% (-25 pp)')).toBeInTheDocument()
  await expect.element(screen.getByText('Previous 30 days: 0', { exact: true })).toBeInTheDocument()
})

test('the revenue is split into what each Channel was credited and what no message was', async () => {
  worker.use(
    getSiteAnalyticsRevenueMockHandler(
      withRevenue({
        total: '1000.00',
        credited: '400.00',
        orders: 17,
        creditedOrders: 5,
        creditedByChannel: [
          { channel: 'email', credited: '150.00', creditedOrders: 2 },
          { channel: 'telegram', credited: '0.00', creditedOrders: 0 },
          { channel: 'sms', credited: '250.00', creditedOrders: 3 },
        ],
      }),
    ),
  )

  const { screen } = await renderWithRouter(<OverviewPage />, base)

  const label = screen.getByText('Not credited to messages')
  await expect.element(label).toBeVisible()
  const card = label.element().closest('section')
  // The largest first, and no part for a Channel nothing was credited through.
  expect(card?.textContent).toMatch(
    /SMS\s*\$250\.00 · 25%.*Email\s*\$150\.00 · 15%.*Not credited to messages\s*\$600\.00 · 60%/,
  )
  expect(card?.textContent).not.toMatch(/Telegram/)
  await expectAccessible()
})
