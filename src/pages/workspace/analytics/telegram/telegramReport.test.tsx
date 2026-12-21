import { expect, test } from 'vitest'

import type {
  SiteAnalyticsTelegramPeriod,
  SiteAnalyticsTelegramReport,
} from '../../../../generated/site-orval/models.ts'
import { getSiteAnalyticsTelegramReportMockHandler } from '../../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { Route as telegramRoute } from '../../../../routes/workspaces/$workspaceId/analytics/telegram.tsx'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { renderWithRouter } from '../../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../../test/routeMount.ts'
import { worker } from '../../../../test/worker.ts'
import { TelegramReportPage } from './telegramReport.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const mount = withSearch(routeMount(telegramRoute, { workspaceId: '101' }), { range: '7d' })

const period: SiteAnalyticsTelegramPeriod = {
  from: '2026-10-25',
  to: '2026-10-31',
  sent: 860,
  unconfirmed: 3,
  surfaces: { broadcast: 700, automation: 150, transactional: 10 },
  cohort: { tracked: 800, clicked: 96, untracked: 50, clickRate: 0.12 },
  unsubscribed: 9,
  received: 43,
}

const report: SiteAnalyticsTelegramReport = {
  current: period,
  previous: { ...period, from: '2026-10-18', to: '2026-10-24', sent: 640 },
  timeseries: [{ date: '2026-10-31', sent: 860, clicked: 96 }],
}

test("shows Telegram's figures, each with the previous period, and says it reports no delivery", async () => {
  worker.use(getSiteAnalyticsTelegramReportMockHandler(report))
  const { screen } = await renderWithRouter(<TelegramReportPage />, mount)

  const sent = screen.getByRole('article', { name: 'Sent' })
  await expect.element(sent.getByText('860', { exact: true })).toBeVisible()
  await expectAccessible()
  await expect.element(sent.getByText(/Previous 7 days: 640/)).toBeVisible()
  await expect
    .element(screen.getByRole('article', { name: 'Unconfirmed' }).getByText('3', { exact: true }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('article', { name: 'Click rate' }).getByText('12%'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('article', { name: 'Unsubscribed' }).getByText('9', { exact: true }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('article', { name: 'Received' }).getByText('43', { exact: true }))
    .toBeVisible()
  await expect
    .element(
      screen.getByText('Telegram does not report whether a message was delivered', {
        exact: false,
      }),
    )
    .toBeVisible()
  await expect.element(screen.getByRole('article', { name: 'Delivered' })).not.toBeInTheDocument()
  await expect.element(screen.getByText(/open/i)).not.toBeInTheDocument()
})

test('a window that sent no Telegram message says so in place of the series', async () => {
  const none: SiteAnalyticsTelegramPeriod = {
    ...period,
    sent: 0,
    surfaces: { broadcast: 0, automation: 0, transactional: 0 },
    cohort: { tracked: 0, clicked: 0, untracked: 0, clickRate: 0 },
    unsubscribed: 0,
    received: 0,
  }
  worker.use(
    getSiteAnalyticsTelegramReportMockHandler({ current: none, previous: none, timeseries: [] }),
  )
  const { screen } = await renderWithRouter(<TelegramReportPage />, mount)

  await expect.element(screen.getByText('No Telegram messages sent in this window')).toBeVisible()
})
