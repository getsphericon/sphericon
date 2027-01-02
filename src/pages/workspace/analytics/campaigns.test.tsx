import { expect, test } from 'vitest'

import type { SiteCampaignReport, SiteCampaignRow } from '../../../generated/site-orval/models.ts'
import { getSiteAnalyticsCampaignsMockHandler } from '../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { Route as campaignsRoute } from '../../../routes/workspaces/$workspaceId/analytics/campaigns.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { CampaignsPage } from './campaigns.tsx'

const mount = withSearch(routeMount(campaignsRoute, { workspaceId: '101' }), {
  range: '30d',
  page: '1',
})

const row: SiteCampaignRow = {
  kind: 'campaign',
  campaignId: null,
  campaignName: null,
  spend: [],
  impressions: null,
  clicks: null,
  newContacts: 0,
  newBuyers: 0,
  orders: 0,
  revenue: '0.00',
  costOfNewBuyer: null,
  returnOnAdSpend: null,
  overlap: null,
  nameShared: false,
}

function report(rows: SiteCampaignRow[], rest?: Partial<SiteCampaignReport>): SiteCampaignReport {
  return {
    ...page(rows),
    period: { from: '2026-06-01', to: '2026-06-30' },
    adWindowDays: 30,
    reportingCurrency: 'USD',
    total: {
      spend: [{ currency: 'USD', amount: '440.00' }],
      impressions: null,
      clicks: null,
      newContacts: 5,
      newBuyers: 4,
      orders: 6,
      revenue: '1240.00',
    },
    overlappingCampaigns: 0,
    otherCurrencyOrders: [],
    allVisitsRead: true,
    visitorsDeletedUpTo: null,
    ...rest,
  }
}

// Unknown spend is not zero, two currencies are two amounts, and neither has a return.
test('tells unknown spend from none and never adds two currencies up', async () => {
  worker.use(
    getSiteAnalyticsCampaignsMockHandler(
      report([
        { ...row, kind: 'visits_without_campaign', orders: 1, revenue: '30.00' },
        { ...row, kind: 'orders_without_source', orders: 2, revenue: '27.00' },
        { ...row, campaignName: 'Blogger', orders: 1, revenue: '25.00', nameShared: true },
        {
          ...row,
          campaignName: 'Newsletter ads',
          spend: [
            { currency: 'EUR', amount: '20.00' },
            { currency: 'USD', amount: '30.00' },
          ],
        },
        { ...row, kind: 'spend_without_visits', campaignName: 'Dead links' },
      ]),
    ),
  )

  const { screen } = await renderWithRouter(<CampaignsPage />, mount)

  await expect.element(screen.getByRole('row', { name: /Blogger/ })).toMatchTextContent('Unknown')
  await expectAccessible()
  const two = screen.getByRole('row', { name: /Newsletter ads/ })
  await expect.element(two).toMatchTextContent('€20.00')
  await expect.element(two).toMatchTextContent('$30.00')
  await expect
    .element(screen.getByRole('row', { name: /Visits without a campaign/ }))
    .not.toMatchTextContent('Unknown')
})
