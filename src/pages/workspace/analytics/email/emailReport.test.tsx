import { expect, test } from 'vitest'

import type {
  SiteAnalyticsEmailPeriod,
  SiteAnalyticsEmailReport,
} from '../../../../generated/site-orval/models.ts'
import { getSiteAnalyticsEmailReportMockHandler } from '../../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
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
  unconfirmed: 3,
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
  timeseries: [
    { from: period.from, to: period.from, sent: 120, opened: openFigure(60), clicked: 20 },
  ],
}

// Click-to-open is clicked over opened, so a previous period without an open has no rate to
// change from, though it had tracked emails.
test('shows no click-to-open change from a previous period without an open', async () => {
  worker.use(
    getSiteAnalyticsEmailReportMockHandler({
      ...report,
      previous: { ...period, opened: openFigure(0), clickToOpenRate: openFigure(0) },
    }),
  )
  const { screen } = await renderWithRouter(<EmailReportPage />, mount)

  const clickToOpen = screen.getByRole('article', { name: 'Click-to-open', exact: true })
  await expect.element(clickToOpen.getByText(/Previous 30 days/)).toBeVisible()
  await expectAccessible()
  await expect.element(clickToOpen.getByText(/pp/)).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('article', { name: 'Open rate', exact: true }).getByText(/pp/))
    .toBeVisible()
})
