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
    ...rest,
  }
}

const spring: SiteCampaignRow = {
  ...row,
  campaignId: '1001',
  campaignName: 'Spring sale',
  spend: [{ currency: 'USD', amount: '400.00' }],
  newBuyers: 2,
  orders: 3,
  revenue: '1190.00',
  costOfNewBuyer: '200.00',
  returnOnAdSpend: 2.975,
}

test('shows what a campaign cost and brought, by a rule the page names', async () => {
  worker.use(getSiteAnalyticsCampaignsMockHandler(report([spring])))

  const { screen } = await renderWithRouter(<CampaignsPage />, mount)

  const campaign = screen.getByRole('row', { name: /Spring sale/ })
  await expect.element(campaign).toMatchTextContent('$400.00')
  await expect.element(campaign).toMatchTextContent('$1,190.00')
  await expect.element(campaign).toMatchTextContent('$200.00')
  await expect.element(campaign).toMatchTextContent('2.975×')
  await expect
    .element(screen.getByText(/within 30 days before it.*do not add the two up/))
    .toBeInTheDocument()
  const total = screen.getByRole('region', { name: 'All campaigns and the rest' })
  await expect.element(total).toMatchTextContent('$1,240.00')
  await expect
    .element(screen.getByText(/A refund lowers the revenue of the day of its order/))
    .toBeInTheDocument()
  await expectAccessible()
})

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
  await expect
    .element(screen.getByRole('row', { name: /Blogger/ }))
    .toMatchTextContent('Several campaigns have this name')
  const two = screen.getByRole('row', { name: /Newsletter ads/ })
  await expect.element(two).not.toMatchTextContent('Several campaigns have this name')
  await expect.element(two).toMatchTextContent('€20.00')
  await expect.element(two).toMatchTextContent('$30.00')
  await expect
    .element(screen.getByRole('row', { name: /Dead links/ }))
    .toMatchTextContent('Check the UTM tags of its links')
  await expect
    .element(screen.getByRole('row', { name: /Visits without a campaign/ }))
    .not.toMatchTextContent('Unknown')
  await expect
    .element(screen.getByRole('row', { name: /Orders without a source/ }))
    .toMatchTextContent('$27.00')
})

test('says where spend may be counted twice and which orders are in no figure', async () => {
  worker.use(
    getSiteAnalyticsCampaignsMockHandler(
      report(
        [
          {
            ...spring,
            overlap: {
              origins: ['api', 'file'],
              days: [
                { from: '2026-06-02', to: '2026-06-03' },
                { from: '2026-06-09', to: '2026-06-09' },
              ],
            },
          },
        ],
        {
          overlappingCampaigns: 1,
          otherCurrencyOrders: [{ currency: 'EUR', orders: 1 }],
          allVisitsRead: false,
        },
      ),
    ),
  )

  const { screen } = await renderWithRouter(<CampaignsPage />, mount)

  await expect.element(screen.getByText('Spend may be counted twice')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Check the ad spend' }))
    .toHaveAttribute('href', '/workspaces/101/analytics/ad-spend')
  const campaign = screen.getByRole('row', { name: /Spring sale/ })
  await expect
    .element(campaign)
    .toMatchTextContent(/API, File: [^\n\r2\u2028\u2029]*2.* – [^\n\r3\u2028\u2029]*3.*, .*9/)
  await expect.element(screen.getByText(/1 order in EUR is not counted/)).toBeInTheDocument()
  await expect.element(screen.getByText(/name more than 10,000 campaigns/)).toBeInTheDocument()
})
