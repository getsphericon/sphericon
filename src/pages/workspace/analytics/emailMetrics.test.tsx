import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { handleSiteAnalyticsOverview } from '../../../generated/site/msw.gen.ts'
import type {
  SiteAnalyticsOverview,
  SiteAnalyticsPeriod,
} from '../../../generated/site/types.gen.ts'
import { Route as emailMetricsRoute } from '../../../routes/workspaces/$workspaceId/analytics/email-metrics.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { openFigure } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { EmailMetricsPage } from './emailMetrics.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const base = routeMount(emailMetricsRoute, { workspaceId: '101' })
const mount = withSearch(base, { range: '30d' })

const period: SiteAnalyticsPeriod = {
  from: '2026-10-02',
  to: '2026-10-31',
  sending: {
    broadcast: 100,
    automation: 0,
    transactional: 0,
    delivered: 98,
    bounced: 1,
    complained: 0,
  },
  email: {
    sentCount: 100,
    openedCount: openFigure(60),
    machineOpenedCount: openFigure(13),
    eventsRetentionDays: 15,
    clickedCount: 20,
    untrackedCount: 7,
    openRate: openFigure(0.6),
    clickRate: 0.2,
    clickToOpenRate: openFigure(0.33),
  },
  newContacts: 5,
}

const overview: SiteAnalyticsOverview = {
  contacts: { total: 42, active: 40, unsubscribed: 2 },
  automations: { total: 3, active: 2, runsActive: 1, runsCompleted: 9 },
  current: period,
  previous: { ...period, from: '2026-09-02', to: '2026-10-01' },
  timeseries: [],
  deliverability: { windowHours: 24, domains: [] },
}

test('shows the number of machine-opened messages beside human opens', async () => {
  worker.use(handleSiteAnalyticsOverview({ body: overview }))
  const { screen } = await renderWithRouter(<EmailMetricsPage />, mount)
  await expect.element(screen.getByText('Machine opens', { exact: true })).toBeVisible()
  await expectAccessible()
  await expect.element(screen.getByText('13', { exact: true })).toBeVisible()
})

test('explains unavailable machine opens with the retention of the period', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: {
        ...overview,
        current: { ...period, email: { ...period.email, machineOpenedCount: null } },
      },
    }),
  )
  const { screen } = await renderWithRouter(<EmailMetricsPage />, mount)
  await expect.element(screen.getByText(/Unavailable\./)).toBeVisible()
  await expect.element(screen.getByText('Events retained for 15 days.')).toBeVisible()
})

test('shows the contacts count', async () => {
  worker.use(handleSiteAnalyticsOverview({ body: overview }))

  const { screen } = await renderWithRouter(<EmailMetricsPage />, mount)

  // The figures of the period are low confidence; each carries a badge that reads alike, in stat
  // cards with no role or name to tell them apart, so the first stands for them.
  await expect.element(screen.getByText('Low confidence', { exact: true }).first()).toBeVisible()
  await expect.element(screen.getByText('42', { exact: true })).toBeInTheDocument()
})

// The rates count tracked messages only; the untracked ones are shown beside them (ADR 0120).
test('shows the untracked messages beside the tracked ones', async () => {
  worker.use(handleSiteAnalyticsOverview({ body: overview }))

  const { screen } = await renderWithRouter(<EmailMetricsPage />, mount)

  // The stat card's label comes before the chart legend's, and the card carries no role to scope to.
  await expect.element(screen.getByText('Untracked', { exact: true }).first()).toBeInTheDocument()
  await expect.element(screen.getByText('7', { exact: true })).toBeInTheDocument()
})

test('reads the section window from the URL', async () => {
  const ranges: (string | null)[] = []
  worker.use(
    handleSiteAnalyticsOverview(({ request }) => {
      ranges.push(new URL(request.url).searchParams.get('range'))
      return HttpResponse.json(overview)
    }),
  )
  await renderWithRouter(<EmailMetricsPage />, withSearch(base, { range: '7d' }))

  await expect.poll(() => ranges).toEqual(['7d'])
})

test('a window without sent email shows the empty state instead of the chart', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: {
        ...overview,
        current: { ...period, email: { ...period.email, sentCount: 0, untrackedCount: 0 } },
      },
    }),
  )
  const { screen } = await renderWithRouter(<EmailMetricsPage />, mount)

  await expect.element(screen.getByText('No email sent in this window')).toBeInTheDocument()
})

test('a workspace without contacts shows the empty hint instead of the chart', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: {
        ...overview,
        contacts: { total: 0, active: 0, unsubscribed: 0 },
      },
    }),
  )
  const { screen } = await renderWithRouter(<EmailMetricsPage />, mount)

  await expect.element(screen.getByText('No contacts yet')).toBeInTheDocument()
})

test('the send cohort chart labels the opened series with its confidence', async () => {
  worker.use(
    handleSiteAnalyticsOverview({
      body: {
        ...overview,
        timeseries: [
          { date: period.from, sent: 100, opened: openFigure(60), clicked: 20, untracked: 7 },
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<EmailMetricsPage />, mount)

  await expect.element(screen.getByText('Opened (Low confidence)', { exact: true })).toBeVisible()
})
