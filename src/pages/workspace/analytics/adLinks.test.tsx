import { expect, test } from 'vitest'
import { page } from 'vitest/browser'

import { getSiteAnalyticsAdLinksMockHandler } from '../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/analytics/ad-links.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { AdLinksPage } from './adLinks.tsx'

const workspaceId = '101'
const suffix = 'utm_source=bing&utm_medium=cpc&utm_id={CampaignId}&utm_campaign={Campaign}'

test('a Member copies a suffix and sees which paid visits came without an ID', async () => {
  await page.viewport(390, 844)
  worker.use(
    getSiteAnalyticsAdLinksMockHandler({
      links: [
        {
          id: 'example_ads',
          name: 'Example Ads',
          field: 'Final URL suffix',
          step: 'paste',
          suffix,
        },
      ],
      period: { from: '2026-01-01', to: '2026-01-30' },
      lastTaggedAt: null,
      untaggedVisits: 12,
      untagged: [
        {
          source: 'facebook',
          medium: 'paid_social',
          campaign: 'Spring',
          clickId: '',
          visits: 12,
          lastAt: '2026-01-02T11:30:00Z',
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<AdLinksPage />, routeMount(Route, { workspaceId }))

  await expect.element(screen.getByRole('textbox', { name: 'Example Ads' })).toHaveValue(suffix)
  await expect.element(screen.getByText('Paste it into Final URL suffix')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Copy Example Ads' })).toBeVisible()
  await expect.element(screen.getByText('No visit with utm_id in this period')).toBeVisible()
  await expect.element(screen.getByText('Paid visits without utm_id: 12')).toBeVisible()
  await expect.element(screen.getByRole('cell', { name: 'Spring' })).toBeVisible()
  // No click ID is a hyphen, not a blank.
  await expect.element(screen.getByRole('cell', { name: '-' })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: /Contact sources guide/ }))
    .toHaveAttribute('href', 'https://getsphericon.com/docs/guide/contact-sources')
  await expectAccessible()
})
