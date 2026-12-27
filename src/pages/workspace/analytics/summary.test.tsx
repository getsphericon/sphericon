import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  getSiteAnalyticsOverviewMockHandler,
  getSiteAnalyticsRevenueMockHandler,
} from '../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { getSiteAnalyticsOverviewUrl } from '../../../generated/site-orval/site-analytics/site-analytics.ts'
import { Route as summaryRoute } from '../../../routes/workspaces/$workspaceId/analytics/summary.tsx'
import { overview, revenue, row, withRevenue } from '../../../test/analyticsPayloads.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { pickRange } from '../../../test/pickPeriod.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { SummaryPage } from './summary.tsx'

const base = routeMount(summaryRoute, { workspaceId: '101' })
const november = withSearch(base, { from: '2026-11-01', to: '2026-11-30' })
const sentByEmail = { ...overview, channels: [row('email', { sent: 40 })] }

beforeEach(() => {
  worker.use(
    getSiteAnalyticsOverviewMockHandler(sentByEmail),
    getSiteAnalyticsRevenueMockHandler(
      withRevenue({ total: '250.00', credited: '100.00', orders: 5 }),
    ),
  )
})

test('the Channels and the revenue are read over the dates of the URL, and a new period reads them again', async () => {
  const reads: string[] = []
  worker.use(
    http.get<{ workspaceId: string }>(
      getSiteAnalyticsOverviewUrl(':workspaceId'),
      ({ request }) => {
        reads.push(new URL(request.url).search)
        return HttpResponse.json(sentByEmail)
      },
    ),
  )

  const { screen, router } = await renderWithRouter(<SummaryPage />, november)

  await expect.element(screen.getByRole('row', { name: /^Email/ })).toBeVisible()
  await expect.element(screen.getByText('$250.00')).toBeVisible()
  await expectAccessible()
  expect(reads).toEqual(['?from=2026-11-01&to=2026-11-30'])

  await pickRange('Last 90 days')

  await expect.poll(() => router.state.location.searchStr).toBe('?range=90d')
  await expect.poll(() => reads).toEqual(['?from=2026-11-01&to=2026-11-30', '?range=90d'])
})

test('a Workspace that sends no Orders sees its Channels alone', async () => {
  worker.use(getSiteAnalyticsRevenueMockHandler({ ...revenue, firstOrderAt: null }))

  const { screen } = await renderWithRouter(<SummaryPage />, november)

  await expect.element(screen.getByRole('row', { name: /^Email/ })).toBeVisible()
  await expect.element(screen.getByText('Total revenue')).not.toBeInTheDocument()
})

test('a Workspace with no Channel and no Order is told there is nothing', async () => {
  worker.use(
    getSiteAnalyticsOverviewMockHandler(overview),
    getSiteAnalyticsRevenueMockHandler({ ...revenue, firstOrderAt: null }),
  )

  const { screen } = await renderWithRouter(<SummaryPage />, november)

  await expect.element(screen.getByText('No messages or orders in this window')).toBeVisible()
})
