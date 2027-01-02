import type { ReactElement } from 'react'
import { expect, test } from 'vitest'

import {
  getSiteAnalyticsAdLinksMockHandler,
  getSiteAnalyticsCampaignsMockHandler,
  getSiteAnalyticsEventsMockHandler,
} from '../../../generated/site-orval/site-analytics/site-analytics.msw.ts'
import { Route as adLinksRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-links.tsx'
import { Route as campaignsRoute } from '../../../routes/workspaces/$workspaceId/analytics/campaigns.tsx'
import { Route as eventsRoute } from '../../../routes/workspaces/$workspaceId/analytics/events.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { formatZonedDateTime } from '../../../utils/datetime.ts'
import { AdLinksPage } from './adLinks.tsx'
import { CampaignsPage } from './campaigns.tsx'
import { EventsReportPage } from './eventsReport.tsx'

const visitorsDeletedUpTo = '2026-03-15T12:00:00Z'
const params = { workspaceId: '101' }
const search = { range: '90d', page: '1' }

const reports: { name: string; report: ReactElement; mount: ReturnType<typeof withSearch> }[] = [
  {
    name: 'events',
    report: <EventsReportPage />,
    mount: withSearch(routeMount(eventsRoute, params), search),
  },
  {
    name: 'campaigns',
    report: <CampaignsPage />,
    mount: withSearch(routeMount(campaignsRoute, params), search),
  },
  {
    name: 'ad links',
    report: <AdLinksPage />,
    mount: withSearch(routeMount(adLinksRoute, params), {}),
  },
]

test.each(reports)(
  'the report of $name says before which moment events of deleted visitors may be missing',
  async ({ report, mount }) => {
    worker.use(
      getSiteAnalyticsEventsMockHandler({ actions: [], visitorsDeletedUpTo }),
      getSiteAnalyticsCampaignsMockHandler({
        ...page([]),
        period: { from: '2026-01-01', to: '2026-03-31' },
        adWindowDays: 30,
        reportingCurrency: 'USD',
        total: {
          spend: [],
          impressions: null,
          clicks: null,
          newContacts: 0,
          newBuyers: 0,
          orders: 0,
          revenue: '0.00',
        },
        overlappingCampaigns: 0,
        otherCurrencyOrders: [],
        allVisitsRead: true,
        visitorsDeletedUpTo,
      }),
      getSiteAnalyticsAdLinksMockHandler({
        links: [],
        period: { from: '2026-02-20', to: '2026-03-21' },
        lastTaggedAt: null,
        untaggedVisits: 0,
        untagged: [],
        visitorsDeletedUpTo,
      }),
    )

    const { screen } = await renderWithRouter(report, mount)

    const upTo = formatZonedDateTime(visitorsDeletedUpTo, 'en')
    await expect
      .element(screen.getByText(`Some events before ${upTo} may be missing`, { exact: false }))
      .toBeVisible()
    await expectAccessible()
  },
)
