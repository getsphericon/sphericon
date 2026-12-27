import { beforeEach, expect, test } from 'vitest'

import type {
  SiteAnalyticsWhatsAppPeriod,
  SiteAnalyticsWhatsAppReport,
} from '../../../../generated/site-orval/models.ts'
import {
  getSiteAnalyticsRevenueMockHandler,
  getSiteAnalyticsWhatsAppReportMockHandler,
} from '../../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { Route as whatsAppRoute } from '../../../../routes/workspaces/$workspaceId/analytics/whatsapp.tsx'
import { revenue, withRevenue } from '../../../../test/analyticsPayloads.ts'
import { expectAccessible } from '../../../../test/expectAccessible.ts'
import { renderWithRouter } from '../../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../../test/routeMount.ts'
import { worker } from '../../../../test/worker.ts'
import { WhatsAppReportPage } from './whatsAppReport.tsx'

// The test router does not run the section's search validation, so the window is spelled out.
const mount = withSearch(routeMount(whatsAppRoute, { workspaceId: '101' }), { range: '7d' })

const period: SiteAnalyticsWhatsAppPeriod = {
  from: '2026-10-25',
  to: '2026-10-31',
  sent: 1240,
  unconfirmed: 3,
  surfaces: { broadcast: 1000, automation: 200, transactional: 40 },
  cohort: { tracked: 1150, clicked: 92, untracked: 50, clickRate: 0.08 },
  delivered: 1180,
  read: 640,
  undelivered: 37,
  undeliveredRate: 0.03,
  undeliveredCodes: [
    { code: '131049', messages: 34 },
    { code: null, messages: 3 },
  ],
  failed: 5,
  skipped: 21,
  unsubscribed: 14,
  received: 61,
}

const report: SiteAnalyticsWhatsAppReport = {
  current: period,
  previous: {
    ...period,
    from: '2026-10-18',
    to: '2026-10-24',
    read: 510,
    undeliveredCodes: [],
  },
  timeseries: [{ from: '2026-10-31', to: '2026-10-31', sent: 1240, clicked: 92, undelivered: 37 }],
}

const credited = (amount: string) => ({
  creditedByChannel: [{ channel: 'whatsapp' as const, credited: amount, creditedOrders: 1 }],
})

// Every test reads the report and a Workspace's revenue, unless it serves others.
beforeEach(() => {
  worker.use(
    getSiteAnalyticsWhatsAppReportMockHandler(report),
    getSiteAnalyticsRevenueMockHandler(withRevenue(credited('320.00'), credited('100.00'))),
  )
})

test("shows WhatsApp's figures, each with the previous period, and no opens or read rate", async () => {
  const { screen } = await renderWithRouter(<WhatsAppReportPage />, mount)
  const card = (name: string) => screen.getByRole('article', { name, exact: true })

  await expect.element(card('Delivered').getByText('1,180', { exact: true })).toBeVisible()
  await expectAccessible()
  await expect
    .element(screen.getByRole('figure', { name: 'WhatsApp messages over time' }))
    .toBeVisible()
  await expect.element(card('Read').getByText('640', { exact: true })).toBeVisible()
  await expect.element(card('Read').getByText(/Previous 7 days: 510/)).toBeVisible()
  await expect.element(card('Undelivered rate').getByText('3%')).toBeVisible()
  await expect.element(card('Failed').getByText('5', { exact: true })).toBeVisible()
  await expect.element(card('Skipped').getByText('21', { exact: true })).toBeVisible()
  await expect.element(card('Click rate').getByText('8%')).toBeVisible()
  await expect.element(card('Unsubscribed').getByText('14', { exact: true })).toBeVisible()
  await expect.element(card('Revenue').getByText('$320.00', { exact: true })).toBeVisible()
  await expect.element(card('Revenue').getByText(/\$100\.00/)).toBeVisible()
  await expect.element(screen.getByText(/switch read receipts off/)).toBeVisible()
  await expect.element(screen.getByText(/open/i)).not.toBeInTheDocument()
  await expect.element(screen.getByText(/read rate/i)).not.toBeInTheDocument()

  // The undelivered messages are split by the code Meta reported.
  await expect.element(screen.getByRole('row', { name: '131049 34' })).toBeVisible()
  await expect.element(screen.getByRole('row', { name: 'No code reported 3' })).toBeVisible()
})

test('a period with nothing sent says so, and a Workspace with no Orders has no revenue', async () => {
  worker.use(
    getSiteAnalyticsWhatsAppReportMockHandler({
      ...report,
      current: { ...period, sent: 0 },
    }),
    getSiteAnalyticsRevenueMockHandler({ ...revenue, firstOrderAt: null }),
  )

  const { screen } = await renderWithRouter(<WhatsAppReportPage />, mount)

  await expect.element(screen.getByText('No WhatsApp messages sent in this window')).toBeVisible()
  await expect
    .element(screen.getByRole('article', { name: 'Revenue', exact: true }))
    .not.toBeInTheDocument()
  await expectAccessible()
})
