import { beforeEach, expect, test } from 'vitest'

import type {
  SiteAnalyticsSmsPeriod,
  SiteAnalyticsSmsReport,
} from '../../../../generated/site-orval/models.ts'
import { getSiteAnalyticsSmsReportMockHandler } from '../../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { Route as smsRoute } from '../../../../routes/workspaces/$workspaceId/analytics/sms.tsx'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { renderWithRouter } from '../../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../../test/routeMount.ts'
import { worker } from '../../../../test/worker.ts'
import { SmsReportPage } from './smsReport.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const mount = withSearch(routeMount(smsRoute, { workspaceId: '101' }), { range: '7d' })

const period: SiteAnalyticsSmsPeriod = {
  from: '2026-10-25',
  to: '2026-10-31',
  sent: 1240,
  unconfirmed: 3,
  surfaces: { broadcast: 1000, automation: 200, transactional: 40 },
  cohort: { tracked: 1150, clicked: 92, untracked: 50, clickRate: 0.08 },
  delivered: 1180,
  undelivered: 37,
  undeliveredRate: 0.03,
  undeliveredCodes: [
    { code: '30003', messages: 25 },
    { code: '30007', messages: 9 },
    { code: null, messages: 3 },
  ],
  unsubscribed: 14,
  received: 61,
}

const report: SiteAnalyticsSmsReport = {
  current: period,
  previous: {
    ...period,
    from: '2026-10-18',
    to: '2026-10-24',
    delivered: 990,
    undeliveredCodes: [],
  },
  timeseries: [{ date: '2026-10-31', sent: 1240, clicked: 92, undelivered: 37 }],
}

// Every test reads the report, unless it serves another.
beforeEach(() => {
  worker.use(getSiteAnalyticsSmsReportMockHandler(report))
})

test("shows SMS's figures, each with the previous period, and no opens or bounces", async () => {
  const { screen } = await renderWithRouter(<SmsReportPage />, mount)

  await expect
    .element(screen.getByRole('article', { name: 'Unconfirmed' }).getByText('3', { exact: true }))
    .toBeVisible()
  const delivered = screen.getByRole('article', { name: 'Delivered' })
  await expect.element(delivered.getByText('1,180', { exact: true })).toBeVisible()
  await expectAccessible()
  await expect.element(delivered.getByText(/Previous 7 days: 990/)).toBeVisible()
  await expect
    .element(screen.getByRole('article', { name: 'Undelivered rate' }).getByText('3%'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('article', { name: 'Click rate' }).getByText('8%'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('article', { name: 'Received' }).getByText('61', { exact: true }))
    .toBeVisible()
  await expect.element(screen.getByText(/open/i)).not.toBeInTheDocument()
  await expect.element(screen.getByText(/bounce/i)).not.toBeInTheDocument()

  // The undelivered texts are split by the code their provider reported.
  await expect.element(screen.getByRole('row', { name: '30003 25' })).toBeVisible()
  await expect.element(screen.getByRole('row', { name: '30007 9' })).toBeVisible()
  await expect.element(screen.getByRole('row', { name: 'No code reported 3' })).toBeVisible()
})

test('a window that sent no text says so in place of the series', async () => {
  const none: SiteAnalyticsSmsPeriod = {
    ...period,
    sent: 0,
    surfaces: { broadcast: 0, automation: 0, transactional: 0 },
    cohort: { tracked: 0, clicked: 0, untracked: 0, clickRate: 0 },
    delivered: 0,
    undelivered: 0,
    undeliveredRate: 0,
    undeliveredCodes: [],
    unsubscribed: 0,
    received: 0,
  }
  worker.use(
    getSiteAnalyticsSmsReportMockHandler({ current: none, previous: none, timeseries: [] }),
  )
  const { screen } = await renderWithRouter(<SmsReportPage />, mount)

  await expect.element(screen.getByText('No texts sent in this window')).toBeVisible()
})
