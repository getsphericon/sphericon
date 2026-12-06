import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { handleSiteAnalyticsEmailReport } from '../../../../generated/site/msw.gen.ts'
import type {
  SiteAnalyticsEmailPeriod,
  SiteAnalyticsEmailReport,
} from '../../../../generated/site/types.gen.ts'
import { Route as emailReportRoute } from '../../../../routes/workspaces/$workspaceId/analytics/email/index.tsx'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { openFigure } from '../../../../test/payloads.ts'
import { renderWithRouter } from '../../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../../test/routeMount.ts'
import { worker } from '../../../../test/worker.ts'
import { EmailReportPage } from './emailReport.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const base = routeMount(emailReportRoute, { workspaceId: '101' })
const mount = withSearch(base, { range: '30d' })

const period: SiteAnalyticsEmailPeriod = {
  from: '2026-10-02',
  to: '2026-10-31',
  sent: 120,
  surfaces: { broadcast: 100, automation: 12, transactional: 8 },
  cohort: { tracked: 100, clicked: 20, untracked: 7, clickRate: 0.2 },
  opened: openFigure(60),
  machineOpened: openFigure(13),
  openRate: openFigure(0.6),
  clickToOpenRate: openFigure(0.33),
  bounced: 4,
  complained: 2,
}

const report: SiteAnalyticsEmailReport = {
  current: period,
  previous: { ...period, from: '2026-09-02', to: '2026-10-01', bounced: 1 },
  timeseries: [{ date: period.from, sent: 120, opened: openFigure(60), clicked: 20 }],
  eventsRetentionDays: 15,
}

test("shows email's figures, each with the previous period", async () => {
  worker.use(handleSiteAnalyticsEmailReport({ body: report }))
  const { screen } = await renderWithRouter(<EmailReportPage />, mount)

  const bounced = screen.getByRole('article', { name: 'Bounced' })
  await expect.element(bounced.getByText('4', { exact: true })).toBeVisible()
  await expectAccessible()
  await expect.element(bounced.getByText(/Previous 30 days: 1/)).toBeVisible()
  await expect
    .element(screen.getByRole('article', { name: 'Complaints' }).getByText('2', { exact: true }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('article', { name: 'Click rate' }).getByText('20%'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('article', { name: 'Transactional' }).getByText('8', { exact: true }))
    .toBeVisible()
})

test('shows the number of machine-opened messages beside human opens', async () => {
  worker.use(handleSiteAnalyticsEmailReport({ body: report }))
  const { screen } = await renderWithRouter(<EmailReportPage />, mount)

  await expect.element(screen.getByText('Machine opens', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('13', { exact: true })).toBeVisible()
})

test('explains unavailable machine opens with the retention of the period', async () => {
  worker.use(
    handleSiteAnalyticsEmailReport({
      body: { ...report, current: { ...period, machineOpened: null } },
    }),
  )
  const { screen } = await renderWithRouter(<EmailReportPage />, mount)

  await expect.element(screen.getByText(/Unavailable\./)).toBeVisible()
  await expect.element(screen.getByText('Events retained for 15 days.')).toBeVisible()
})

// Click-to-open is clicked over opened, so a previous period without an open has no rate to
// change from, though it had tracked emails.
test('shows no click-to-open change from a previous period without an open', async () => {
  worker.use(
    handleSiteAnalyticsEmailReport({
      body: {
        ...report,
        previous: { ...period, opened: openFigure(0), clickToOpenRate: openFigure(0) },
      },
    }),
  )
  const { screen } = await renderWithRouter(<EmailReportPage />, mount)

  const clickToOpen = screen.getByRole('article', { name: 'Click-to-open', exact: true })
  await expect.element(clickToOpen.getByText(/Previous 30 days/)).toBeVisible()
  await expect.element(clickToOpen.getByText(/pp/)).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('article', { name: 'Open rate', exact: true }).getByText(/pp/))
    .toBeVisible()
})

test('marks the open figures as low confidence', async () => {
  worker.use(handleSiteAnalyticsEmailReport({ body: report }))
  const { screen } = await renderWithRouter(<EmailReportPage />, mount)

  await expect
    .element(
      screen
        .getByRole('article', { name: 'Open rate', exact: true })
        .getByText('Low confidence', { exact: true })
        .first(),
    )
    .toBeVisible()
})

// The rates count tracked messages only; the untracked ones are shown beside them (ADR 0120).
test('shows the untracked messages beside the tracked ones', async () => {
  worker.use(handleSiteAnalyticsEmailReport({ body: report }))
  const { screen } = await renderWithRouter(<EmailReportPage />, mount)

  await expect
    .element(
      screen
        .getByRole('article', { name: 'Untracked', exact: true })
        .getByText('7', { exact: true }),
    )
    .toBeInTheDocument()
})

test('links its pages, Opens by hour and Deliverability, in the same window', async () => {
  worker.use(handleSiteAnalyticsEmailReport({ body: report }))
  const { screen } = await renderWithRouter(<EmailReportPage />, mount)

  await expect
    .element(screen.getByRole('link', { name: 'Opens by hour' }))
    .toHaveAttribute('href', '/workspaces/101/analytics/email/opens-by-hour?range=30d')
  await expect
    .element(screen.getByRole('link', { name: 'Deliverability' }))
    .toHaveAttribute('href', '/workspaces/101/analytics/email/deliverability?range=30d')
})

test('has no block of Contacts or Automations', async () => {
  worker.use(handleSiteAnalyticsEmailReport({ body: report }))
  const { screen } = await renderWithRouter(<EmailReportPage />, mount)

  await expect.element(screen.getByRole('article', { name: 'Bounced' })).toBeVisible()
  await expect.element(screen.getByText('Contacts')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Automations')).not.toBeInTheDocument()
})

test('reads the section window from the URL', async () => {
  const ranges: (string | null)[] = []
  worker.use(
    handleSiteAnalyticsEmailReport(({ request }) => {
      ranges.push(new URL(request.url).searchParams.get('range'))
      return HttpResponse.json(report)
    }),
  )
  await renderWithRouter(<EmailReportPage />, withSearch(base, { range: '7d' }))

  await expect.poll(() => ranges).toEqual(['7d'])
})

test('a window without sent email shows the empty state instead of the chart', async () => {
  const none: SiteAnalyticsEmailPeriod = {
    ...period,
    sent: 0,
    surfaces: { broadcast: 0, automation: 0, transactional: 0 },
    cohort: { tracked: 0, clicked: 0, untracked: 0, clickRate: 0 },
    opened: openFigure(0),
    machineOpened: openFigure(0),
    openRate: openFigure(0),
    clickToOpenRate: openFigure(0),
    bounced: 0,
    complained: 0,
  }
  worker.use(
    handleSiteAnalyticsEmailReport({
      body: { current: none, previous: none, timeseries: [], eventsRetentionDays: 0 },
    }),
  )
  const { screen } = await renderWithRouter(<EmailReportPage />, mount)

  await expect.element(screen.getByText('No email sent in this window')).toBeInTheDocument()
})

test('the series labels the opened series with its confidence', async () => {
  worker.use(handleSiteAnalyticsEmailReport({ body: report }))
  const { screen } = await renderWithRouter(<EmailReportPage />, mount)

  await expect.element(screen.getByText('Opened (Low confidence)', { exact: true })).toBeVisible()
})
